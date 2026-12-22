#include "panel.h"

#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <stdlib.h>
#include <string.h>
#include <sys/resource.h>
#include <sys/signalfd.h>
#include <sys/socket.h>
#include <unistd.h>

#include "boot_dot.h"
#include "monotonic.h"
#include "process.h"

namespace {

using protocol::State;

// With no frame from the app for this long, the app is taken to be gone and the boot dot comes back
constexpr int64_t kBootDotAfter = 3 * kNanosecondsPerSecond;
constexpr int64_t kReportEvery = kNanosecondsPerSecond;
// A boundary this much later than it should be is counted as late
constexpr int64_t kLateAfter = kNanosecondsPerMillisecond;
// The panel lights again only once the processor is this much cooler than the limit that turned it off
constexpr int32_t kCoolDownMillidegrees = 10000;

// Reads the processor's temperature in millidegrees. False when the file does not hold a number.
bool ReadTemperature(const char *path, int32_t *millidegrees) {
  const int file = open(path, O_RDONLY | O_CLOEXEC);
  if (file < 0) return false;

  char text[16];
  const ssize_t length = read(file, text, sizeof(text) - 1);
  close(file);
  if (length <= 0) return false;
  text[length] = '\0';

  char *end = nullptr;
  errno = 0;
  const long value = strtol(text, &end, 10);
  if (errno != 0 || end == text || (*end != '\n' && *end != '\0')) return false;

  *millidegrees = static_cast<int32_t>(value);
  return true;
}

}  // namespace

Panel::Panel(const Options &options, int listener, int signals, std::unique_ptr<Display> display)
    : options_(options),
      listener_(listener),
      signals_(signals),
      display_(std::move(display)),
      frame_period_(options.refreshes_per_frame * kNanosecondsPerSecond / options.refresh_hz),
      started_at_(MonotonicNanoseconds()),
      // Due at once, so that a Pi that is already too hot never lights the panel for a whole second
      next_report_at_(started_at_) {}

Panel::~Panel() {
  if (client_ >= 0) close(client_);
}

int Panel::Run() {
  while (!stopping_) {
    if (const int64_t now = MonotonicNanoseconds(); now >= next_report_at_) Report(now);
    if (stopping_) break;

    if (state_ != State::kRunning) {
      // Off, there are no boundaries to pace the loop: sleep until the app, a signal or the next
      // report needs attention
      WaitUntilNeeded();
      HandleActivity();
      continue;
    }

    ShowNextFrame();
    // What arrived during the wait is taken before the TICK goes out, never after it. The answer to
    // this TICK can then never be in the same catch as the answer to the last one, where one of the
    // two frames would be dropped: a jump, followed by a repeat.
    HandleActivity();
    if (state_ == State::kRunning && !stopping_) SendTick();
  }

  // Dark before returning: on the hardware this stops the refresh thread and blanks the LEDs
  display_.reset();
  return exit_status_;
}

void Panel::WaitUntilNeeded() {
  // poll() skips a negative descriptor, which is what client_ is with no client
  pollfd watched[] = {{listener_, POLLIN, 0}, {signals_, POLLIN, 0}, {client_, POLLIN, 0}};

  int64_t remaining = next_report_at_ - MonotonicNanoseconds();
  if (remaining < 0) remaining = 0;
  const timespec timeout = ToTimespec(remaining);

  if (ppoll(watched, sizeof(watched) / sizeof(watched[0]), &timeout, nullptr) < 0 && errno != EINTR) {
    // Carrying on would spin: stop, and let systemd start a panel that can wait
    Log("cannot wait for the socket: %s", strerror(errno));
    exit_status_ = 1;
    stopping_ = true;
  }
}

void Panel::HandleActivity() {
  // Each of these returns at once when there is nothing: none of them waits
  signalfd_siginfo signal;
  if (read(signals_, &signal, sizeof(signal)) == sizeof(signal)) {
    Log("stopping on signal %u", signal.ssi_signo);
    stopping_ = true;
    return;
  }

  AcceptClient();
  ReceiveMessages();
}

void Panel::AcceptClient() {
  for (;;) {
    const int connection = accept4(listener_, nullptr, nullptr, SOCK_CLOEXEC);
    if (connection < 0) {
      if (errno == EINTR) continue;
      // EAGAIN is the ordinary case: nobody is waiting
      return;
    }

    if (client_ >= 0) DropClient("a new connection replaces it");
    client_ = connection;
    Log("the app connected");

    uint8_t hello[protocol::kHelloSize];
    protocol::EncodeHello(hello, static_cast<uint16_t>(options_.refresh_hz),
                          static_cast<uint8_t>(options_.refreshes_per_frame));
    Send(hello, sizeof(hello));
  }
}

void Panel::ReceiveMessages() {
  while (client_ >= 0 && !stopping_) {
    // MSG_TRUNC makes recv() return a packet's real length even when it is longer than the buffer,
    // so an over-long message is seen as such and not mistaken for a FRAME
    const ssize_t size = recv(client_, incoming_, protocol::kFrameSize, MSG_DONTWAIT | MSG_TRUNC);
    if (size < 0) {
      if (errno == EINTR) continue;
      if (errno != EAGAIN && errno != EWOULDBLOCK) DropClient(strerror(errno));
      return;
    }
    if (size == 0) {
      DropClient("it closed the connection");
      return;
    }

    const uint8_t type = incoming_[0];
    const bool is_frame = type == protocol::kFrame && size == static_cast<ssize_t>(protocol::kFrameSize) &&
                          incoming_[1] >= protocol::kMinBrightness && incoming_[1] <= protocol::kMaxBrightness;
    if (is_frame) {
      TakeFrame();
    } else if (type == protocol::kOff && size == static_cast<ssize_t>(protocol::kOffSize)) {
      if (state_ == State::kRunning) {
        Log("off: the app asked for it");
        TurnOff(State::kOffByRequest);
      }
    } else {
      // A client that speaks another protocol is not guessed at
      Log("the app sent a message of type 0x%02x and %zd bytes (brightness byte %u), which is neither a "
          "FRAME nor an OFF",
          type, size, size > 1 ? incoming_[1] : 0u);
      DropClient("it broke the protocol");
      return;
    }
  }
}

void Panel::TakeFrame() {
  switch (state_) {
    case State::kRunning: {
      // Only the newest frame is kept: an older one still waiting is simply never shown
      uint8_t *const taken = incoming_;
      incoming_ = newest_frame_;
      newest_frame_ = taken;
      frame_waiting_ = true;
      break;
    }
    case State::kOffByRequest:
      // The way back on is a new process: systemd starts the panel again, and the hardware is set up
      // from scratch rather than revived
      Log("a frame arrived while off: exiting so that the panel is started afresh");
      stopping_ = true;
      break;
    case State::kOffOverTemperature:
      // Too hot to light, whatever the app wants
      break;
  }
}

void Panel::ShowNextFrame() {
  const int64_t now = MonotonicNanoseconds();

  const bool app_frame = frame_waiting_;
  // Once the dot is up it stays until a frame comes, so that a client which connects and sends nothing
  // does not freeze the pulse
  const bool boot_dot = !app_frame && (picture_ != Picture::kAppFrames || client_ < 0 ||
                                       now - last_frame_at_ >= kBootDotAfter);

  if (app_frame) {
    display_->Draw(newest_frame_ + 2, newest_frame_[1]);
    frame_waiting_ = false;
    last_frame_at_ = now;
    if (picture_ != Picture::kAppFrames) Log("showing the app's frames");
    picture_ = Picture::kAppFrames;
  } else if (boot_dot) {
    boot_dot::Draw((now - started_at_) / kNanosecondsPerMillisecond, boot_dot_pixels_);
    display_->Draw(boot_dot_pixels_, boot_dot::kBrightness);
    if (picture_ != Picture::kBootDot) Log("showing the boot dot");
    picture_ = Picture::kBootDot;
  }

  // With nothing drawn this only waits: the frame on the panel stays, which is the repeat
  display_->WaitForBoundary(app_frame || boot_dot);

  const int64_t boundary = MonotonicNanoseconds();
  CountBoundary(boundary, app_frame);
  last_boundary_at_ = boundary;
}

void Panel::SendTick() {
  uint8_t tick[protocol::kTickSize];
  protocol::EncodeTick(tick, sequence_++);
  Send(tick, sizeof(tick));
}

void Panel::CountBoundary(int64_t boundary, bool app_frame_shown) {
  // The first boundary has none before it to be measured against
  if (boundary_measured_) {
    const int64_t overrun = boundary - last_boundary_at_ - frame_period_;
    if (overrun > 0) {
      const uint32_t overrun_us = static_cast<uint32_t>(overrun / 1000);
      if (overrun_us > period_.worst_overrun_us) period_.worst_overrun_us = overrun_us;
      period_.overrun_sum_us += overrun_us;
      if (overrun > kLateAfter) ++period_.late_ticks;
    }
  }
  boundary_measured_ = true;

  ++period_.ticks;
  if (app_frame_shown) {
    ++period_.frames_shown;
    repeat_run_ = 0;
  } else if (repeat_run_ < UINT16_MAX) {
    ++repeat_run_;
  }
  if (repeat_run_ > period_.longest_repeat_run) period_.longest_repeat_run = repeat_run_;
}

void Panel::Report(int64_t now) {
  // From here because this runs every second in every state, lit or off, and stops with a display that never
  // reaches its next boundary
  keep_alive_.Send();

  int32_t temperature = -1;
  const bool readable = ReadTemperature(options_.thermal_file, &temperature);
  if (!readable && !temperature_complained_) {
    Log("WARNING: cannot read the temperature from %s: the over-temperature cut-off is not working",
        options_.thermal_file);
    temperature_complained_ = true;
  }

  const int32_t limit = options_.max_temperature_c * 1000;
  if (readable && temperature >= limit && state_ != State::kOffOverTemperature) {
    Log("off: the processor is at %d.%03d C, limit %d C", temperature / 1000, temperature % 1000,
        options_.max_temperature_c);
    TurnOff(State::kOffOverTemperature);
  } else if (readable && state_ == State::kOffOverTemperature && temperature <= limit - kCoolDownMillidegrees) {
    Log("cooled to %d.%03d C: exiting so that the panel is started afresh", temperature / 1000,
        temperature % 1000);
    stopping_ = true;
  }

  rusage usage{};
  getrusage(RUSAGE_SELF, &usage);
  period_.major_faults = static_cast<uint32_t>(usage.ru_majflt);
  period_.temperature_mc = readable ? temperature : -1;
  period_.state = state_;

  uint8_t stats[protocol::kStatsSize];
  protocol::EncodeStats(stats, period_);
  Send(stats, sizeof(stats));

  period_ = {};
  // A run of repeats that is still going counts on into the next period
  period_.longest_repeat_run = repeat_run_;

  next_report_at_ += kReportEvery;
  if (next_report_at_ <= now) next_report_at_ = now + kReportEvery;
}

void Panel::TurnOff(State state) {
  // Destroying the display is what stops the refresh thread, so that core 3 goes idle and cools
  display_.reset();
  state_ = state;
  frame_waiting_ = false;
  picture_ = Picture::kNone;
  repeat_run_ = 0;
}

void Panel::Send(const uint8_t *message, size_t size) {
  if (client_ < 0) return;

  // Never waits: an app that has stopped reading loses messages, it does not hold up the panel
  if (send(client_, message, size, MSG_DONTWAIT | MSG_NOSIGNAL) >= 0) return;
  if (errno == EAGAIN || errno == EWOULDBLOCK || errno == EINTR) return;

  DropClient(strerror(errno));
}

void Panel::DropClient(const char *reason) {
  Log("the app is gone: %s", reason);
  close(client_);
  client_ = -1;
  frame_waiting_ = false;
}

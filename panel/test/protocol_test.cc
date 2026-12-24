// Tests the panel program from the outside: starts it with --simulate, speaks the protocol to it over
// its socket as the app would, and reads what it says on stderr. No hardware and no root are needed.
//
//   panel-protocol-test <path to the panel binary>
#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <signal.h>
#include <stdarg.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/un.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

#include <functional>
#include <string>
#include <vector>

#include "../src/boot_dot.h"
#include "../src/protocol.h"

#ifndef CELESTIAL_VERSION
#error "build with -DCELESTIAL_VERSION (panel/build.sh does)"
#endif

namespace {

using Message = std::vector<uint8_t>;

const char *panel_binary = nullptr;
int failures_in_test = 0;

#define EXPECT(condition)                                                    \
  do {                                                                       \
    if (!(condition)) {                                                      \
      printf("    %s:%d: expected %s\n", __FILE__, __LINE__, #condition);    \
      ++failures_in_test;                                                    \
    }                                                                        \
  } while (0)

// For what the rest of a test cannot do without
#define REQUIRE(condition)                                                   \
  do {                                                                       \
    if (!(condition)) {                                                      \
      printf("    %s:%d: required %s\n", __FILE__, __LINE__, #condition);    \
      ++failures_in_test;                                                    \
      return;                                                                \
    }                                                                        \
  } while (0)

double Now() {
  timespec now;
  clock_gettime(CLOCK_MONOTONIC, &now);
  return now.tv_sec + now.tv_nsec / 1e9;
}

void WriteFile(const std::string &path, const std::string &content) {
  // Renamed into place, so the panel never reads half a number
  const std::string temporary = path + ".new";
  FILE *file = fopen(temporary.c_str(), "w");
  if (file == nullptr || fputs(content.c_str(), file) < 0 || fclose(file) != 0 ||
      rename(temporary.c_str(), path.c_str()) != 0) {
    perror(path.c_str());
    exit(1);
  }
}

bool Exists(const std::string &path) {
  struct stat status;
  return lstat(path.c_str(), &status) == 0;
}

// One run of the panel program in its own temporary directory.
class PanelProcess {
 public:
  PanelProcess() {
    char pattern[] = "/tmp/panel-test-XXXXXX";
    if (mkdtemp(pattern) == nullptr) {
      perror("mkdtemp");
      exit(1);
    }
    directory_ = pattern;
    socket_path = directory_ + "/panel.sock";
    thermal_path = directory_ + "/temperature";
    WriteFile(thermal_path, "45000\n");
  }

  ~PanelProcess() {
    if (process_ > 0) {
      kill(process_, SIGKILL);
      waitpid(process_, nullptr, 0);
    }
    if (log_ >= 0) close(log_);
    unlink(socket_path.c_str());
    unlink(thermal_path.c_str());
    rmdir(directory_.c_str());
  }

  // Starts `panel --simulate` on this run's socket and temperature file, plus the given flags.
  void Start(const std::vector<std::string> &flags = {}) {
    std::vector<std::string> arguments = {panel_binary, "--simulate", "--socket=" + socket_path,
                                          "--thermal-file=" + thermal_path};
    arguments.insert(arguments.end(), flags.begin(), flags.end());
    StartWith(arguments);
  }

  void StartWith(const std::vector<std::string> &arguments) {
    int pipe_ends[2];
    if (pipe(pipe_ends) != 0) {
      perror("pipe");
      exit(1);
    }

    process_ = fork();
    if (process_ == 0) {
      if (!notify_socket.empty()) setenv("NOTIFY_SOCKET", notify_socket.c_str(), 1);
      dup2(pipe_ends[1], STDOUT_FILENO);
      dup2(pipe_ends[1], STDERR_FILENO);
      close(pipe_ends[0]);
      close(pipe_ends[1]);

      std::vector<char *> argv;
      for (const std::string &argument : arguments) argv.push_back(const_cast<char *>(argument.c_str()));
      argv.push_back(nullptr);
      execv(argv[0], argv.data());
      perror(argv[0]);
      _exit(127);
    }

    close(pipe_ends[1]);
    if (log_ >= 0) close(log_);
    log_ = pipe_ends[0];
    fcntl(log_, F_SETFL, O_NONBLOCK);
  }

  // Everything the panel has printed since the last call to this or to Said().
  void ReadOutput() {
    char text[4096];
    ssize_t length;
    while ((length = read(log_, text, sizeof(text))) > 0) output.append(text, length);
  }

  // Whether the panel has printed this since the last line that matched. Each match is used up, so
  // the same line can be waited for twice.
  bool Said(const char *text) {
    ReadOutput();
    const size_t found = output.find(text, searched_);
    if (found == std::string::npos) return false;
    searched_ = found + strlen(text);
    return true;
  }

  bool WaitUntilSaid(const char *text, double seconds) {
    for (const double deadline = Now() + seconds; Now() < deadline; usleep(5000)) {
      if (Said(text)) return true;
    }
    return Said(text);
  }

  bool Running() {
    if (process_ <= 0) return false;
    int status;
    if (waitpid(process_, &status, WNOHANG) == 0) return true;
    exit_status_ = status;
    process_ = -1;
    return false;
  }

  // The exit status, or -1 if the panel is still running after this long or was killed by a signal.
  int WaitForExit(double seconds) {
    for (const double deadline = Now() + seconds; Running() && Now() < deadline;) usleep(5000);
    if (Running()) return -1;
    ReadOutput();
    return WIFEXITED(exit_status_) ? WEXITSTATUS(exit_status_) : -1;
  }

  void Signal(int signal) { kill(process_, signal); }

  void SetTemperature(int millidegrees) { WriteFile(thermal_path, std::to_string(millidegrees) + "\n"); }

  std::string socket_path;
  std::string thermal_path;
  // What the panel is told is systemd's socket. Empty for none.
  std::string notify_socket;
  std::string output;

 private:
  std::string directory_;
  pid_t process_ = -1;
  int exit_status_ = 0;
  int log_ = -1;
  size_t searched_ = 0;
};

// The app's end of the socket.
class Client {
 public:
  ~Client() {
    if (socket_ >= 0) close(socket_);
  }

  // Connects, waiting up to two seconds for a panel that is still starting.
  bool Connect(const std::string &path) {
    sockaddr_un address{};
    address.sun_family = AF_UNIX;
    strncpy(address.sun_path, path.c_str(), sizeof(address.sun_path) - 1);

    for (const double deadline = Now() + 2; Now() < deadline; usleep(5000)) {
      socket_ = socket(AF_UNIX, SOCK_SEQPACKET | SOCK_CLOEXEC, 0);
      if (connect(socket_, reinterpret_cast<const sockaddr *>(&address), sizeof(address)) == 0) return true;
      close(socket_);
      socket_ = -1;
    }
    return false;
  }

  enum class Received { kMessage, kNothing, kClosed };

  // The next message, waiting up to this long for it.
  Received Receive(Message *message, double seconds) {
    pollfd watched = {socket_, POLLIN, 0};
    const int timeout_ms = seconds <= 0 ? 0 : static_cast<int>(seconds * 1000) + 1;
    if (poll(&watched, 1, timeout_ms) <= 0) return Received::kNothing;

    uint8_t packet[256];
    const ssize_t size = recv(socket_, packet, sizeof(packet), MSG_TRUNC);
    if (size <= 0) return Received::kClosed;
    // MSG_TRUNC gives the packet's real length, which a test of an over-long message wants to see
    const size_t held = static_cast<size_t>(size) < sizeof(packet) ? static_cast<size_t>(size) : sizeof(packet);
    message->assign(packet, packet + held);
    return Received::kMessage;
  }

  // Receives for this long, or until on_message returns true. Returns whether it did.
  bool Listen(double seconds, const std::function<bool(const Message &)> &on_message) {
    Message message;
    for (const double deadline = Now() + seconds; Now() < deadline;) {
      const Received received = Receive(&message, deadline - Now());
      if (received == Received::kClosed) return false;
      if (received == Received::kMessage && on_message(message)) return true;
    }
    return false;
  }

  // Whether the panel closes this connection within the time.
  bool ClosedWithin(double seconds) {
    Message message;
    for (const double deadline = Now() + seconds; Now() < deadline;) {
      if (Receive(&message, deadline - Now()) == Received::kClosed) return true;
    }
    return false;
  }

  bool SendBytes(const Message &message) {
    return send(socket_, message.data(), message.size(), MSG_NOSIGNAL) == static_cast<ssize_t>(message.size());
  }

  bool SendFrame(uint8_t brightness = 60) {
    Message frame(protocol::kFrameSize, 0x40);
    frame[0] = protocol::kFrame;
    frame[1] = brightness;
    return SendBytes(frame);
  }

  bool SendOff() { return SendBytes({protocol::kOff}); }

 private:
  int socket_ = -1;
};

bool IsTick(const Message &message) {
  return message.size() == protocol::kTickSize && message[0] == protocol::kTick;
}

bool IsStats(const Message &message) {
  return message.size() == protocol::kStatsSize && message[0] == protocol::kStats;
}

// Answers every TICK with a FRAME for this long, as the app does, and returns the STATS that came.
std::vector<protocol::Stats> AnswerTicks(Client *client, double seconds) {
  std::vector<protocol::Stats> reports;
  client->Listen(seconds, [&](const Message &message) {
    if (IsTick(message)) client->SendFrame();
    if (IsStats(message)) reports.push_back(protocol::DecodeStats(message.data()));
    return false;
  });
  return reports;
}

// Collects STATS for this long without sending anything. ticks counts the TICKs that came meanwhile.
std::vector<protocol::Stats> CollectStats(Client *client, double seconds, int *ticks = nullptr) {
  std::vector<protocol::Stats> reports;
  client->Listen(seconds, [&](const Message &message) {
    if (IsTick(message) && ticks != nullptr) ++*ticks;
    if (IsStats(message)) reports.push_back(protocol::DecodeStats(message.data()));
    return false;
  });
  return reports;
}

// Waits for a STATS that satisfies the condition.
bool StatsCome(Client *client, double seconds, const std::function<bool(const protocol::Stats &)> &wanted) {
  return client->Listen(seconds, [&](const Message &message) {
    return IsStats(message) && wanted(protocol::DecodeStats(message.data()));
  });
}

// ---- the tests ----

void PrintsTheVersionItWasBuiltWithAndExitsZero() {
  PanelProcess panel;
  panel.StartWith({panel_binary, "--version"});
  EXPECT(panel.WaitForExit(5) == 0);
  EXPECT(panel.output == std::string(CELESTIAL_VERSION) + "\n");
}

void RejectsACommandLineItDoesNotUnderstandWithStatusTwo() {
  const std::vector<std::string> bad_flags = {"--frobnicate", "--refresh-hz=0", "--refreshes-per-frame=256",
                                              "--refresh-hz=fast", "--socket", "stray",
                                              "--rotate-degrees=45", "--rotate-degrees=360"};
  for (const std::string &flag : bad_flags) {
    PanelProcess panel;
    panel.StartWith({panel_binary, "--simulate", flag});
    const int status = panel.WaitForExit(5);
    if (status != 2) printf("    %s gave status %d\n", flag.c_str(), status);
    EXPECT(status == 2);
  }
}

void GreetsANewClientWithItsPacingAndSize() {
  struct Case {
    std::vector<std::string> flags;
    uint16_t refresh_hz;
    uint8_t refreshes_per_frame;
  };
  const Case cases[] = {
      {{}, 150, 5},
      {{"--refresh-hz=120", "--refreshes-per-frame=4"}, 120, 4},
      // A turned picture is the same frame to the app
      {{"--rotate-degrees=270"}, 150, 5},
  };

  for (const Case &expected : cases) {
    PanelProcess panel;
    panel.Start(expected.flags);
    Client client;
    REQUIRE(client.Connect(panel.socket_path));

    Message hello;
    REQUIRE(client.Receive(&hello, 2) == Client::Received::kMessage);
    REQUIRE(hello.size() == protocol::kHelloSize);
    EXPECT(hello[0] == protocol::kHello);
    EXPECT(memcmp(&hello[1], "CMP1", 4) == 0);
    EXPECT(protocol::GetU16(&hello[5]) == expected.refresh_hz);
    EXPECT(hello[7] == expected.refreshes_per_frame);
    EXPECT(hello[8] == 64);
    EXPECT(hello[9] == 64);

    struct stat socket_file;
    REQUIRE(stat(panel.socket_path.c_str(), &socket_file) == 0);
    EXPECT(S_ISSOCK(socket_file.st_mode));
    EXPECT((socket_file.st_mode & 0777) == 0660);
  }
}

void SendsTicksWithConsecutiveNumbersAtTheFrameRate() {
  struct Case {
    std::vector<std::string> flags;
    double ticks_per_second;
  };
  const Case cases[] = {
      {{}, 30},
      {{"--refresh-hz=120", "--refreshes-per-frame=2"}, 60},
  };

  for (const Case &expected : cases) {
    PanelProcess panel;
    panel.Start(expected.flags);
    Client client;
    REQUIRE(client.Connect(panel.socket_path));

    const int wanted = 46;
    std::vector<uint32_t> sequences;
    double first_at = 0, last_at = 0;
    client.Listen(5, [&](const Message &message) {
      if (!IsTick(message)) return false;
      last_at = Now();
      if (sequences.empty()) first_at = last_at;
      sequences.push_back(protocol::GetU32(&message[1]));
      return static_cast<int>(sequences.size()) == wanted;
    });

    REQUIRE(static_cast<int>(sequences.size()) == wanted);
    bool consecutive = true;
    for (size_t i = 1; i < sequences.size(); ++i) consecutive &= sequences[i] == sequences[i - 1] + 1;
    EXPECT(consecutive);

    const double measured = (wanted - 1) / (last_at - first_at);
    if (measured < expected.ticks_per_second * 0.95 || measured > expected.ticks_per_second * 1.05) {
      printf("    measured %.2f ticks a second, want %.0f\n", measured, expected.ticks_per_second);
      ++failures_in_test;
    }
  }
}

void ShowsOneFramePerBoundaryWhenTheClientAnswersEveryTick() {
  PanelProcess panel;
  panel.Start();
  Client client;
  REQUIRE(client.Connect(panel.socket_path));

  const double started = Now();
  const std::vector<protocol::Stats> reports = AnswerTicks(&client, 4.3);
  const double seconds = Now() - started;

  // About one STATS a second
  REQUIRE(reports.size() >= 4);
  EXPECT(reports.size() <= static_cast<size_t>(seconds) + 1);

  // The first report can cover boundaries from before the client was answering
  for (size_t i = 1; i < reports.size(); ++i) {
    const protocol::Stats &stats = reports[i];
    if (stats.frames_shown != stats.ticks || stats.ticks < 28 || stats.ticks > 32) {
      printf("    report %zu: ticks %u, frames_shown %u, late %u, worst overrun %u us\n", i, stats.ticks,
             stats.frames_shown, stats.late_ticks, stats.worst_overrun_us);
    }
    EXPECT(stats.frames_shown == stats.ticks);
    EXPECT(stats.ticks >= 28 && stats.ticks <= 32);
    EXPECT(stats.longest_repeat_run == 0);
    EXPECT(stats.late_ticks <= stats.ticks);
    EXPECT(stats.overrun_sum_us >= stats.worst_overrun_us);
    EXPECT(stats.temperature_mc == 45000);
    EXPECT(stats.state == protocol::State::kRunning);
  }
  EXPECT(panel.Said("showing the app's frames"));
}

void CountsRepeatsAndReturnsToTheBootDotThreeSecondsAfterTheLastFrame() {
  PanelProcess panel;
  panel.Start();
  // With no client the dot is the first thing shown
  EXPECT(panel.WaitUntilSaid("showing the boot dot", 2));

  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  AnswerTicks(&client, 0.7);
  EXPECT(panel.Said("showing the app's frames"));
  const double last_frame_at = Now();

  double dot_back_after = -1;
  std::vector<protocol::Stats> reports;
  client.Listen(4.6, [&](const Message &message) {
    if (dot_back_after < 0 && panel.Said("showing the boot dot")) dot_back_after = Now() - last_frame_at;
    if (IsStats(message)) reports.push_back(protocol::DecodeStats(message.data()));
    return false;
  });

  if (dot_back_after < 2.8 || dot_back_after > 3.4) {
    printf("    the boot dot came back %.2f s after the last frame\n", dot_back_after);
  }
  EXPECT(dot_back_after >= 2.8 && dot_back_after <= 3.4);

  // Every boundary since the last frame is a repeat, so the run only grows, by a second's worth of
  // boundaries each report. The dot's own pictures do not count as frames.
  REQUIRE(reports.size() >= 4);
  for (size_t i = 1; i < reports.size(); ++i) {
    EXPECT(reports[i].longest_repeat_run > reports[i - 1].longest_repeat_run);
    EXPECT(reports[i].frames_shown == 0);
    EXPECT(reports[i].ticks >= 28 && reports[i].ticks <= 32);
  }
  EXPECT(reports.back().longest_repeat_run >= 100);

  // A frame ends the run and takes the dot down again
  AnswerTicks(&client, 0.3);
  EXPECT(panel.Said("showing the app's frames"));
  EXPECT(StatsCome(&client, 2.5, [](const protocol::Stats &stats) { return stats.longest_repeat_run < 100; }));
}

void TurnsOffOnRequestKeepsReportingAndExitsZeroAtTheNextFrame() {
  PanelProcess panel;
  panel.Start();
  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  AnswerTicks(&client, 0.5);

  REQUIRE(client.SendOff());
  REQUIRE(StatsCome(&client, 2.5, [](const protocol::Stats &stats) {
    return stats.state == protocol::State::kOffByRequest;
  }));
  EXPECT(panel.Said("off: the app asked for it"));

  // Off: no boundaries, so no ticks, but the connection stays and the reports keep coming
  int ticks = 0;
  const std::vector<protocol::Stats> reports = CollectStats(&client, 2.3, &ticks);
  EXPECT(ticks == 0);
  REQUIRE(reports.size() >= 2);
  for (const protocol::Stats &stats : reports) {
    EXPECT(stats.state == protocol::State::kOffByRequest);
    EXPECT(stats.ticks == 0);
    EXPECT(stats.frames_shown == 0);
    EXPECT(stats.temperature_mc == 45000);
  }

  // A second OFF changes nothing
  EXPECT(client.SendOff());
  usleep(200 * 1000);
  EXPECT(panel.Running());

  REQUIRE(client.SendFrame());
  EXPECT(panel.WaitForExit(2) == 0);
  EXPECT(panel.Said("a frame arrived while off"));
  EXPECT(!Exists(panel.socket_path));
}

void AFrameFromALaterClientAlsoWakesAnOffPanel() {
  PanelProcess panel;
  panel.Start();
  {
    Client first;
    REQUIRE(first.Connect(panel.socket_path));
    REQUIRE(first.SendOff());
    REQUIRE(panel.WaitUntilSaid("off: the app asked for it", 2));
  }

  // The panel stays off with no client at all
  usleep(300 * 1000);
  EXPECT(panel.Running());

  Client second;
  REQUIRE(second.Connect(panel.socket_path));
  Message hello;
  REQUIRE(second.Receive(&hello, 2) == Client::Received::kMessage);
  EXPECT(hello.size() == protocol::kHelloSize && hello[0] == protocol::kHello);
  EXPECT(StatsCome(&second, 2.5, [](const protocol::Stats &stats) {
    return stats.state == protocol::State::kOffByRequest && stats.ticks == 0;
  }));

  REQUIRE(second.SendFrame());
  EXPECT(panel.WaitForExit(2) == 0);
}

void AnOffPanelThatOverheatsWaitsToCoolAndIgnoresFrames() {
  PanelProcess panel;
  panel.Start();
  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  REQUIRE(client.SendOff());
  REQUIRE(StatsCome(&client, 2.5, [](const protocol::Stats &stats) {
    return stats.state == protocol::State::kOffByRequest;
  }));

  panel.SetTemperature(85000);
  REQUIRE(StatsCome(&client, 2.5, [](const protocol::Stats &stats) {
    return stats.state == protocol::State::kOffOverTemperature;
  }));

  // The frame that would have woken it is now ignored
  EXPECT(client.SendFrame());
  CollectStats(&client, 1.3);
  EXPECT(panel.Running());

  panel.SetTemperature(60000);
  EXPECT(panel.WaitForExit(2.5) == 0);
}

void TurnsOffWhenTooHotWhateverTheAppSendsAndExitsZeroOnceTenDegreesCooler() {
  PanelProcess panel;
  panel.Start({"--max-temperature-c=82"});
  Client client;
  REQUIRE(client.Connect(panel.socket_path));

  // Just under the limit is still running
  panel.SetTemperature(81999);
  const std::vector<protocol::Stats> warm = AnswerTicks(&client, 2.3);
  REQUIRE(!warm.empty());
  EXPECT(warm.back().state == protocol::State::kRunning);
  EXPECT(warm.back().temperature_mc == 81999);

  panel.SetTemperature(82000);
  REQUIRE(StatsCome(&client, 2.5, [](const protocol::Stats &stats) {
    return stats.state == protocol::State::kOffOverTemperature && stats.temperature_mc == 82000;
  }));
  EXPECT(panel.Said("off: the processor is at 82.000 C"));

  // Frames neither light it nor make it exit, and neither does a temperature just short of the rest
  panel.SetTemperature(72001);
  int ticks = 0;
  EXPECT(client.SendFrame());
  EXPECT(client.SendOff());
  EXPECT(client.SendFrame());
  const std::vector<protocol::Stats> hot = CollectStats(&client, 2.3, &ticks);
  EXPECT(ticks == 0);
  REQUIRE(hot.size() >= 2);
  EXPECT(hot.back().state == protocol::State::kOffOverTemperature);
  EXPECT(hot.back().temperature_mc == 72001);
  EXPECT(hot.back().ticks == 0);
  EXPECT(panel.Running());

  panel.SetTemperature(72000);
  EXPECT(panel.WaitForExit(2.5) == 0);
  EXPECT(panel.Said("cooled to 72.000 C"));
}

void TurnsOffAtOnceWhenStartedTooHot() {
  PanelProcess panel;
  panel.SetTemperature(90000);
  panel.Start();
  EXPECT(panel.WaitUntilSaid("off: the processor is at 90.000 C", 0.5));

  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  int ticks = 0;
  const std::vector<protocol::Stats> reports = CollectStats(&client, 1.3, &ticks);
  EXPECT(ticks == 0);
  REQUIRE(!reports.empty());
  EXPECT(reports.back().state == protocol::State::kOffOverTemperature);
}

void ReportsMinusOneAndSaysSoWhenTheTemperatureCannotBeRead() {
  for (const char *content : {"", "warm\n"}) {
    PanelProcess panel;
    if (*content == '\0') {
      unlink(panel.thermal_path.c_str());
    } else {
      WriteFile(panel.thermal_path, content);
    }
    panel.Start();
    Client client;
    REQUIRE(client.Connect(panel.socket_path));

    const std::vector<protocol::Stats> reports = AnswerTicks(&client, 2.3);
    REQUIRE(reports.size() >= 2);
    EXPECT(reports.back().temperature_mc == -1);
    EXPECT(reports.back().state == protocol::State::kRunning);
    EXPECT(panel.Said("cannot read the temperature"));
    // Said once, not every second
    EXPECT(!panel.Said("cannot read the temperature"));
  }
}

void LetsANewConnectionReplaceTheOldOne() {
  PanelProcess panel;
  panel.Start();
  Client first;
  REQUIRE(first.Connect(panel.socket_path));
  Message message;
  REQUIRE(first.Receive(&message, 2) == Client::Received::kMessage);

  Client second;
  REQUIRE(second.Connect(panel.socket_path));
  EXPECT(first.ClosedWithin(1));

  REQUIRE(second.Receive(&message, 2) == Client::Received::kMessage);
  EXPECT(message.size() == protocol::kHelloSize && message[0] == protocol::kHello);
  EXPECT(second.Listen(1, IsTick));
  const std::vector<protocol::Stats> reports = AnswerTicks(&second, 2.3);
  REQUIRE(reports.size() >= 2);
  EXPECT(reports.back().frames_shown == reports.back().ticks);
}

void DropsAClientThatBreaksTheProtocolAndCarriesOn() {
  struct Case {
    const char *what;
    Message message;
  };
  Message short_frame(100, 0);
  short_frame[0] = protocol::kFrame;
  short_frame[1] = 50;
  Message long_frame(protocol::kFrameSize + 1, 0);
  long_frame[0] = protocol::kFrame;
  long_frame[1] = 50;
  Message dark_frame(protocol::kFrameSize, 0);
  dark_frame[0] = protocol::kFrame;
  dark_frame[1] = 0;
  Message glaring_frame(protocol::kFrameSize, 0);
  glaring_frame[0] = protocol::kFrame;
  glaring_frame[1] = 101;

  const Case cases[] = {
      {"a FRAME that is too short", short_frame},
      {"a FRAME that is a byte too long", long_frame},
      {"a FRAME with brightness 0", dark_frame},
      {"a FRAME with brightness 101", glaring_frame},
      {"an OFF with a byte after it", {protocol::kOff, 0}},
      {"a type the panel does not know", {0x7f}},
  };

  PanelProcess panel;
  panel.Start();
  for (const Case &broken : cases) {
    Client client;
    REQUIRE(client.Connect(panel.socket_path));
    REQUIRE(client.SendBytes(broken.message));
    const bool dropped = client.ClosedWithin(1);
    if (!dropped) printf("    the panel kept a client that sent %s\n", broken.what);
    EXPECT(dropped);
    EXPECT(panel.Said("it broke the protocol"));
  }

  EXPECT(panel.Running());
  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  const std::vector<protocol::Stats> reports = AnswerTicks(&client, 2.3);
  REQUIRE(reports.size() >= 2);
  EXPECT(reports.back().frames_shown == reports.back().ticks);
  EXPECT(reports.back().state == protocol::State::kRunning);
}

void ExitsZeroOnSigtermAndSigintAndRemovesItsSocket() {
  for (int signal : {SIGTERM, SIGINT}) {
    PanelProcess panel;
    panel.Start();
    Client client;
    REQUIRE(client.Connect(panel.socket_path));
    AnswerTicks(&client, 0.3);

    panel.Signal(signal);
    EXPECT(panel.WaitForExit(1) == 0);
    EXPECT(panel.Said("stopping on signal"));
    EXPECT(!Exists(panel.socket_path));
    EXPECT(client.ClosedWithin(1));
  }
}

void ExitsOnSigtermWhileOff() {
  PanelProcess panel;
  panel.Start();
  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  REQUIRE(client.SendOff());
  REQUIRE(panel.WaitUntilSaid("off: the app asked for it", 2));

  const double signalled_at = Now();
  panel.Signal(SIGTERM);
  EXPECT(panel.WaitForExit(1) == 0);
  // Not at the next one-second report: at once
  EXPECT(Now() - signalled_at < 0.3);
}

// systemd's end of the socket that NOTIFY_SOCKET names, an abstract one so that there is no file to remove.
class Systemd {
 public:
  Systemd() : name_("@panel-test-" + std::to_string(getpid())) {
    sockaddr_un address{};
    address.sun_family = AF_UNIX;
    memcpy(address.sun_path + 1, name_.data() + 1, name_.size() - 1);
    socket_ = socket(AF_UNIX, SOCK_DGRAM | SOCK_CLOEXEC | SOCK_NONBLOCK, 0);
    if (bind(socket_, reinterpret_cast<const sockaddr *>(&address),
             static_cast<socklen_t>(offsetof(sockaddr_un, sun_path) + name_.size())) != 0) {
      perror("bind systemd's socket");
      exit(1);
    }
  }
  ~Systemd() { close(socket_); }

  const std::string &name() const { return name_; }

  // How many keep-alives come within this time. Any other message is a failure of the test.
  int KeepAlivesWithin(double seconds) {
    int count = 0;
    for (const double deadline = Now() + seconds; Now() < deadline; usleep(5000)) {
      char message[64];
      ssize_t size;
      while ((size = recv(socket_, message, sizeof(message), 0)) >= 0) {
        EXPECT(std::string(message, static_cast<size_t>(size)) == "WATCHDOG=1");
        ++count;
      }
    }
    return count;
  }

 private:
  std::string name_;
  int socket_ = -1;
};

void TellsSystemdEverySecondThatItIsAliveLitOrOffAndStopsWhenItHangs() {
  Systemd systemd;
  PanelProcess panel;
  panel.notify_socket = systemd.name();
  panel.Start();
  const int lit = systemd.KeepAlivesWithin(3.5);
  EXPECT(lit >= 3 && lit <= 5);

  Client app;
  REQUIRE(app.Connect(panel.socket_path));
  app.SendOff();
  REQUIRE(panel.WaitUntilSaid("off: the app asked for it", 2));
  EXPECT(systemd.KeepAlivesWithin(3.5) >= 3);

  panel.Signal(SIGSTOP);
  systemd.KeepAlivesWithin(0.2);
  EXPECT(systemd.KeepAlivesWithin(2.5) == 0);
}

void ReplacesASocketFileLeftBehindByAPanelThatWasKilled() {
  PanelProcess panel;
  panel.Start();
  {
    Client client;
    REQUIRE(client.Connect(panel.socket_path));
  }
  panel.Signal(SIGKILL);
  panel.WaitForExit(1);
  REQUIRE(!panel.Running());
  REQUIRE(Exists(panel.socket_path));

  panel.Start();
  Client client;
  REQUIRE(client.Connect(panel.socket_path));
  Message hello;
  EXPECT(client.Receive(&hello, 2) == Client::Received::kMessage);
  EXPECT(hello.size() == protocol::kHelloSize);
}

void RefusesToStartOverAFileThatIsNotASocket() {
  PanelProcess panel;
  WriteFile(panel.socket_path, "precious\n");
  panel.Start();
  EXPECT(panel.WaitForExit(2) == 1);
  EXPECT(panel.Said("is not a socket"));
  EXPECT(Exists(panel.socket_path));
}

void RefusesToStartWhenItsSocketDirectoryIsMissing() {
  PanelProcess panel;
  panel.StartWith({panel_binary, "--simulate", "--socket=/nonexistent-directory/panel.sock"});
  EXPECT(panel.WaitForExit(2) == 1);
  EXPECT(panel.Said("cannot listen at /nonexistent-directory/panel.sock"));
}

void TheBootDotIsNineBluePixelsInTheTopRightCornerThatSwellAndFade() {
  uint8_t pixels[protocol::kPixelBytes];
  memset(pixels, 0xff, sizeof(pixels));
  boot_dot::Draw(500, pixels);

  int lit = 0;
  for (int y = 0; y < protocol::kHeight; ++y) {
    for (int x = 0; x < protocol::kWidth; ++x) {
      const uint8_t *pixel = &pixels[(y * protocol::kWidth + x) * 3];
      const bool in_corner = x >= 61 && y <= 2;
      if (in_corner) {
        ++lit;
        EXPECT(pixel[0] == 0 && pixel[1] == 0 && pixel[2] == boot_dot::BlueAt(500));
      } else if (pixel[0] != 0 || pixel[1] != 0 || pixel[2] != 0) {
        printf("    pixel %d,%d is lit\n", x, y);
        ++failures_in_test;
        return;
      }
    }
  }
  EXPECT(lit == 9);

  // Dimmest at the start of each two-second pulse, brightest in the middle, and never dark
  EXPECT(boot_dot::BlueAt(0) == boot_dot::kDimmestBlue);
  EXPECT(boot_dot::BlueAt(1000) == boot_dot::kBrightestBlue);
  EXPECT(boot_dot::BlueAt(2000) == boot_dot::kDimmestBlue);
  EXPECT(boot_dot::BlueAt(500) == boot_dot::BlueAt(1500));
  EXPECT(boot_dot::BlueAt(7300) == boot_dot::BlueAt(1300));
  for (int64_t at = 0; at < 1000; ++at) {
    EXPECT(boot_dot::BlueAt(at) <= boot_dot::BlueAt(at + 1));
    EXPECT(boot_dot::BlueAt(1000 + at) >= boot_dot::BlueAt(1001 + at));
    // A step of one from frame to frame, 33 ms apart, cannot be seen as a jump
    EXPECT(boot_dot::BlueAt(at + 33) - boot_dot::BlueAt(at) <= 4);
  }
  EXPECT(boot_dot::kDimmestBlue > 0);
}

struct Test {
  const char *behaviour;
  void (*run)();
};

const Test kTests[] = {
    {"prints the version it was built with and exits 0", PrintsTheVersionItWasBuiltWithAndExitsZero},
    {"rejects a command line it does not understand with status 2",
     RejectsACommandLineItDoesNotUnderstandWithStatusTwo},
    {"greets a new client with its pacing and size", GreetsANewClientWithItsPacingAndSize},
    {"sends ticks with consecutive numbers at the frame rate", SendsTicksWithConsecutiveNumbersAtTheFrameRate},
    {"shows one frame per boundary when the client answers every tick",
     ShowsOneFramePerBoundaryWhenTheClientAnswersEveryTick},
    {"counts repeats and returns to the boot dot three seconds after the last frame",
     CountsRepeatsAndReturnsToTheBootDotThreeSecondsAfterTheLastFrame},
    {"turns off on request, keeps reporting, and exits 0 at the next frame",
     TurnsOffOnRequestKeepsReportingAndExitsZeroAtTheNextFrame},
    {"a frame from a later client also wakes an off panel", AFrameFromALaterClientAlsoWakesAnOffPanel},
    {"an off panel that overheats waits to cool and ignores frames",
     AnOffPanelThatOverheatsWaitsToCoolAndIgnoresFrames},
    {"turns off when too hot whatever the app sends, and exits 0 once ten degrees cooler",
     TurnsOffWhenTooHotWhateverTheAppSendsAndExitsZeroOnceTenDegreesCooler},
    {"turns off at once when started too hot", TurnsOffAtOnceWhenStartedTooHot},
    {"reports -1 and says so once when the temperature cannot be read",
     ReportsMinusOneAndSaysSoWhenTheTemperatureCannotBeRead},
    {"lets a new connection replace the old one", LetsANewConnectionReplaceTheOldOne},
    {"drops a client that breaks the protocol and carries on", DropsAClientThatBreaksTheProtocolAndCarriesOn},
    {"exits 0 on SIGTERM and SIGINT and removes its socket", ExitsZeroOnSigtermAndSigintAndRemovesItsSocket},
    {"exits on SIGTERM at once while off", ExitsOnSigtermWhileOff},
    {"tells systemd every second that it is alive, lit or off, and stops when it hangs",
     TellsSystemdEverySecondThatItIsAliveLitOrOffAndStopsWhenItHangs},
    {"replaces a socket file left behind by a panel that was killed",
     ReplacesASocketFileLeftBehindByAPanelThatWasKilled},
    {"refuses to start over a file that is not a socket", RefusesToStartOverAFileThatIsNotASocket},
    {"refuses to start when its socket's directory is missing", RefusesToStartWhenItsSocketDirectoryIsMissing},
    {"the boot dot is nine blue pixels in the top right corner that swell and fade",
     TheBootDotIsNineBluePixelsInTheTopRightCornerThatSwellAndFade},
};

}  // namespace

int main(int argc, char **argv) {
  if (argc != 2) {
    fprintf(stderr, "usage: %s <path to the panel binary>\n", argv[0]);
    return 2;
  }
  panel_binary = argv[1];
  signal(SIGPIPE, SIG_IGN);
  setvbuf(stdout, nullptr, _IOLBF, 0);

  int failed = 0;
  for (const Test &test : kTests) {
    failures_in_test = 0;
    test.run();
    printf("%s  %s\n", failures_in_test == 0 ? "ok  " : "FAIL", test.behaviour);
    if (failures_in_test != 0) ++failed;
  }

  const int total = sizeof(kTests) / sizeof(kTests[0]);
  printf("\n%d of %d passed\n", total - failed, total);
  return failed == 0 ? 0 : 1;
}

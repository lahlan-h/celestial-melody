#ifndef CELESTIAL_PANEL_PANEL_H
#define CELESTIAL_PANEL_PANEL_H

#include <stddef.h>
#include <stdint.h>

#include <memory>

#include "display.h"
#include "options.h"
#include "process.h"
#include "protocol.h"

// The protocol loop: asks the app for one frame at each frame boundary, shows what arrives, and falls
// back to the boot dot when nothing does. It runs on the main thread and, once started, neither
// allocates nor logs except when something changes (a client comes or goes, the panel turns off).
class Panel {
 public:
  // listener and signals stay the caller's to close.
  Panel(const Options &options, int listener, int signals, std::unique_ptr<Display> display);
  ~Panel();

  // Serves until a signal, a frame that wakes an off panel, or the end of an over-temperature rest.
  // Returns the process's exit status. The panel is dark when it returns.
  int Run();

 private:
  enum class Picture { kNone, kBootDot, kAppFrames };

  void WaitUntilNeeded();
  void HandleActivity();
  void AcceptClient();
  void ReceiveMessages();
  void TakeFrame();
  void ShowNextFrame();
  void SendTick();
  void CountBoundary(int64_t boundary, bool app_frame_shown);
  void Report(int64_t now);
  void TurnOff(protocol::State state);
  void Send(const uint8_t *message, size_t size);
  void DropClient(const char *reason);

  const Options options_;
  const int listener_;
  const int signals_;
  std::unique_ptr<Display> display_;
  KeepAlive keep_alive_;

  // How long a frame stays on the panel
  const int64_t frame_period_;
  const int64_t started_at_;

  protocol::State state_ = protocol::State::kRunning;
  bool stopping_ = false;
  int exit_status_ = 0;

  int client_ = -1;
  // Two buffers, so that the newest whole FRAME is kept while the next message is read
  uint8_t frame_buffers_[2][protocol::kFrameSize] = {};
  uint8_t *incoming_ = frame_buffers_[0];
  uint8_t *newest_frame_ = frame_buffers_[1];
  bool frame_waiting_ = false;
  uint8_t boot_dot_pixels_[protocol::kPixelBytes] = {};

  Picture picture_ = Picture::kNone;
  int64_t last_frame_at_ = 0;
  int64_t last_boundary_at_ = 0;
  bool boundary_measured_ = false;
  uint32_t sequence_ = 0;
  uint16_t repeat_run_ = 0;

  int64_t next_report_at_;
  protocol::Stats period_ = {};
  bool temperature_complained_ = false;
};

#endif  // CELESTIAL_PANEL_PANEL_H

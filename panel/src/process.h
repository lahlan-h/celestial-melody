#ifndef CELESTIAL_PANEL_PROCESS_H
#define CELESTIAL_PANEL_PROCESS_H

#include <sys/socket.h>
#include <sys/un.h>

// What the process arranges for itself before it touches the panel.

// Writes one line to stderr, "panel: " first. It formats on the stack, so it is safe after start-up,
// when the panel no longer allocates.
void Log(const char *format, ...) __attribute__((format(printf, 1, 2)));

// Keeps SIGTERM and SIGINT away from every thread and returns a descriptor that becomes readable when
// one arrives, or -1.
int WatchTerminationSignals();

// Pins all of the process's memory in RAM, so that neither thread ever waits for the SD card to page
// something back in. A failure is reported and the panel runs on without it.
void LockMemory();

// Confines the calling thread to cores 0 to 2: core 3 belongs to the refresh thread. Returns false,
// having said why, if the kernel refuses.
bool KeepOffRefreshCore();

// Gives the calling thread the lowest realtime priority, so that a busy core cannot keep it from noticing a
// boundary: that would be counted as a late refresh, and would eat into the app's time to answer. Called
// before the refresh thread exists; the library gives that one a priority of its own.
void WakePromptly();

// Says once whether the matrix library's refresh thread got realtime priority and core 3. The library
// only prints a warning when it does not, and carries on with a picture that flickers.
void ReportRefreshThread();

// Tells systemd that the panel is alive (WatchdogSec= in celestial-panel.service). Outside systemd it does
// nothing.
class KeepAlive {
 public:
  KeepAlive();
  ~KeepAlive();
  KeepAlive(const KeepAlive &) = delete;
  KeepAlive &operator=(const KeepAlive &) = delete;

  // Never waits.
  void Send();

 private:
  int socket_ = -1;
  sockaddr_un systemd_{};
  socklen_t systemd_size_ = 0;
};

#endif  // CELESTIAL_PANEL_PROCESS_H

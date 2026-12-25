// panel: the only program that touches the LED matrix. It owns the matrix through
// hzeller/rpi-rgb-led-matrix and asks the app, over a socket, for one frame at each frame boundary.
// PROTOCOL.md describes the socket; README.md the flags and how the hardware settings were chosen.
#include <signal.h>
#include <unistd.h>

#include "display.h"
#include "listener.h"
#include "options.h"
#include "panel.h"
#include "process.h"

int main(int argc, char **argv) {
  const Options options = ParseOptions(argc, argv);

  // A client that goes away must be an error from send(), not the end of the process
  signal(SIGPIPE, SIG_IGN);

  // Everything from here to the display happens before the refresh thread exists, because that thread
  // inherits the blocked signals, the small stack and the memory lock.
  const int signals = WatchTerminationSignals();
  if (signals < 0) return 1;

  LockMemory();

  if (!KeepOffRefreshCore() && !options.simulate) return 1;

  if (!options.simulate) WakePromptly();

  // The group is the app's, and only root can hand a socket to a group it is not in
  const int listener = ListenForApp(options.socket_path, !options.simulate);
  if (listener < 0) return 1;

  std::unique_ptr<Display> display =
      options.simulate ? CreateSimulatedDisplay(options) : CreateMatrixDisplay(options);
  if (display == nullptr) {
    unlink(options.socket_path);
    return 1;
  }
  if (options.simulate) {
    Log("simulating: no hardware is driven");
  } else {
    ReportRefreshThread();
  }

  Panel panel(options, listener, signals, std::move(display));
  const int status = panel.Run();

  close(listener);
  unlink(options.socket_path);
  return status;
}

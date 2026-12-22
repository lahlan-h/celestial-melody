#include "process.h"

#include <dirent.h>
#include <errno.h>
#include <pthread.h>
#include <sched.h>
#include <signal.h>
#include <stdarg.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/signalfd.h>
#include <unistd.h>

namespace {

// The matrix library pins its refresh thread to the fourth core
constexpr int kRefreshCore = 3;
constexpr int kRefreshPriority = 99;

// Locked memory is resident in full, and a thread's stack is by default as large as the stack limit
// (8 MB unless the service lowers it). The refresh thread needs a few kilobytes; twice the smallest
// stack an arm64 thread may have leaves it plenty.
constexpr size_t kThreadStackBytes = 256 * 1024;

}  // namespace

void Log(const char *format, ...) {
  char line[256] = "panel: ";
  const size_t prefix = strlen(line);

  va_list arguments;
  va_start(arguments, format);
  int length = vsnprintf(line + prefix, sizeof(line) - prefix - 1, format, arguments);
  va_end(arguments);

  if (length < 0) return;
  size_t end = prefix + static_cast<size_t>(length);
  if (end > sizeof(line) - 2) end = sizeof(line) - 2;
  line[end++] = '\n';

  // One write, so that a line is never interleaved with the matrix library's own messages
  if (write(STDERR_FILENO, line, end) < 0) {
    // Nowhere left to say so
  }
}

int WatchTerminationSignals() {
  sigset_t signals;
  sigemptyset(&signals);
  sigaddset(&signals, SIGTERM);
  sigaddset(&signals, SIGINT);

  // Blocked before any other thread exists, so the refresh thread inherits the mask and a signal can
  // never interrupt a refresh
  const int error = pthread_sigmask(SIG_BLOCK, &signals, nullptr);
  if (error != 0) {
    Log("cannot block SIGTERM and SIGINT: %s", strerror(error));
    return -1;
  }

  const int descriptor = signalfd(-1, &signals, SFD_CLOEXEC | SFD_NONBLOCK);
  if (descriptor < 0) Log("cannot watch for SIGTERM and SIGINT: %s", strerror(errno));
  return descriptor;
}

void LockMemory() {
  pthread_attr_t attributes;
  pthread_attr_init(&attributes);
  pthread_attr_setstacksize(&attributes, kThreadStackBytes);
  const int error = pthread_setattr_default_np(&attributes);
  pthread_attr_destroy(&attributes);
  if (error != 0) Log("cannot make thread stacks small: %s", strerror(error));

  if (mlockall(MCL_CURRENT | MCL_FUTURE) != 0) {
    Log("cannot lock memory (%s): running on, but a refresh may wait for the SD card", strerror(errno));
  }
}

bool KeepOffRefreshCore() {
  if (sysconf(_SC_NPROCESSORS_CONF) <= kRefreshCore) return true;

  cpu_set_t cores;
  CPU_ZERO(&cores);
  for (int core = 0; core < kRefreshCore; ++core) CPU_SET(core, &cores);

  if (sched_setaffinity(0, sizeof(cores), &cores) != 0) {
    Log("cannot keep the protocol thread on cores 0 to %d: %s", kRefreshCore - 1, strerror(errno));
    return false;
  }
  return true;
}

void WakePromptly() {
  sched_param parameters{};
  parameters.sched_priority = sched_get_priority_min(SCHED_FIFO);
  if (sched_setscheduler(0, SCHED_FIFO, &parameters) != 0) {
    Log("cannot give the protocol thread realtime priority (%s): late ticks may be its own", strerror(errno));
  }
}

void ReportRefreshThread() {
  DIR *threads = opendir("/proc/self/task");
  if (threads == nullptr) {
    Log("WARNING: cannot list this process's threads (%s), so the refresh thread is unchecked",
        strerror(errno));
    return;
  }

  // The main thread's id is the process's id. The library starts exactly one more: the refresh thread
  const pid_t main_thread = getpid();
  int others = 0;
  while (const dirent *entry = readdir(threads)) {
    const pid_t thread = atoi(entry->d_name);
    if (thread <= 0 || thread == main_thread) continue;
    ++others;

    sched_param parameters{};
    cpu_set_t cores;
    CPU_ZERO(&cores);
    const int policy = sched_getscheduler(thread);
    sched_getparam(thread, &parameters);
    sched_getaffinity(thread, sizeof(cores), &cores);

    const bool realtime = policy == SCHED_FIFO && parameters.sched_priority == kRefreshPriority;
    const bool pinned = CPU_COUNT(&cores) == 1 && CPU_ISSET(kRefreshCore, &cores);
    if (realtime && pinned) {
      Log("refresh thread %d runs at SCHED_FIFO priority %d on core %d", thread, kRefreshPriority,
          kRefreshCore);
    } else {
      Log("WARNING: refresh thread %d %s and %s: expect the picture to flicker", thread,
          realtime ? "is realtime" : "did NOT get SCHED_FIFO priority 99",
          pinned ? "is pinned to core 3" : "is NOT pinned to core 3 alone");
    }
  }
  closedir(threads);

  if (others != 1) Log("WARNING: expected one refresh thread beside the main thread, found %d", others);
}

KeepAlive::KeepAlive() {
  const char *const name = getenv("NOTIFY_SOCKET");
  if (name == nullptr) return;

  const size_t length = strlen(name);
  if (length < 2 || length >= sizeof(systemd_.sun_path) || (name[0] != '/' && name[0] != '@')) {
    Log("cannot tell systemd that the panel is alive: NOTIFY_SOCKET is '%s'", name);
    return;
  }
  systemd_.sun_family = AF_UNIX;
  memcpy(systemd_.sun_path, name, length);
  // systemd writes the zero byte that begins an abstract socket's name as @
  if (name[0] == '@') systemd_.sun_path[0] = '\0';
  systemd_size_ = static_cast<socklen_t>(offsetof(sockaddr_un, sun_path) + length);

  socket_ = socket(AF_UNIX, SOCK_DGRAM | SOCK_CLOEXEC, 0);
  if (socket_ < 0) Log("cannot tell systemd that the panel is alive: %s", strerror(errno));
}

KeepAlive::~KeepAlive() {
  if (socket_ >= 0) close(socket_);
}

void KeepAlive::Send() {
  if (socket_ < 0) return;
  static constexpr char kAlive[] = "WATCHDOG=1";
  // One that is lost is made up for by the next, a second later
  sendto(socket_, kAlive, sizeof(kAlive) - 1, MSG_DONTWAIT | MSG_NOSIGNAL,
         reinterpret_cast<const sockaddr *>(&systemd_), systemd_size_);
}

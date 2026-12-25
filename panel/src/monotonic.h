#ifndef CELESTIAL_PANEL_MONOTONIC_H
#define CELESTIAL_PANEL_MONOTONIC_H

#include <stdint.h>
#include <time.h>

constexpr int64_t kNanosecondsPerSecond = 1000000000;
constexpr int64_t kNanosecondsPerMillisecond = 1000000;

// Nanoseconds on the clock that never jumps. The Pi has no clock battery, so wall time leaps when the
// network first sets it; every interval and deadline in the panel is measured on this clock instead.
inline int64_t MonotonicNanoseconds() {
  timespec now;
  clock_gettime(CLOCK_MONOTONIC, &now);
  return now.tv_sec * kNanosecondsPerSecond + now.tv_nsec;
}

inline timespec ToTimespec(int64_t nanoseconds) {
  timespec time;
  time.tv_sec = nanoseconds / kNanosecondsPerSecond;
  time.tv_nsec = nanoseconds % kNanosecondsPerSecond;
  return time;
}

#endif  // CELESTIAL_PANEL_MONOTONIC_H

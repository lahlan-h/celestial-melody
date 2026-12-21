#include "boot_dot.h"

#include <string.h>

#include "protocol.h"

namespace boot_dot {

uint8_t BlueAt(int64_t elapsed_milliseconds) {
  const int64_t half_pulse = kPulseMilliseconds / 2;
  const int64_t into_pulse = elapsed_milliseconds % kPulseMilliseconds;
  // Up for the first half, down for the second. The panel maps pixel values to light along the eye's
  // own curve, so a straight ramp of values is seen as an even swell.
  const int64_t risen = into_pulse < half_pulse ? into_pulse : kPulseMilliseconds - into_pulse;

  return kDimmestBlue + (kBrightestBlue - kDimmestBlue) * risen / half_pulse;
}

void Draw(int64_t elapsed_milliseconds, uint8_t *pixels) {
  memset(pixels, 0, protocol::kPixelBytes);

  const uint8_t blue = BlueAt(elapsed_milliseconds);
  for (int y = kTop; y < kTop + kSize; ++y) {
    for (int x = kLeft; x < kLeft + kSize; ++x) {
      pixels[(y * protocol::kWidth + x) * 3 + 2] = blue;
    }
  }
}

}  // namespace boot_dot

#ifndef CELESTIAL_PANEL_BOOT_DOT_H
#define CELESTIAL_PANEL_BOOT_DOT_H

#include <stdint.h>

// The boot dot is the panel's one built-in picture: a small blue dot in the top right corner whose
// light slowly rises and falls. It says "powered and alive, no picture from the app yet". The old
// build blinked the same nine pixels in the same blue while the Pi booted.
namespace boot_dot {

constexpr int kSize = 3;
// Top right corner: columns 61 to 63 of rows 0 to 2
constexpr int kLeft = 61;
constexpr int kTop = 0;

// One rise and fall. The old dot was a second on and a second off.
constexpr int64_t kPulseMilliseconds = 2000;

// The blue channel at the bottom and the top of the pulse. Never dark, so that a glance always finds
// the dot; never bright, because it may be the only light in a dark room.
constexpr uint8_t kDimmestBlue = 24;
constexpr uint8_t kBrightestBlue = 128;

// The dot's pixels are already dim, so the panel shows them at full brightness.
constexpr uint8_t kBrightness = 100;

// How bright the dot's blue is this long after the panel started.
uint8_t BlueAt(int64_t elapsed_milliseconds);

// Draws the picture (64 rows of 64 pixels, R G B) for this long after the panel started.
void Draw(int64_t elapsed_milliseconds, uint8_t *pixels);

}  // namespace boot_dot

#endif  // CELESTIAL_PANEL_BOOT_DOT_H

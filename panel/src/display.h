#ifndef CELESTIAL_PANEL_DISPLAY_H
#define CELESTIAL_PANEL_DISPLAY_H

#include <stdint.h>

#include <memory>

#include "options.h"

// The little the protocol loop needs from the LED matrix, so that the same loop runs with no hardware.
// Destroying a Display blanks the panel and stops whatever refreshes it.
class Display {
 public:
  virtual ~Display() = default;

  // Draws a whole picture (64 rows of 64 pixels, R G B) at a brightness from 1 to 100 where it cannot
  // be seen yet.
  virtual void Draw(const uint8_t *pixels, uint8_t brightness) = 0;

  // Waits for the next frame boundary. With show_drawn the picture drawn since the last boundary goes
  // on the panel at that boundary; without it the picture on the panel stays.
  virtual void WaitForBoundary(bool show_drawn) = 0;
};

// The real panel. Returns null, having said why on stderr, if the hardware cannot be set up.
std::unique_ptr<Display> CreateMatrixDisplay(const Options &options);

// A stand-in that keeps the frame boundaries with a timer and lights nothing.
std::unique_ptr<Display> CreateSimulatedDisplay(const Options &options);

#endif  // CELESTIAL_PANEL_DISPLAY_H

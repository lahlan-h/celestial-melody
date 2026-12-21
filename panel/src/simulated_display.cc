#include <errno.h>

#include "display.h"
#include "monotonic.h"

namespace {

// Frame boundaries on a fixed grid from the moment of creation, like the real panel's refresh thread:
// they come at their own pace whether or not anyone waits for them.
class SimulatedDisplay : public Display {
 public:
  explicit SimulatedDisplay(const Options &options)
      : period_(options.refreshes_per_frame * kNanosecondsPerSecond / options.refresh_hz),
        first_boundary_(MonotonicNanoseconds()) {}

  void Draw(const uint8_t *, uint8_t) override {}

  void WaitForBoundary(bool) override {
    // The first boundary after now. A caller that comes late has missed one and waits for the next,
    // which is what SwapOnVSync does on the hardware.
    const int64_t boundaries_passed = (MonotonicNanoseconds() - first_boundary_) / period_;
    const timespec boundary = ToTimespec(first_boundary_ + (boundaries_passed + 1) * period_);

    // An absolute deadline, so that an interrupted or late sleep never shifts the grid
    while (clock_nanosleep(CLOCK_MONOTONIC, TIMER_ABSTIME, &boundary, nullptr) == EINTR) {
    }
  }

 private:
  const int64_t period_;
  const int64_t first_boundary_;
};

}  // namespace

std::unique_ptr<Display> CreateSimulatedDisplay(const Options &options) {
  return std::make_unique<SimulatedDisplay>(options);
}

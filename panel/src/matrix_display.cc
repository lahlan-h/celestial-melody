#include <stdio.h>

#include <string>

#include "display.h"
#include "led-matrix.h"
#include "protocol.h"

namespace {

// The Adafruit RGB Matrix Bonnet with GPIO 4 and GPIO 18 soldered together, so that the Pi's pulse
// hardware ends each row's lit time and a delayed refresh thread can only ever add dark.
constexpr char kHardwareMapping[] = "adafruit-hat-pwm";

class MatrixDisplay : public Display {
 public:
  MatrixDisplay(rgb_matrix::RGBMatrix *matrix, unsigned refreshes_per_frame)
      : matrix_(matrix), offscreen_(matrix->CreateFrameCanvas()), refreshes_per_frame_(refreshes_per_frame) {
    // The library builds its colour table the first time a pixel is set. Doing that now keeps the
    // thousands of pow() calls out of the first frame.
    offscreen_->SetPixel(0, 0, 0, 0, 0);
  }

  // Deleting the matrix stops and joins the refresh thread, then clocks out one black picture
  // (RGBMatrix::Impl::~Impl), so nothing is left lit and core 3 goes idle.
  ~MatrixDisplay() override { delete matrix_; }

  void Draw(const uint8_t *pixels, uint8_t brightness) override {
    // The library scales a pixel by the canvas's brightness as the pixel is set, so this comes first
    offscreen_->SetBrightness(brightness);

    for (int y = 0; y < protocol::kHeight; ++y) {
      for (int x = 0; x < protocol::kWidth; ++x, pixels += 3) {
        offscreen_->SetPixel(x, y, pixels[0], pixels[1], pixels[2]);
      }
    }
  }

  void WaitForBoundary(bool show_drawn) override {
    if (show_drawn) {
      // The canvas that was on the panel comes back to be drawn on next
      offscreen_ = matrix_->SwapOnVSync(offscreen_, refreshes_per_frame_);
    } else {
      matrix_->SwapOnVSync(nullptr, refreshes_per_frame_);
    }
  }

 private:
  rgb_matrix::RGBMatrix *const matrix_;
  rgb_matrix::FrameCanvas *offscreen_;
  const unsigned refreshes_per_frame_;
};

}  // namespace

std::unique_ptr<Display> CreateMatrixDisplay(const Options &options) {
  rgb_matrix::RGBMatrix::Options matrix;
  matrix.hardware_mapping = kHardwareMapping;
  matrix.rows = protocol::kHeight;
  matrix.cols = protocol::kWidth;
  matrix.pwm_bits = options.pwm_bits;
  matrix.pwm_lsb_nanoseconds = options.pwm_lsb_nanoseconds;
  // Dithering the dimmest bits in time makes the refresh faster but leaves the thread no time to sleep
  matrix.pwm_dither_bits = 0;
  matrix.limit_refresh_rate_hz = options.refresh_hz;
  // The central setting: a refresh thread that sleeps out the rest of each refresh, where the library's
  // default spins on core 3 at the highest realtime priority and starves the kernel's own work there.
  matrix.disable_busy_waiting = !options.busy_wait;
  // The library's "Rotate" turns clockwise, and does it once, in its table of where each pixel is wired:
  // a turned picture costs nothing per frame. It reads the text only while the matrix is created.
  const std::string rotation = "Rotate:" + std::to_string(options.rotate_degrees);
  if (options.rotate_degrees != 0) matrix.pixel_mapper_config = rotation.c_str();

  rgb_matrix::RuntimeOptions runtime;
  runtime.gpio_slowdown = options.gpio_slowdown;
  // The library would switch the whole process to the user "daemon", which could not remove its socket
  runtime.drop_privileges = 0;

  rgb_matrix::RGBMatrix *matrix_driver = rgb_matrix::RGBMatrix::CreateFromOptions(matrix, runtime);
  if (matrix_driver == nullptr) {
    fprintf(stderr, "panel: the LED matrix could not be set up (the matrix library says why above)\n");
    return nullptr;
  }

  return std::make_unique<MatrixDisplay>(matrix_driver, options.refreshes_per_frame);
}

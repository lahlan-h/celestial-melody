#include "options.h"

#include <errno.h>
#include <getopt.h>
#include <stdio.h>
#include <stdlib.h>

#ifndef CELESTIAL_VERSION
#error "build with -DCELESTIAL_VERSION (panel/build.sh does)"
#endif

namespace {

constexpr int kUsageError = 2;

// --thermal-file is left out on purpose: it exists only so that tests can fake the temperature.
constexpr char kHelp[] =
    "panel: drives the 64x64 LED matrix and asks the app for one frame at each frame boundary\n"
    "\n"
    "  --socket=PATH              where to listen [/run/celestial/panel.sock]\n"
    "  --refresh-hz=N             hold the panel's refresh at this rate [150]\n"
    "  --refreshes-per-frame=N    refreshes each frame is shown for [5]\n"
    "  --pwm-lsb-ns=N             lit time of the dimmest colour bit, nanoseconds [65]\n"
    "  --pwm-bits=N               colour bits per channel [11]\n"
    "  --gpio-slowdown=N          slow the signal to the panel down by this much [1]\n"
    "  --rotate-degrees=N         turn the picture clockwise by 0, 90, 180 or 270 degrees [0]\n"
    "  --busy-wait                hold the refresh rate by spinning, not sleeping (for comparison)\n"
    "  --max-temperature-c=N      turn the panel off at this processor temperature [82]\n"
    "  --simulate                 no hardware: keep the frame boundaries with a timer\n"
    "  --version                  print the version and exit\n"
    "  --help                     print this and exit\n";

[[noreturn]] void RejectCommandLine(const char *problem, const char *detail) {
  fprintf(stderr, "panel: %s%s\n\n%s", problem, detail, kHelp);
  exit(kUsageError);
}

int ParseNumber(const char *flag, const char *text, int lowest, int highest) {
  char *end = nullptr;
  errno = 0;
  const long value = strtol(text, &end, 10);
  if (errno != 0 || end == text || *end != '\0' || value < lowest || value > highest) {
    fprintf(stderr, "panel: --%s=%s is not a whole number from %d to %d\n\n%s", flag, text, lowest, highest,
            kHelp);
    exit(kUsageError);
  }
  return static_cast<int>(value);
}

enum Flag {
  kSocket = 1,
  kRefreshHz,
  kRefreshesPerFrame,
  kPwmLsbNs,
  kPwmBits,
  kGpioSlowdown,
  kRotateDegrees,
  kBusyWait,
  kMaxTemperatureC,
  kSimulate,
  kThermalFile,
  kVersion,
  kHelpFlag,
};

constexpr option kFlags[] = {
    {"socket", required_argument, nullptr, kSocket},
    {"refresh-hz", required_argument, nullptr, kRefreshHz},
    {"refreshes-per-frame", required_argument, nullptr, kRefreshesPerFrame},
    {"pwm-lsb-ns", required_argument, nullptr, kPwmLsbNs},
    {"pwm-bits", required_argument, nullptr, kPwmBits},
    {"gpio-slowdown", required_argument, nullptr, kGpioSlowdown},
    {"rotate-degrees", required_argument, nullptr, kRotateDegrees},
    {"busy-wait", no_argument, nullptr, kBusyWait},
    {"max-temperature-c", required_argument, nullptr, kMaxTemperatureC},
    {"simulate", no_argument, nullptr, kSimulate},
    {"thermal-file", required_argument, nullptr, kThermalFile},
    {"version", no_argument, nullptr, kVersion},
    {"help", no_argument, nullptr, kHelpFlag},
    {nullptr, 0, nullptr, 0},
};

}  // namespace

Options ParseOptions(int argc, char **argv) {
  Options options;

  // The leading colon stops getopt printing its own messages: every refusal goes through one place
  int flag;
  while ((flag = getopt_long(argc, argv, ":", kFlags, nullptr)) != -1) {
    switch (flag) {
      case kSocket:
        options.socket_path = optarg;
        break;
      // HELLO carries the rate in 16 bits and the refreshes per frame in 8
      case kRefreshHz:
        options.refresh_hz = ParseNumber("refresh-hz", optarg, 1, 1000);
        break;
      case kRefreshesPerFrame:
        options.refreshes_per_frame = ParseNumber("refreshes-per-frame", optarg, 1, 255);
        break;
      // The matrix library has the last word on these three: it refuses values the hardware cannot do
      case kPwmLsbNs:
        options.pwm_lsb_nanoseconds = ParseNumber("pwm-lsb-ns", optarg, 1, 100000);
        break;
      case kPwmBits:
        options.pwm_bits = ParseNumber("pwm-bits", optarg, 1, 16);
        break;
      case kGpioSlowdown:
        options.gpio_slowdown = ParseNumber("gpio-slowdown", optarg, 0, 100);
        break;
      // The panel is square, so it can hang any of four ways up
      case kRotateDegrees:
        options.rotate_degrees = ParseNumber("rotate-degrees", optarg, 0, 270);
        if (options.rotate_degrees % 90 != 0) {
          RejectCommandLine("--rotate-degrees must be 0, 90, 180 or 270, not ", optarg);
        }
        break;
      case kBusyWait:
        options.busy_wait = true;
        break;
      case kMaxTemperatureC:
        options.max_temperature_c = ParseNumber("max-temperature-c", optarg, 11, 125);
        break;
      case kSimulate:
        options.simulate = true;
        break;
      case kThermalFile:
        options.thermal_file = optarg;
        break;
      case kVersion:
        puts(CELESTIAL_VERSION);
        exit(0);
      case kHelpFlag:
        fputs(kHelp, stdout);
        exit(0);
      case ':':
        RejectCommandLine(argv[optind - 1], " needs a value");
      default:
        RejectCommandLine("unknown flag ", argv[optind - 1]);
    }
  }

  if (optind < argc) RejectCommandLine("unexpected argument ", argv[optind]);
  if (options.socket_path[0] == '\0') RejectCommandLine("--socket needs a path", "");

  return options;
}

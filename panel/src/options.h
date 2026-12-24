#ifndef CELESTIAL_PANEL_OPTIONS_H
#define CELESTIAL_PANEL_OPTIONS_H

// Everything the command line can change. The defaults are the settings chosen for the device, so on
// the device the panel runs with no flags at all (see README.md for how they were chosen).
struct Options {
  const char *socket_path = "/run/celestial/panel.sock";
  int refresh_hz = 150;
  int refreshes_per_frame = 5;
  int pwm_lsb_nanoseconds = 65;
  int pwm_bits = 11;
  int gpio_slowdown = 1;
  // Clockwise: 0, 90, 180 or 270
  int rotate_degrees = 0;
  bool busy_wait = false;
  int max_temperature_c = 82;
  bool simulate = false;
  const char *thermal_file = "/sys/class/thermal/thermal_zone0/temp";
};

// Reads the command line. Prints the version or the help and exits for --version and --help; prints
// what is wrong and exits with status 2 for a flag it does not accept.
Options ParseOptions(int argc, char **argv);

#endif  // CELESTIAL_PANEL_OPTIONS_H

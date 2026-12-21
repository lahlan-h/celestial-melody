// Shows test pictures on the panel with nothing but hzeller's rpi-rgb-led-matrix in the way: no Node, no
// binding and none of celestial-melody's code. It answers what the Pi and the panel can do on their own.
// Every refresh of the panel is timed, and the Pi's temperature is logged with the result.
//
//   hwtest <picture> [--seconds=N] [--label=TEXT] [--font=FILE] [--frames=FILE]
//          [--refreshes-per-frame=N] [--frame-step=N] [--plain-priority=1] [--led-...]
//
// --plain-priority=1 leaves the measuring thread at ordinary priority, as the product's own threads are.
//
// Pictures:
//   hog     no picture and no panel: one thread at the refresh thread's priority and on its core, busy
//           without a break for --seconds (8 at most) and then gone. It stands in for the refresh thread
//           at a setting where that never sleeps, to see what else on core 3 still gets a turn
//   label   only the --label, for a test that can't draw its own
//   field   every pixel the same mid grey, to see flicker with nothing moving
//   dim     blocks of the dimmest greys and ambers, where the driver's low bits live
//   flicker mid grey over the top half and the dim blocks over the bottom, to judge both at once
//   still   the first frame of --frames, held
//   bar     a soft white bar crossing the panel at a steady speed
//   play    the frames of --frames in turn: one revolution of the record, drawn ahead of time on the Mac
#include <fcntl.h>
#include <math.h>
#include <pthread.h>
#include <sched.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#include <algorithm>
#include <string>
#include <vector>

#include "graphics.h"
#include "led-matrix.h"

using rgb_matrix::FrameCanvas;
using rgb_matrix::RGBMatrix;

static const int PANEL_SIZE = 64;
static const int BYTES_PER_PIXEL = 3;
static const int FRAME_BYTES = PANEL_SIZE * PANEL_SIZE * BYTES_PER_PIXEL;
static const double LABEL_SECONDS = 2.5;
static const double RATE_MEASURING_SECONDS = 1.0;
static const double BAR_PIXELS_PER_SECOND = 24;
static const double BAR_HALF_WIDTH = 1.5;
static const int MEASURING_THREAD_PRIORITY = 50;

static double now_seconds() {
  struct timespec now;
  clock_gettime(CLOCK_MONOTONIC, &now);
  return now.tv_sec + now.tv_nsec / 1e9;
}

static double temperature_celsius() {
  FILE *file = fopen("/sys/class/thermal/thermal_zone0/temp", "r");
  if (!file) return -1;
  int millidegrees = 0;
  if (fscanf(file, "%d", &millidegrees) != 1) millidegrees = -1000;
  fclose(file);
  return millidegrees / 1000.0;
}

static std::string read_file(const char *path) {
  std::string contents;
  FILE *file = fopen(path, "r");
  if (!file) return contents;
  char buffer[4096];
  size_t bytes_read;
  while ((bytes_read = fread(buffer, 1, sizeof(buffer), file)) > 0) contents.append(buffer, bytes_read);
  fclose(file);
  return contents;
}

static bool consume_flag(const char *argument, const char *name, std::string *value) {
  const size_t name_length = strlen(name);
  if (strncmp(argument, name, name_length) != 0 || argument[name_length] != '=') return false;
  *value = argument + name_length + 1;
  return true;
}

static void draw_frame(FrameCanvas *canvas, const uint8_t *frame) {
  for (int y = 0; y < PANEL_SIZE; y++) {
    for (int x = 0; x < PANEL_SIZE; x++) {
      const uint8_t *pixel = frame + (y * PANEL_SIZE + x) * BYTES_PER_PIXEL;
      canvas->SetPixel(x, y, pixel[0], pixel[1], pixel[2]);
    }
  }
}

static void draw_dim_blocks(FrameCanvas *canvas, int from_row) {
  static const int LEVELS[] = {2, 4, 8, 12, 16, 24, 32, 64};
  for (int y = from_row; y < PANEL_SIZE; y++) {
    for (int x = 0; x < PANEL_SIZE; x++) {
      const int level = LEVELS[x / 8];
      if (y < (from_row + PANEL_SIZE) / 2) canvas->SetPixel(x, y, level, level, level);
      else canvas->SetPixel(x, y, level, level / 2, 0);
    }
  }
}

// The bar's edges fade over a pixel, so it can sit between pixels and slide rather than hop
static void draw_bar(FrameCanvas *canvas, double centre_x) {
  for (int x = 0; x < PANEL_SIZE; x++) {
    const double coverage = std::min(1.0, std::max(0.0, BAR_HALF_WIDTH + 0.5 - fabs(x + 0.5 - centre_x)));
    const uint8_t level = 200 * coverage;
    for (int y = 0; y < PANEL_SIZE; y++) canvas->SetPixel(x, y, level, level, level);
  }
}

// One line a thread: which core it last ran on, how it is scheduled, and the CPU time it has used
static void print_threads(double running_seconds) {
  printf("threads (core, realtime priority, share of one core):");
  for (int thread_id = getpid(); thread_id < getpid() + 64; thread_id++) {
    char path[64];
    snprintf(path, sizeof(path), "/proc/self/task/%d/stat", thread_id);
    const std::string stat = read_file(path);
    if (stat.empty()) continue;

    // The fields after the thread's name, which is in brackets and can hold spaces
    const char *fields = strrchr(stat.c_str(), ')') + 2;
    unsigned long user_ticks = 0, system_ticks = 0;
    int core = -1, realtime_priority = -1;
    sscanf(fields,
           "%*c %*d %*d %*d %*d %*d %*u %*u %*u %*u %*u %lu %lu %*d %*d %*d %*d %*d %*d %*u %*u %*d %*u "
           "%*u %*u %*u %*u %*u %*u %*u %*u %*u %*u %*u %*u %*d %d %d",
           &user_ticks, &system_ticks, &core, &realtime_priority);
    const double cpu_seconds = (user_ticks + system_ticks) / (double)sysconf(_SC_CLK_TCK);
    printf("  [core %d, priority %d, %.0f%%]", core, realtime_priority, 100 * cpu_seconds / running_seconds);
  }
  printf("\n");
}

static const double LONGEST_HOG_SECONDS = 8;
static const int REFRESH_THREAD_PRIORITY = 99;
static const int REFRESH_THREAD_CORE = 3;

// Busy until its time is up, then returns. The clock is read without entering the kernel, so nothing but
// the kernel taking the core away can interrupt it, and nothing is needed from the kernel for it to stop
static void *hog_core(void *seconds_pointer) {
  const double until = now_seconds() + *(double *)seconds_pointer;
  while (now_seconds() < until) {
  }
  return NULL;
}

static int run_hog(double seconds) {
  seconds = std::min(seconds, LONGEST_HOG_SECONDS);
  pthread_t hog;
  pthread_create(&hog, NULL, hog_core, &seconds);

  // Priority and core are set the way the matrix library sets its refresh thread's (lib/thread.cc)
  struct sched_param scheduling;
  scheduling.sched_priority = REFRESH_THREAD_PRIORITY;
  if (pthread_setschedparam(hog, SCHED_FIFO, &scheduling) != 0) perror("could not make the hog realtime");
  cpu_set_t cores;
  CPU_ZERO(&cores);
  CPU_SET(REFRESH_THREAD_CORE, &cores);
  if (pthread_setaffinity_np(hog, sizeof(cores), &cores) != 0) perror("could not put the hog on core 3");

  printf("hog started for %.0f s\n", seconds);
  pthread_join(hog, NULL);
  printf("hog finished\n");
  return 0;
}

int main(int argc, char **argv) {
  setvbuf(stdout, NULL, _IOLBF, 0);

  if (argc >= 2 && strcmp(argv[1], "hog") == 0) {
    std::string hog_seconds = "6";
    for (int i = 2; i < argc; i++) consume_flag(argv[i], "--seconds", &hog_seconds);
    return run_hog(atof(hog_seconds.c_str()));
  }

  RGBMatrix::Options matrix_options;
  rgb_matrix::RuntimeOptions runtime_options;
  matrix_options.rows = PANEL_SIZE;
  matrix_options.cols = PANEL_SIZE;
  matrix_options.hardware_mapping = "adafruit-hat-pwm";
  // The test stays root, as celestial-melody does (dropPrivileges off in packages/ada5407)
  runtime_options.drop_privileges = 0;

  std::string all_flags;
  for (int i = 1; i < argc; i++) all_flags += std::string(argv[i]) + " ";

  if (!rgb_matrix::ParseOptionsFromFlags(&argc, &argv, &matrix_options, &runtime_options)) {
    rgb_matrix::PrintMatrixFlags(stderr);
    return 1;
  }
  if (argc < 2) {
    fprintf(stderr, "usage: hwtest <field|dim|flicker|still|bar|play> [flags]\n");
    return 1;
  }

  const std::string picture = argv[1];
  std::string seconds_flag = "12", label, font_path, frames_path, refreshes_per_frame_flag = "1", frame_step_flag = "1";
  std::string plain_priority_flag = "0";
  for (int i = 2; i < argc; i++) {
    if (consume_flag(argv[i], "--seconds", &seconds_flag) || consume_flag(argv[i], "--label", &label) ||
        consume_flag(argv[i], "--font", &font_path) || consume_flag(argv[i], "--frames", &frames_path) ||
        consume_flag(argv[i], "--refreshes-per-frame", &refreshes_per_frame_flag) ||
        consume_flag(argv[i], "--frame-step", &frame_step_flag) ||
        consume_flag(argv[i], "--plain-priority", &plain_priority_flag))
      continue;
    fprintf(stderr, "unknown flag %s\n", argv[i]);
    return 1;
  }
  const double seconds = atof(seconds_flag.c_str());
  const int refreshes_per_frame = atoi(refreshes_per_frame_flag.c_str());
  const int frame_step = atoi(frame_step_flag.c_str());

  std::string frames;
  if (picture == "still" || picture == "play") {
    frames = read_file(frames_path.c_str());
    if (frames.empty() || frames.size() % FRAME_BYTES != 0) {
      fprintf(stderr, "--frames must name a file of whole 64x64 RGB frames\n");
      return 1;
    }
  }
  const int frame_count = frames.size() / FRAME_BYTES;

  const double temperature_at_start = temperature_celsius();
  const double started_at = now_seconds();

  RGBMatrix *matrix = RGBMatrix::CreateFromOptions(matrix_options, runtime_options);
  if (!matrix) return 1;
  FrameCanvas *canvas = matrix->CreateFrameCanvas();

  if (!label.empty()) {
    rgb_matrix::Font font;
    if (!font.LoadFont(font_path.c_str())) {
      fprintf(stderr, "--font must name a BDF font to draw the label with\n");
      return 1;
    }
    // Drawn twice, as the first swap hands back the other of the panel's two canvases
    for (int buffer = 0; buffer < 2; buffer++) {
      canvas->Clear();
      rgb_matrix::DrawText(canvas, font, 22, 40, rgb_matrix::Color(120, 120, 120), label.c_str());
      canvas = matrix->SwapOnVSync(canvas);
    }
    usleep(LABEL_SECONDS * 1e6);
  }
  if (picture == "label") {
    matrix->Clear();
    delete matrix;
    return 0;
  }

  // Waking a moment late would read as a late refresh, so this thread is put ahead of everything but the
  // library's own refresh thread
  struct sched_param scheduling;
  scheduling.sched_priority = MEASURING_THREAD_PRIORITY;
  if (plain_priority_flag != "1" && sched_setscheduler(0, SCHED_FIFO, &scheduling) != 0)
    perror("could not make the measuring thread realtime");

  // The refresh rate as the panel is really running, which decides how far the bar moves each refresh
  int refreshes_while_measuring = 0;
  const double measuring_from = now_seconds();
  while (now_seconds() - measuring_from < RATE_MEASURING_SECONDS) {
    canvas = matrix->SwapOnVSync(canvas);
    refreshes_while_measuring++;
  }
  const double refresh_hz = refreshes_while_measuring / (now_seconds() - measuring_from);

  std::vector<double> refreshed_at;
  refreshed_at.reserve((size_t)(seconds * refresh_hz * 1.2) + 16);
  const double temperature_before_picture = temperature_celsius();
  const double picture_from = now_seconds();
  long refresh_number = 0;

  while (true) {
    const double now = now_seconds();
    if (now - picture_from >= seconds) break;

    if (picture == "field") canvas->Fill(96, 96, 96);
    else if (picture == "dim") draw_dim_blocks(canvas, 0);
    else if (picture == "flicker") {
      canvas->Fill(96, 96, 96);
      draw_dim_blocks(canvas, PANEL_SIZE / 2);
    }
    else if (picture == "still") draw_frame(canvas, (const uint8_t *)frames.data());
    else if (picture == "bar") {
      const double travelled = refresh_number * BAR_PIXELS_PER_SECOND / refresh_hz;
      draw_bar(canvas, fmod(travelled, PANEL_SIZE + 4 * BAR_HALF_WIDTH) - 2 * BAR_HALF_WIDTH);
    } else if (picture == "play") {
      const long frame_number = (refresh_number / refreshes_per_frame) * frame_step % frame_count;
      draw_frame(canvas, (const uint8_t *)frames.data() + frame_number * FRAME_BYTES);
    } else {
      fprintf(stderr, "unknown picture %s\n", picture.c_str());
      return 1;
    }

    canvas = matrix->SwapOnVSync(canvas);
    refreshed_at.push_back(now_seconds());
    refresh_number++;
  }

  const double finished_at = now_seconds();
  const double temperature_at_end = temperature_celsius();

  std::vector<double> gaps_ms;
  for (size_t i = 1; i < refreshed_at.size(); i++) gaps_ms.push_back((refreshed_at[i] - refreshed_at[i - 1]) * 1000);
  std::vector<double> sorted_gaps_ms = gaps_ms;
  std::sort(sorted_gaps_ms.begin(), sorted_gaps_ms.end());
  const auto gap_at = [&](double fraction) {
    return sorted_gaps_ms[std::min(sorted_gaps_ms.size() - 1, (size_t)(fraction * sorted_gaps_ms.size()))];
  };
  const double median_ms = gap_at(0.5);

  // A refresh that really ran late is followed by one of the usual length. When only this thread woke
  // late, the next gap is short by as much, and the panel saw nothing
  int late_refreshes = 0;
  std::string late_at;
  for (size_t i = 0; i + 1 < gaps_ms.size(); i++) {
    const bool is_long = gaps_ms[i] > median_ms * 1.2;
    const bool is_made_up_by_next = gaps_ms[i] + gaps_ms[i + 1] < median_ms * 2.2;
    if (!is_long || is_made_up_by_next) continue;
    late_refreshes++;
    if (late_refreshes <= 12) {
      char entry[48];
      snprintf(entry, sizeof(entry), " %.2fs(+%.1fms)", refreshed_at[i + 1] - picture_from, gaps_ms[i] - median_ms);
      late_at += entry;
    }
  }

  printf("--- %s%s%s\n", label.empty() ? "" : (label + ": ").c_str(), all_flags.c_str(), "");
  printf("refreshes: %zu in %.1f s = %.1f Hz | gap in ms: least %.3f, median %.3f, 99%% under %.3f, 99.9%% under %.3f, most %.3f\n",
         refreshed_at.size(), finished_at - picture_from, refreshed_at.size() / (finished_at - picture_from),
         gap_at(0), median_ms, gap_at(0.99), gap_at(0.999), gap_at(1));
  printf("late refreshes (over 1.2 of the median, and not made up by the next): %d%s%s\n", late_refreshes,
         late_refreshes ? ", at" : "", late_at.c_str());
  printf("temperature: %.1f C at start, %.1f C before the picture, %.1f C at end\n", temperature_at_start,
         temperature_before_picture, temperature_at_end);
  print_threads(finished_at - started_at);
  printf("realtime budget (sched_rt_runtime_us): %s", read_file("/proc/sys/kernel/sched_rt_runtime_us").c_str());

  matrix->Clear();
  delete matrix;
  return 0;
}

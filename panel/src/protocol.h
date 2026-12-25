// The wire format of the panel's socket. PROTOCOL.md is the reference; the app's side is
// internal/panelclient.
#ifndef CELESTIAL_PANEL_PROTOCOL_H
#define CELESTIAL_PANEL_PROTOCOL_H

#include <stddef.h>
#include <stdint.h>

namespace protocol {

constexpr int kWidth = 64;
constexpr int kHeight = 64;
constexpr size_t kPixelBytes = kWidth * kHeight * 3;

// Messages the panel sends
constexpr uint8_t kHello = 0x01;
constexpr uint8_t kTick = 0x02;
constexpr uint8_t kStats = 0x03;

// Messages the app sends
constexpr uint8_t kFrame = 0x01;
constexpr uint8_t kOff = 0x02;

constexpr char kMagic[] = {'C', 'M', 'P', '1'};

constexpr size_t kHelloSize = 10;
constexpr size_t kTickSize = 5;
constexpr size_t kStatsSize = 32;
constexpr size_t kFrameSize = 2 + kPixelBytes;
constexpr size_t kOffSize = 1;

constexpr uint8_t kMinBrightness = 1;
constexpr uint8_t kMaxBrightness = 100;

// What the panel is doing, as STATS reports it.
enum class State : uint8_t {
  kRunning = 0,
  kOffByRequest = 1,
  kOffOverTemperature = 2,
};

// One STATS period, about a second long.
struct Stats {
  uint32_t ticks;
  uint32_t frames_shown;
  uint32_t late_ticks;
  uint32_t worst_overrun_us;
  uint32_t overrun_sum_us;
  uint16_t longest_repeat_run;
  uint32_t major_faults;
  int32_t temperature_mc;
  State state;
};

inline uint8_t *PutU16(uint8_t *out, uint16_t value) {
  out[0] = value & 0xff;
  out[1] = value >> 8;
  return out + 2;
}

inline uint8_t *PutU32(uint8_t *out, uint32_t value) {
  out[0] = value & 0xff;
  out[1] = (value >> 8) & 0xff;
  out[2] = (value >> 16) & 0xff;
  out[3] = value >> 24;
  return out + 4;
}

inline uint16_t GetU16(const uint8_t *in) { return in[0] | (in[1] << 8); }

inline uint32_t GetU32(const uint8_t *in) {
  return in[0] | (in[1] << 8) | (in[2] << 16) | (static_cast<uint32_t>(in[3]) << 24);
}

inline void EncodeHello(uint8_t out[kHelloSize], uint16_t refresh_hz, uint8_t refreshes_per_frame) {
  *out++ = kHello;
  for (char letter : kMagic) *out++ = letter;
  out = PutU16(out, refresh_hz);
  *out++ = refreshes_per_frame;
  *out++ = kWidth;
  *out++ = kHeight;
}

inline void EncodeTick(uint8_t out[kTickSize], uint32_t sequence) {
  *out++ = kTick;
  PutU32(out, sequence);
}

inline void EncodeStats(uint8_t out[kStatsSize], const Stats &stats) {
  *out++ = kStats;
  out = PutU32(out, stats.ticks);
  out = PutU32(out, stats.frames_shown);
  out = PutU32(out, stats.late_ticks);
  out = PutU32(out, stats.worst_overrun_us);
  out = PutU32(out, stats.overrun_sum_us);
  out = PutU16(out, stats.longest_repeat_run);
  out = PutU32(out, stats.major_faults);
  out = PutU32(out, static_cast<uint32_t>(stats.temperature_mc));
  *out++ = static_cast<uint8_t>(stats.state);
}

// Reads a STATS message whose type and length the caller has checked.
inline Stats DecodeStats(const uint8_t in[kStatsSize]) {
  Stats stats;
  stats.ticks = GetU32(in + 1);
  stats.frames_shown = GetU32(in + 5);
  stats.late_ticks = GetU32(in + 9);
  stats.worst_overrun_us = GetU32(in + 13);
  stats.overrun_sum_us = GetU32(in + 17);
  stats.longest_repeat_run = GetU16(in + 21);
  stats.major_faults = GetU32(in + 23);
  stats.temperature_mc = static_cast<int32_t>(GetU32(in + 27));
  stats.state = static_cast<State>(in[31]);
  return stats;
}

}  // namespace protocol

#endif  // CELESTIAL_PANEL_PROTOCOL_H

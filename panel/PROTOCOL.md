# The panel protocol

How the app gets pictures onto the LED matrix. The `panel` program listens; the app connects. The
panel sets the pace: after every frame boundary it asks for one frame, and it shows what it was given
at a boundary, never in between.

This document is the reference. `src/protocol.h` is the panel's copy of the byte layouts and
`internal/panelclient` is the app's side.

## Transport

- A Unix socket of type `SOCK_SEQPACKET` at `/run/celestial/panel.sock` (the panel's `--socket` flag),
  mode 0660, owner root, group `celestial` when that group exists.
- One message per packet. A packet is never split and never merged with another.
- All integers are little-endian. The first byte of every message is its type. The two directions
  number their types separately: 0x01 from the panel is HELLO, 0x01 from the app is FRAME.
- One client at a time. A new connection replaces the old one: the panel closes the old connection and
  greets the new one.
- The panel never waits for the app. If the app stops reading and the socket's buffer fills, the
  panel's messages are dropped, not queued.

## Messages from the panel

### HELLO, type 0x01, 10 bytes

Sent once, first, on every new connection.

| Offset | Size | Field                 | Value                                              |
|-------:|-----:|-----------------------|----------------------------------------------------|
|      0 |    1 | type                  | 0x01                                               |
|      1 |    4 | magic                 | the bytes `C` `M` `P` `1`                          |
|      5 |    2 | `refresh_hz`          | u16: refreshes of the panel a second (150)         |
|      7 |    1 | `refreshes_per_frame` | u8: refreshes each frame is shown for (5)          |
|      8 |    1 | `width`               | u8: 64                                             |
|      9 |    1 | `height`              | u8: 64                                             |

A frame boundary comes every `refreshes_per_frame / refresh_hz` seconds: 33.3 ms, 30 a second, with
the defaults. A client must refuse a magic, width or height it does not expect.

### TICK, type 0x02, 5 bytes

| Offset | Size | Field      | Value                                                     |
|-------:|-----:|------------|-----------------------------------------------------------|
|      0 |    1 | type       | 0x02                                                      |
|      1 |    4 | `sequence` | u32: boundaries since the panel started, wrapping at 2^32 |

Sent right after each frame boundary while the panel is lit (state 0). It means: send one frame now.
The sequence counts boundaries, not messages on this connection: the first TICK a client sees can
carry any number, and a gap between two TICKs means the ones between were dropped because the client
was not reading. No TICKs are sent while the panel is off.

### STATS, type 0x03, 32 bytes

Sent about once a second in every state. It covers the period since the previous STATS, so the first
one on a connection can cover time from before the client connected.

| Offset | Size | Field                | Value                                                         |
|-------:|-----:|----------------------|---------------------------------------------------------------|
|      0 |    1 | type                 | 0x03                                                          |
|      1 |    4 | `ticks`              | u32: boundaries in the period (0 while off)                   |
|      5 |    4 | `frames_shown`       | u32: boundaries at which a new frame from the app went up     |
|      9 |    4 | `late_ticks`         | u32: boundaries that came more than 1000 µs late              |
|     13 |    4 | `worst_overrun_us`   | u32: the latest any boundary in the period was, µs            |
|     17 |    4 | `overrun_sum_us`     | u32: all the period's lateness added up, µs                   |
|     21 |    2 | `longest_repeat_run` | u16: most boundaries in a row without a new frame from the app |
|     23 |    4 | `major_faults`       | u32: major page faults of the panel process since it started  |
|     27 |    4 | `temperature_mc`     | i32: processor temperature, millidegrees C; -1 if unreadable  |
|     31 |    1 | `state`              | u8: 0 running, 1 off by request, 2 off by over-temperature    |

Exactly how the numbers are made:

- The panel reads the monotonic clock each time its wait for a boundary returns. A boundary's
  *overrun* is the time since the previous boundary minus `refreshes_per_frame / refresh_hz`, when
  that is positive. `late_ticks` counts overruns above 1000 µs; `worst_overrun_us` is the largest
  overrun of the period and `overrun_sum_us` the sum of all of them, late or not. The first boundary
  after the panel starts has nothing before it and is not measured. The clock is read on the panel's
  protocol thread, so a delay in waking that thread counts as lateness too.
- `frames_shown` counts only frames the app sent. The boot dot is not a frame, so
  `frames_shown / ticks` is the share of boundaries the app answered.
- `longest_repeat_run` is the longest the current run of boundaries without a new app frame got
  during the period. A run that is still going carries into the next period, so with no frames at all
  it grows by `ticks` from one STATS to the next. It stops at 65535 and returns to 0 when the panel
  turns off.
- `temperature_mc` is `/sys/class/thermal/thermal_zone0/temp`, read once per STATS.

## Messages from the app

### FRAME, type 0x01, 12290 bytes

| Offset | Size  | Field        | Value                                                          |
|-------:|------:|--------------|----------------------------------------------------------------|
|      0 |     1 | type         | 0x01                                                           |
|      1 |     1 | `brightness` | u8: 1 to 100, percent                                          |
|      2 | 12288 | pixels       | 64 rows, top row first; in a row 64 pixels, left first; R G B  |

Pixels are always full range, 0 to 255 a channel. Dimming is the `brightness` byte alone: the panel
hands it to the matrix library (`FrameCanvas::SetBrightness`), which scales each pixel by it and then
maps the result to light along the CIE 1931 curve.

### OFF, type 0x02, 1 byte

| Offset | Size | Field | Value |
|-------:|-----:|-------|-------|
|      0 |    1 | type  | 0x02  |

Blanks the panel and stops the thread that refreshes it, so that the processor core it ran on goes
idle. See "Off" below.

### Anything else

A message of an unknown type, a FRAME or OFF of the wrong length, or a FRAME whose brightness is 0 or
above 100 is a broken client: the panel says so on stderr and closes the connection. A packet of no
bytes cannot be told from the end of the connection and is treated as that.

## Pacing

While lit, the panel repeats these steps, one round per boundary:

1. **Draw.** If a FRAME is in hand, draw it where it cannot be seen yet.
2. **Wait** for the next frame boundary. If a frame was drawn it goes on the panel at that boundary,
   all at once; if not, the picture on the panel stays. That is a *repeat*.
3. **Take.** Read everything the socket holds. Of several FRAMEs only the newest is kept; the older
   ones are never shown.
4. **Ask.** Send TICK, and once a second STATS after it.

What follows from that order:

- A FRAME sent in answer to TICK *k* is taken after boundary *k*+1 and is on the panel from boundary
  *k*+2. To be taken in time it must arrive before boundary *k*+1, which leaves the app one whole
  frame period (33.3 ms) to draw and send it. The time from drawing to light is between one and two
  frame periods, and it is the same for every frame.
- A FRAME that arrives too late is taken one boundary later, and the panel repeats the old frame for
  one more boundary. A late frame is therefore a pause. It is never a jump and never a blank.
- The panel takes frames before it sends TICK, never after. The answer to a TICK can thus not be read
  together with the answer to the TICK before it, however fast the app is, so an app that sends one
  frame per TICK never has a frame dropped.
- The app must render **one** frame each time it wakes, however many TICKs are waiting: it reads them
  all and advances its animation by exactly one step. After a stall several TICKs are queued; answering
  each would put several frames in one take, of which all but the newest are dropped, and the animation
  would jump ahead.
- The app may also send a FRAME without a TICK. It is treated the same way: taken after the next
  boundary, shown at the one after.

## The boot dot

The panel has one picture of its own: a three-by-three blue dot in the top right corner (columns 61 to
63, rows 0 to 2) whose light rises and falls every two seconds. The panel shows it

- from the moment it starts, until the first FRAME;
- when no client is connected;
- when a client is connected but no FRAME has been taken for 3 seconds.

Once the dot is up it stays until the next FRAME is taken. TICKs continue while the dot is shown, and
`frames_shown` does not count it.

## Off

There are two ways to be off, and STATS's `state` says which.

**Off by request (state 1).** On OFF the panel blanks the LEDs and deletes the matrix, which stops the
refresh thread. It keeps the connection and keeps sending STATS, with `ticks` 0, and sends no TICKs.
The next FRAME, from this connection or a later one, makes the panel **exit with status 0**: systemd
starts it again, the hardware is set up from scratch, and the app reconnects and is greeted with a new
HELLO. That FRAME is not shown. So to light the panel again the app sends one FRAME unprompted, expects
the connection to close, and reconnects. A second OFF does nothing.

**Off by over-temperature (state 2).** When the processor reaches the panel's limit (82 °C unless
`--max-temperature-c` says otherwise) the panel turns off in the same way whatever the app wants. In
this state it reads FRAME and OFF and ignores them. When the processor is 10 °C below the limit the
panel exits with status 0 and systemd starts it again, lit and showing the boot dot. A panel that was
off by request when it overheated is in state 2 from then on, so after the restart the app must send
OFF again if it still wants the panel dark.

## What a client should do

1. Connect, retrying while the panel is absent or restarting.
2. Read HELLO; refuse a wrong magic or size.
3. Wait for a TICK. Read every other waiting message too (more TICKs, STATS). Render one frame, send
   one FRAME. If STATS says the panel is off by request (state 1), it will never send a TICK: an earlier
   client switched it off. Send a FRAME unprompted to wake it, or leave it off on purpose.
4. Treat the end of the connection as "the panel is restarting": go to 1.

# Display jitter: diagnosis, evidence and build plan

Written 21 December 2026 from one session of measurement on the laptop and on the Pi (`pi@celestial.local`,
Raspberry Pi Zero 2 W, app 0.2.2 on Node 22.24.0). Every measurement was taken against 0.2.2. One product
change was made afterwards, at your request: the panel setting (step 5). Every script and every raw
result is in [`diagnostics/`](../diagnostics); each claim below names the file that backs it.

Claims are marked **Proven** (a measurement, a reproduction, or your own observation of a controlled
comparison), or **Hypothesis** (with the test that would settle it).

## Summary

1. **The record looks uneven because of how it is drawn, not how it is timed.** Proven. The rotation picks
   the nearest source pixel, so details vanish, double and hop. Played with perfect timing from C++, the
   product's drawing still looked uneven to you (M2); a properly filtered drawing looked smooth (M3).
2. **The "twitch" is the drawing loop freezing, then jumping to catch up.** Proven that it freezes and why
   it jumps; the cause of the freezes is narrowed, not closed. The loop froze for 850 ms and 980 ms in
   tests, once exactly on a 758 ms garbage collection. On the running display the drawing thread stalls
   for 60 to 100 ms several times a minute, and the Pi is reading memory back from swap and the SD card
   the whole time.
3. **The panel and the Pi can show smooth, steady output.** Proven. With none of your code in the path the
   panel held 150 and 200 refreshes a second with a worst gap under 10 ms, and you rated that smooth.
4. **Node is not the obstacle.** Proven. The filtered drawing played through Node and the same binding
   looked smooth to you (M5), with no gap over 28 ms and no garbage collections.
5. **Decision: fix, don't rewrite.** Three contained changes: a filtered record drawing, a render loop
   paced by the panel that allocates nothing and never jumps, and less memory pressure on the Pi.
6. **A more serious problem turned up: the Pi reset itself three times during testing.** Each time the SD
   card stopped answering and the hardware watchdog rebooted the Pi. The cause is not known. This is
   probably your "restarted mid-download". It has to be found first, because it decides whether the gift
   can run unattended.
7. **The mimic cannot be used to judge smoothness.** Proven. It shows only every second frame.

## What you saw

Your observations, against what each test was. You did not know which was which when you rated them.

### Still pictures (flicker)

| Test | Panel setting | Refresh rate | Refresh thread's share of core 3 | You saw |
|---|---|---|---|---|
| F1 | product: dither 2, held to 200 Hz | 200.0 Hz | 100% | fine, no dimming or flicker |
| F6 | dither 1, held to 150 Hz | 150.1 Hz | 92% | good |
| F7 | pulse 65 ns, no dither, held to 150 Hz | 150.1 Hz | 92% | good |
| F2 | library defaults, not held | 110.8 Hz | 64% | slight dimming and flicker |
| F3 | dither 1, not held | 207.3 Hz | 89% | slight dimming and flicker |
| F4 | dither 2, not held | 362.4 Hz | 100% | much more noticeable |
| F5 | pulse 65 ns, not held | 205.8 Hz | 89% | much more noticeable |
| F8 | F1 with another program busy beside it | never ran: the Pi reset | | |

Source: `results/pi-watched-run.txt`.

### Moving pictures

Second run, at the F7 panel setting except M4, which is the product's own loop at the product's setting.

| Test | What it was | Measured | You saw |
|---|---|---|---|
| M1 | soft bar sliding, C++ | 150.0 Hz, worst gap 8.8 ms | smooth |
| M2 | product's drawing, one frame per refresh, C++ | 150.0 Hz, worst gap 8.4 ms | uneven |
| M3 | filtered drawing, one frame per refresh, C++ | 150.1 Hz, worst gap 8.1 ms | smooth |
| M4 | the product's own render loop in Node | 26.7 frames a second, worst gap 56 ms | uneven |
| M5 | filtered drawing through Node and the binding | 149.3 Hz, worst gap 28 ms, 0 collections | smooth, "liked the most" |
| M6 | filtered drawing at 30 frames a second, C++ | 150.1 Hz, worst gap 8.5 ms | smooth, "best-looking" |

Source: `results/pi-motion-steady.txt`. You could not tell whether lettering and stars sparkled.

In your words, the twitch in normal use is: "when the Pi lags the vinyl jumps position making it look
choppy, it jumps by 10 or so degrees when the lag spike hits." At 10 turns a minute the record moves 60°
a second, so a 10° jump is a freeze of about 170 ms.

## Diagnosis

### 1. Uneven motion: the record's drawing

**Proven.** `drawRecord` in `packages/display/src/record.ts` rotates by taking, for each panel pixel, the one
nearest pixel of a 64×64 copy of the cover. That copy is itself made by taking one pixel in ten from the
640-pixel cover (`album-art.ts`).

Following a single bright dot through one turn (180 frames), product drawing against a filtered reference
(`laptop/motion-analysis.ts`, `results/laptop-motion-analysis.txt`):

| | Product drawing | Filtered reference |
|---|---|---|
| Light the dot gives, in pixels' worth | 0 to 2 | 0.94 to 1.08 |
| Frames in which the dot vanishes (of 180), at four distances from the centre | 16, 4, 28, 24 | 0 |
| Step from frame to frame at the rim, where an even step is 0.99 px | 1.00 to 1.80 px | within 0.1 px of even |
| Mean distance off its true path | 0.26 to 0.30 px | 0.02 to 0.03 px |
| Change in the lettering's light from frame to frame, test cover | 4.23% | 1.76% |

The controlled comparison on the panel is M2 against M3: same C++ player, same timing, same panel setting,
only the drawing differs. You rated M2 uneven and M3 smooth. M4, the product's loop, had no long freeze in
that run and looked uneven in the same way.

Because this is in the frames themselves, the mimic shows it too. Open `results/record-viewer.html`
(made by `laptop/make-record-viewer.ts`) to see both drawings side by side.

### 2. The twitch: freezes in the render loop, turned into jumps

**Proven: the loop freezes.** The product's own `Screen`, record scene and `Matrix`, run in the released
image with Spotify and Wi-Fi left out (`pi/node-panel-test.mts`):

| Run | Length | Frames a second | Worst gap between frames | What coincided |
|---|---|---|---|---|
| M4, first run | 12 s | 25.4 | 980 ms | one draw took 955 ms |
| N1 | 45 s | 29.0 | 850 ms at 19.96 s | a 758 ms garbage collection at 19.96 s |
| M4, second run | 12 s | 26.7 | 56 ms | longest collection 22 ms |

A normal draw takes 0.82 to 0.85 ms (median), so the loop is not short of processor time.
Sources: `results/pi-motion.txt`, `results/pi-node-stalls.txt`, `results/pi-motion-steady.txt`.

**Proven: the running display stalls too.** Sampling the real display's drawing thread from outside for 327 s
(`pi/watch-drawing-thread.sh`, `results/pi-drawing-thread-in-product-5min.txt`): 27 tenth-of-a-second
samples in which the thread was busy 30 ms or more (it normally needs under 10), 9 at 60 ms or more, 2 at
90 to 100 ms; 4,180 reads from swap or the SD card charged to that thread; 147 samples in which it was
waiting on a disk read. Time spent waiting on the disk does not count as busy, so these understate how
long the record stood still.

**Proven: a freeze becomes a jump.** The scene works out the angle from the time that has passed
(`screen-thread-worker.ts`), so after a freeze the next frame is drawn where the record "should" be.
A 170 ms freeze is a 10° jump, which is what you described.

**Proven: the loop makes garbage every frame.** Each frame allocates several 12 kB buffers
(`outlinedRecord.slice()`, the status indicator's `frame.slice()`, the frame `drawRecord` returns,
`Buffer.from` in `Matrix.show`). N1 ran 23 collections in 45 s. The Node loop that plays ready-made frames
and allocates nothing ran 0 collections in 20 s and 12 s, with worst gaps of 27.7 ms and 28 ms (N2, M5).

**Proven: the Pi is under constant memory pressure.** With only the display running
(`results/pi-swap-activity-product-running.txt`, `results/pi-memory.txt`):

- 415 MB of memory: Node 89 MB, Docker's own programs 69 MB, Watchtower 12 MB.
- Swap in and out in every 5-second sample of a quiet minute, with bursts of 2.3 MB/s in.
- In 37 minutes of uptime: 795 MB swapped in, 1.1 GB swapped out, and about 4 GB of program files evicted
  and read again from the SD card. My tests are part of that total.

**Hypothesis: the freezes are long because the collector and the drawing code have to wait for memory that
has been swapped out or evicted, and SD reads on this card are slow.** It fits the page faults and the
disk waits above, but I have not shown a freeze that goes away when the pressure is removed.
*Test:* run N1 for 10 minutes as now, then again with Watchtower stopped and the drawing made
allocation-free; compare gaps over 50 ms and major page faults.

**Hypothesis: the pressure comes from 256 MB of the 415 MB being set aside for graphics (`CmaTotal`, from
`dtoverlay=vc4-kms-v3d`).** The kernel can lend that region to programs, so it is not simply lost, but only
21 MB of free memory lay outside it, against a 16 MB floor (`min_free_kbytes`). That would keep the kernel
reclaiming even with 86 MB "free". *Test:* boot with the overlay's reserve cut down (or the overlay removed,
since the device has no screen attached) and compare `pswpin`, `pswpout` and `pgmajfault` over ten minutes.

Not the cause: v0.2.2 (drawing on its own thread) **is** deployed, contrary to the brief. The twitch you
see is with it in place.

### 3. Frame pacing: a timer that drifts against the panel

**Proven, small.** The loop wakes on a 33.3 ms timer, then waits for the panel's next refresh (5 ms apart).
The two beat against each other: frames reach the panel 34.7 ms apart on median, 25 to 29 a second rather
than 30, and a frame sits 30 or 35 ms. M6 handed over one frame every fifth refresh instead, exactly 30 a
second, and was your best-looking test. So 30 frames a second is enough; higher rates are not needed.

### 4. Flicker

**Proven: still-picture flicker is a matter of the setting, not a limit of the panel.** All three settings
held to a fixed rate were steady to you (F1, F6, F7). All four left to run free dimmed and flickered.
The product's setting (F1) is one of the steady ones.

**Hypothesis: in normal use, flicker comes when the rest of the Pi is busy.** In your first viewing, with a
program starting other programs once a second, you reported the white dimming and flickering in most
tests. In the second viewing, with the Pi quiet, F1 was fine. Late refreshes rose several-fold whenever that
program ran (the same sweep: 7, 42, 5, 36 late refreshes quiet against 94, 93, 76, 83 busy;
`results/pi-rates.txt`, `results/pi-rates-rerun.txt`). The library's own README warns that other activity
on the Pi shows as flicker. F8 was the direct test and the Pi reset during it. *Test:* repeat F1 with and
without background activity while you watch, once the resets are understood.

By the code, the product's setting shows its two dimmest colour bits on a 50 Hz cycle
(`led-matrix.cc:143`, dither 2 at 200 Hz). You saw F1 as steady, so I have no evidence that this is visible.

### 5. The mimic

**Proven: it shows half the frames.** Over 20 s the render loop handed the mimic 588 frames and Ink wrote
295, about 14.7 a second (`laptop/mimic-timing.tsx`, `results/laptop-mimic-timing.txt`). Ink limits redraws
to one every 34 ms by default, which drops every second 33.3 ms frame. The mimic does show the drawing
problem (section 1). It cannot show freezes or flicker, which belong to the Pi.

### 6. The resets

The Pi reset itself three times today:

| When | What was happening | What was captured |
|---|---|---|
| 16:32 | test 9 of the first sweep: 20 s at the product's panel setting | nothing; connection lost |
| 17:17 | F8 starting, straight after F7 | `/usr/bin/docker: Input/output error` seven times, `SIGBUS: bus error` |
| 17:32 | within 7 s of stopping the display to start a test at the product's setting | `SIGBUS: bus error` in `docker` |

**Proven:** each was a watchdog reset, not a power cycle (`vcgencmd get_rsts` = 0x20). In the two with
output, programs failed because the SD card stopped returning data, about 30 to 45 s before the reset. That
order makes sense: systemd can no longer run, stops feeding the watchdog, and the watchdog (set to one
minute) restarts the Pi. After each reset the Pi booted normally and the root filesystem mounted clean with
no SD card errors in the new boot's log; the boot partition needed its "not properly unmounted" flag
cleared after the second and third (`results/pi-after-third-reset.txt`).

**Not known: why the SD card stops answering.** The kernel's own message is lost each time, because the
journal is kept in memory and nothing can be written to a card that is not answering. Three candidates:

- **The refresh thread starving something the SD card needs.** At the product's setting the refresh thread
  holds core 3 at 100% and top realtime priority, and core 3 takes a quarter of the SD card's interrupts
  (`results/pi-sd-driver-and-interrupts.txt`). All three resets came at or just after that setting; none
  came in about 24 test starts at settings where the thread sleeps, against 3 in about 25 at the product's.
  That split has roughly a 1 in 8 chance of happening by luck, so it is a lead, not proof. One version of
  this is ruled out: the SD card's interrupt thread was never on core 3 in 155,000 samples under hard SD
  reading (`results/pi-sd-interrupt-thread.txt`).

  The quarter is by design and cannot be changed by configuration. The Pi kernel hands each peripheral
  interrupt to the next active core in turn (`bcm2836_arm_irqchip_spin_gpu_irq`, called from
  `armctrl_ack_irq`), consults no affinity mask, and its interrupt chips have no `irq_set_affinity`
  (`drivers/irqchip/irq-bcm2836.c` and `irq-bcm2835.c`, branch `rpi-6.18.y` of `raspberrypi/linux`).
  So `irqaffinity=0-2` would do nothing here, and `isolcpus=3` cannot keep interrupts off core 3. The
  only lever is the refresh thread leaving the core often enough, which the panel setting now does
  (step 5).
- **The SD card.** A SanDisk 32 GB made in October 2015.
- **Power.** The panel and the Pi share the bonnet's supply. `get_throttled` read 0x0 before and during
  tests, but it is cleared by a reset, and I have not confirmed this board can report under-voltage at all.

*Tests, in order of cost:* keep the kernel's last words across a reset (below); run a loop of container
stops and starts at each panel setting with the kernel log streamed to the laptop; swap in a new SD card
and repeat; put a meter on the 5 V pins during a white picture. A bounded test that holds core 3 for a few
seconds while timing SD reads is built (`panel-tests.sh core_3_hog`) but has not been run.

A Watchtower update is exactly this situation: heavy SD writing while the panel is being refreshed.

## Decision: fix, not rewrite

| Question | Evidence | Answer |
|---|---|---|
| Can the panel and Pi be smooth at all? | M1, M3, M6: C++ only, worst gap under 10 ms, rated smooth | Yes |
| Can Node and the binding deliver that? | M5: worst gap 28 ms, 0 collections, rated smooth | Yes |
| Is the drawing fixable in place? | M2 against M3: only the drawing differs | Yes, one function |
| Are the freezes tied to the language? | They follow allocation and memory pressure; the loop that allocates nothing had none over 28 ms | Not shown to be |
| Does anything measured require Node to go? | No | Keep Node 22 |

A rewrite would replace working Spotify, Wi-Fi, settings and update code to fix a drawing function and a
40-line loop. The evidence does not support it.

**Fallback, with its trigger.** If, after steps 2 to 4 below, a one-hour run on the Pi still shows any gap
over 100 ms, move only the frame hand-over into a small C++ helper that Node feeds finished frames.
`pi/hwtest.cc play` is that helper in outline and never exceeded 9.6 ms. Everything else stays.

## Build plan

In order. Each step has a check that is a number or something you look at.

### Step 0. Find the reset cause, before anything else

- Keep the last kernel messages across a reset: the Pi's `ramoops` overlay stores them in memory meant to
  survive a warm reset. `ramoops.dtbo` is present in `/boot/firmware/overlays` on this Pi; that a watchdog
  reset on this board keeps the memory is still to be confirmed by trying it. At every start the app logs
  the reset cause (`vcgencmd get_rsts`) and anything found in `/sys/fs/pstore` (readable by root only).
- Make the journal persistent so ordinary history survives reboots.
- Run the provoking loop and the candidates' tests from section 6.
- **Check:** 50 container stop-and-start cycles and a 24-hour run with no reset, and a written cause.

### Step 1. Make the product measure itself

- The render loop counts frames, gaps over 50 ms, and the worst gap, and logs one line a minute with the
  temperature. This replaces guessing with a number for every later step and for the life of the gift.
- **Check:** the log line appears, and on today's build it shows the stalls measured above.

### Step 2. Draw the record properly

- In `packages/display`: rotate with filtering, sampling a cover kept at higher resolution and averaged
  down, into a frame the caller provides. Choose the cheapest method that passes the check; the reference
  in `diagnostics/laptop/reference-record.ts` is the measuring stick, not the implementation.
- **Check:** `motion-analysis.ts` against the new function: the dot never vanishes, its light stays within
  0.9 to 1.1, its steps stay within 0.15 px of even. Drawing a frame stays under 5 ms on the Pi. You rate
  the result against M3.

### Step 3. A render loop paced by the panel, which allocates nothing and never jumps

- In `packages/ada5407` and `packages/core`: one frame every N refreshes instead of a timer (N = 5 at
  150 Hz). All buffers made once. The record advances a fixed angle per frame shown, so a late frame is a
  brief pause, never a jump.
- **Check:** the step 1 log over an hour on the Pi: 30.0 frames a second, no gap over 50 ms, no
  collections in the drawing thread.

### Step 4. Take the pressure off the Pi's memory

- Ship built JavaScript and run `node dist/index.js`: no `tsx` and no esbuild on the Pi. This also meets
  "never compile on the Pi", which transpiling at start-up currently bends.
- Run the two memory tests from section 2 and keep what measurably helps.
- Decide Watchtower's future now that the settings page can prompt for updates: an update only when asked,
  with the panel blanked while it downloads, removes a 12 MB program and the riskiest SD activity.
- **Check:** swap-ins and major page faults over ten minutes, before and after, and the step 1 log.

### Step 5. Panel setting

- **Done on this branch, not yet released:** `packages/ada5407/src/index.ts` now uses F7 (pulse 65 ns, no
  dither, held to 150 Hz), which you rated as good and which leaves the refresh thread off its core 8% of
  the time. Nothing else changed. M5 ran these exact options through the same binding at 149.3 Hz.
- This is a fix for suspect 1 only. It is not known to stop the resets until the restart loop in step 0
  passes on the released build.
- Brightness is not measured. By the timings the LEDs are lit for about 73% of each refresh at F7 against
  about 55% at the old setting, so expect it somewhat brighter, not dimmer. Check it in the housing.
- **Check:** you rate the still pictures and brightness again; the step 0 restart loop passes.

### Step 6. Heat protection

Measured today: 42 to 51.5 °C in every test, no throttling. These were short runs and I don't know whether
the Pi was in the closed housing, so they are not a soak test.

Proposed, to be tuned from a two-hour soak in the closed housing:

| State | Enter at | Leave at | Action |
|---|---|---|---|
| Normal | | | full brightness, 30 frames a second |
| Warm | 65 °C | 60 °C | brightness to half; the LEDs are the largest heat source in the housing |
| Hot | 75 °C | 60 °C | blank the panel and stop refreshing it, by restarting into a waiting state |

- The Pi's firmware starts slowing the processor at 80 °C (Raspberry Pi documentation, "Frequency
  management and thermal control"), so 75 °C acts before it does.
- Lowering the frame rate is not in the table because drawing uses under 10% of one core; the refresh
  thread uses 92 to 100% of one core whatever is shown, so only stopping it cools the Pi.
- Temperature is logged every minute (step 1) and in every test script (`heat` in `panel-tests.sh`).
- **Check:** soak log stays under 65 °C in normal use; forcing the thresholds low shows each state working.

### Step 7. The mimic

- Raise Ink's redraw limit so every frame is written (`maxFps` in `render`).
- **Check:** `mimic-timing.tsx` shows frames written equal to frames handed over.

### Structure

One monorepo, as now. The split already suits adding screens: a screen is a `Scene` in `packages/display`
(pure drawing, tested on the laptop), `packages/ada5407` owns the panel and its pacing, `packages/core`
owns the app, `packages/ada5407-mimic` stands in for the panel. The changes above stay inside those
boundaries. `diagnostics/` stays as the acceptance tests for the Pi.

### What to keep

- Node 22: measured at 0.82 ms a frame, 48 to 50 °C, and deployed.
- Drawing on its own thread (v0.2.2).
- `isolcpus=3`, the hardware pulser and a fixed-rate refresh: F1, F6 and F7 are steady.

## What I got wrong along the way

- I expected fewer colour bits to raise the refresh rate. Measured: 8 bits without dither is 116 Hz.
- I first read the watchdog's countdown as "14 seconds from firing". It is normal.
- I suspected the SD card's interrupt thread was being starved on core 3. Measured: it never runs there.
- I described the 256 MB graphics reserve as memory lost. The kernel can lend it out; see section 2.
- I proposed steering interrupts away from core 3 with `irqaffinity=0-2`. The kernel source shows this Pi
  ignores it; see section 6.
- I said F7 would be dimmer than the product's setting. By the timings it should be brighter; see step 5.
- I started the last test (the product's loop at two panel settings) judging it no riskier than the display
  running normally. The Pi reset at its start. No further panel tests should run until step 0 is done.

## Files

- `diagnostics/laptop/`: test cover, reference drawing, motion analysis, mimic timing, viewer, test frames.
- `diagnostics/pi/`: `hwtest.cc` (C++ tester using only the matrix library), `node-panel-test.mts`,
  `panel-tests.sh` (the test groups), the watchers, `survey.sh`, `send-kit.sh`.
- `diagnostics/results/`: every raw output quoted above.

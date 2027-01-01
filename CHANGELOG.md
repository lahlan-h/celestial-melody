# Changelog

What changed in each release, newest first. A release is a `v<version>` tag: see [Releasing](README.md#releasing).

From 0.5.2 on, displays show an entry to their owners word for word, before an update and after it. So an entry is a
`## <version>` heading and under it nothing but bullets, one plain sentence each, without bold, links or backticks: at
most 12 of at most 240 characters. What it says in the tagged commit is what displays show. `dev/release-notes` reads it
and fails, and the release with it, when an entry cannot be shown.

## 0.6.0

- A new screen, Garden: a walled garden at night that grows with the books you read this year, under the moon as it
  is tonight.
- Every book you finish adds to it, a flower and a star at first, and the number you have read stands in the top
  right corner.
- The new Books page of the dashboard keeps what you have read, what you are reading and what you plan to read,
  and a book can be moved or removed at any time.
- Adding a book looks it up in Open Library and fills in the rest, and you can always type it in yourself, also
  without the internet.
- You can set a target for the year: at each quarter of the way the newest stars join into a figure, and at the
  target the great lily on the pond opens.
- Read on to twice your target and the whole garden stands in flower under a sky full of stars, where each book
  after that lights one more.
- Three new widgets for the corners of the planets screen say how many books you have read, how much of your
  target that is and how many are left.
- On 1 January the garden begins again, and earlier years stay on the Books page with their books and their
  gardens.
- The garden needs no internet, and only what you type into the search is sent to Open Library.
- If you ever go back to 0.5.4 it shows the planets instead of the garden and keeps every book, and after updating
  again you may have to choose the garden and its times in the schedule once more.

## 0.5.4

- The planets screen can now show our galaxy instead: the Milky Way seen from above, turning slowly round its
  bright core.
- Choose it on the dashboard under Corners and orbits, where it says In the middle, and go back to the planets
  whenever you like.
- The time and whatever you keep in the four corners stay where they are, and the galaxy dims round them so that
  they stay easy to read.
- Every so often a star in one of the galaxy's arms flares up and fades away again.
- On the hour the galaxy's core swells for a moment and the time turns gold.
- On Christmas Day and on a birthday the snow and the confetti fall over the galaxy too, while the lights and the
  bunting along the edges stay with the planets.
- If you ever go back to 0.5.3 it shows the planets, and the galaxy is there again after you update.

## 0.5.3

- A new screen, Forest: a clock over an enchanted forest that never stands still, where mushrooms glow, animals
  cross and birds fly over.
- There are six forests to choose from, some by day and some by night.
- The forest's clock can stand in nine places, in three sizes and eight colours, with or without the seconds and
  the date, or be switched off to leave only the forest.
- The forest can be given times in the schedule, like any other screen.
- On the weather screen the stars now fill the whole sky.
- The sky over the planets and over the Earth is not always as empty as it looks, so glance up now and then.
- The forests have a few shy inhabitants as well, for anyone who watches long enough.
- If you ever go back to 0.5.2 it shows the planets instead of the forest, and after updating again you may have
  to choose the forest and its times in the schedule once more.

## 0.5.2

- Each time in the schedule can now have its own brightness, for example dimmer at night.
- The schedule shows each time's brightness beside what it shows.
- On an iPhone, a birthday or an anniversary can now be set in one go.
- Before you install an update, the dashboard tells you what it brings, and you can read it again afterwards under
  Software.
- The display can now be tried out on a computer, without the panel, for testing.

## 0.5.1

- **A display that hangs another way up.** `--rotate-degrees=90`, `180` or `270` in `CELESTIAL_PANEL_ARGS`
  turns the picture clockwise ([the panel's flags](panel/README.md#flags)). It is set on the card before the
  display leaves, not on the dashboard. A release before this one does not start its panel with the flag, so
  such a display also needs this release as its [factory copy](device/README.md#replacing-the-factory-copy).
  Not yet seen on a real panel.
- The README is shorter. How a display is prepared for its owner moved to
  [device/README.md](device/README.md#preparing-a-display-for-its-owner).

## 0.5.0

Nobody could look at a real panel for this release. Everything below was checked in the preview (`make dev`), in
golden frames and on the simulated device of `make test-update`, and not on the hardware:
[what that leaves open](#what-050-has-not-been-checked-on).

### New

- **Christmas Day.** All day on 25 December snow falls over whatever the display shows, with lights along the
  edges. It begins and ends at midnight by the display's own clock. "Christmas" in Settings, "Special days",
  switches it off.
- **Birthday decorations.** All day on the birthday confetti falls instead, with bunting along the top and
  streamers down the sides. The day is the one already set under "Special days"; without a date nothing happens,
  and a 29 February birthday is kept on 28 February in other years. A birthday on 25 December is a birthday. The
  piece that winds the planets back still plays at 8:00 and 20:00. "Birthday decorations" switches the confetti
  off.
- **Christmas countdown.** From 30 November to 24 December a corner of the Planets screen can count the days
  until Christmas. It is offered in "Corners and orbits" on those days only, and stands in place of what that
  corner shows until the 25th. A corner that was chosen counts again the next year, until it is set to "Off".
- **Forecast preview.** Looking ahead on the dashboard's Weather page, by dragging the sun or opening a coming
  day, shows that weather on the panel too, with `+2H` or `+1D` under the temperature so that nobody takes it for
  the weather now. The panel goes back to what it was showing when the looking is over: at once when the page is
  left or the phone is locked, after 20 seconds when the phone has gone without a word, and after two minutes
  when the page stays open on an entry that nobody touches. It works from the last forecast the display fetched,
  so also without the internet.

The decorations are drawn over the four screens only: not over a setup code, a test pattern, a piece for a
special day or the start-up. The lights, the bunting and the streamers go only where the picture is dark, so they
cover nothing. A photo that fills the panel therefore gets the snow or the confetti without them.

### For whoever works on it

- `make dev` can pretend any date and time: "Pretended time" in the Preview sheet, or `now` in `PATCH /api/dev`.
- `make test-update` now also updates a device from 0.4.0 with settings, a PIN, photos, a Spotify login and a
  forecast on the card, lets a trial of this release fail and roll back, and goes back by hand.
- `dev/go test -run '^$' -bench Render ./internal/director/` times a whole frame on an ordinary day, on Christmas
  Day and on the birthday.
- New in the API: `planets.christmas_countdown`, `special_days.christmas_decorations` and
  `special_days.birthday_decorations` in the settings; `display.christmas_countdown_offered` and the reason
  `forecast` in the status; `PUT` and `DELETE /api/display/forecast-preview`.
- `dev/go` builds without the stamp of the commit, which failed on GitHub's runners, and the workflow gives only
  its release job the right to publish and both jobs a time limit.
- Notifications to systemd go out with `send`. A `write` to an abstract socket crashes the kernel of GitHub's
  runners inside a Docker container (CVE-2026-99848, in AppArmor), which hung the tests there and sometimes took
  the runner with it. No device was affected: its systemd listens at a path, and nothing confines the app.

### Updating from 0.4.0

Install it from Settings, "Software", as any release. Everything on the card is kept. The three new settings
are unknown to 0.4.0, which keeps them in the file untouched, so going back to 0.4.0 and forward again loses
nothing.

### What 0.5.0 has not been checked on

- **The real panel.** How the snow, the confetti and the lights look in LEDs, their brightness, and whether they
  stay smooth on a Pi Zero 2 W are known only from the preview and from drawing times measured on a laptop:
  on Christmas Day a whole frame takes about two millionths of a second longer, which is 3% of the dearest
  screen's, and nothing is allocated.
- **An update on a real device.** No device has installed a release over the air yet. The update tests run the
  real programs of both versions, but on a simulated device with a simulated panel.

## 0.4.0

The first release of the display as it is now: four programs under systemd, releases that are kept only once
they have proved healthy, the Planets, Weather, Photos and Music screens, a schedule, and four pieces for special
days.

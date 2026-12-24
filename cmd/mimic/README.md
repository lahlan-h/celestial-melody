# The mimic device: quick start and operation guide

`make mimic` is a display with no panel and no Pi. The terminal shows the picture the panel would show and, beside
it, what the device says about itself. Keys stand in for what only hardware can do, such as losing the Wi-Fi or
running hot, and the dashboard is served to the laptop and to phones on the same network.

It is the same app that runs on a display, started as `make dev` starts it. Flicker, brightness, smoothness and
heat belong to the real panel and are not shown: [the hardware run](../../device/acceptance/README.md) is for
those.

## Quick start

1. Start Docker.
2. Make the terminal window large: at least 108 columns by 36 rows.
3. From the top of the repository, start the mimic. The first start builds the dashboard and takes a few minutes.

   ```bash
   make mimic
   ```

4. Watch the picture on the left. Press `m` to start music and `m` again to stop it: every letter shown before a
   line is a key.
5. Open the dashboard: <http://localhost:8080> on the laptop, or the address after "From a phone" in a phone's
   browser, with the phone on the same Wi-Fi.
6. Press `q` to stop.

## Operation

### Starting and stopping

Docker has to be running, and `make dev` must not be: the two share a port. The terminal has to show 24-bit
colour, as iTerm, the terminals of editors and the Terminal of a recent macOS do. A window that is too small says
so, and the picture appears as soon as it is made larger.

`q` or Ctrl-C stops the mimic and gives the terminal back. Make then reports `Error 1` after Ctrl-C, which means
nothing: `make dev` does the same.

### What the screen shows

The picture on the left is drawn from the very frames the panel would be sent. On the right, top to bottom:

| Lines | What they say |
| --- | --- |
| Wi-Fi network, Signal, Address | The home network the device is on. They are made up: the mimic is on no Wi-Fi of its own. |
| Internet, Set-up | Whether the device gets answers from the internet, and whether first-time set-up is under way. |
| Showing, Brightness | What is on the panel and why, in the app's own words: `photos (chosen)`, `now-playing (music)`, `setup`. |
| Music, Clock, Time zone | The display's own clock, in the zone of the place chosen for the weather. |
| Temperature, Card, Photos | The processor, and the room left on the memory card. |
| Version, Update | The running version and what the updater reports. |
| Dashboard, From a phone | Where to open the dashboard: on this laptop, and from a phone. |
| Log | The last lines the app logged. |

A value in yellow is one that is out of the ordinary.

### The keys

A letter before a line is the key that changes that line. Each press goes one step, and the screen answers at once.

| Key | What it does | What to look for |
| --- | --- | --- |
| `w` | Starts first-time set-up, as on a display that has no Wi-Fi. Again ends it and joins "Preview Wi-Fi". | The panel shows its set-up codes, and the dashboard asks for the Wi-Fi details. The password `wrong` makes joining fail. |
| `i` | Cuts the internet, or brings it back. | The line reads "cut, not noticed yet" until the display has asked for the weather or the music twice without an answer. |
| `m` | Starts or stops music, as if Spotify were playing. | The record takes over the panel, unless "Switch to music when it plays" is off in Settings. |
| `c` | Makes the clock lose its time, or get it back, as on a display that has not yet heard the time from the network. | What the panel and the dashboard show in place of a time they cannot trust. |
| `t` | Warms the processor: 48 °C, 76 °C, 85 °C, and round again. | At 76 °C the panel dims; at 85 °C it goes off. |
| `f` | Fills the memory card, or empties it. | The dashboard says that a change could not be saved. |
| `u` | Steps the update: none, available, installing, failed, and round again. | What the dashboard's Settings say about the update at each step. |
| `q` | Stops the mimic. | |

The same switches are on the dashboard under Settings, "Preview", and either way of turning one shows in the
other. One thing is only there: "Pretended time", which sets the display's clock to any day and time.

### Testing from a phone

The screen gives an address after "From a phone", such as `192.168.1.23:8080`. With the phone on the same Wi-Fi as
the laptop, type it into the phone's browser. The phone then uses the mimic as it would a display at home: it is
asked for the PIN if one is set, and while set-up is under way it gets the set-up page and nothing else.

- **The codes on the panel do not lead there.** They are those of the made-up network, so scanning one from the
  terminal opens an address where nothing answers. Type the address from the screen instead.
- **The address is the laptop's**, found when the mimic starts, on the network the laptop's traffic leaves by. It
  changes when the laptop changes network: stop the mimic and start it again. If the line shows "—", the laptop is
  on no network that `make mimic` could find; `ipconfig getifaddr en0` names the address of a Mac's Wi-Fi.
- **If the phone gets no answer**, check that it is on the same Wi-Fi and not on mobile data or a guest network,
  that neither has a VPN on, and that the Mac's firewall, if it asks, is allowed to let Docker take incoming
  connections.
- **Everybody on that network can open it**, switches included, as they could a real display without a PIN. On a
  network you do not trust use `make dev`, which answers the laptop alone and is otherwise the same without the
  terminal's picture.

### Some things to try

| To see | Do this |
| --- | --- |
| First-time set-up, from the phone | Press `w`, open the address on the phone, enter any network name and password. Try the password `wrong` too. |
| A display whose Wi-Fi is fine and whose internet is not | Press `i` and wait for "not noticed yet" to go. The weather keeps its last forecast. |
| Music taking over, and giving the panel back | Press `m`, wait for the record, press `m` again. |
| A hot day | Press `t` once for the dimming, twice for a panel that is off, a third time to cool it. |
| An update that fails | Press `u` three times, with the dashboard's Settings open. |
| Christmas, a birthday, a midnight | Set "Pretended time" on the dashboard's Preview sheet. |
| A display behind a PIN | Set a PIN in the dashboard's Settings, then open the address on the phone. |

### Settings from a .env file

What a display has in its `device.env`, the mimic takes from a file called `.env` at the top of the repository, as
`make dev` does. Git ignores it.

```bash
cp .env.example .env
```

Fill in the lines to use, without quotes and without a `#` before them, and start the mimic again: the file is
read at start. Only the three `SPOTIFY_` keys matter here, for linking a real account in Settings instead of pretending
music with `m` ([Spotify](../../README.md#spotify)). The other keys of `device.env` belong to the panel, the
hotspot and the updater, which the mimic does not run.

### When something is wrong

| What happens | What to do |
| --- | --- |
| "The mimic needs a window of 108 columns by 36 rows" | Make the window larger, or its letters smaller. |
| Docker says the port is already allocated, or the name `celestial-melody-dev` is in use | `make dev` or another mimic is running. Stop that one first. |
| "the mimic is drawn in a terminal, and this is none" | It was started where there is no terminal, such as from a script. Run it in a terminal window. |
| The picture is blocks of the wrong colours | The terminal does not show 24-bit colour. Use another. |
| The mimic ends by itself | The app inside it stopped. Its last log lines and the reason are printed as it ends. |
| The phone gets no answer | See [Testing from a phone](#testing-from-a-phone). |
| The display should be as new again | Stop the mimic and delete `build/dev-data`. |

### Where its things are

Photos and settings are kept in `build/dev-data`, which `make dev` shares, so only one of the two runs at a time.
Delete the directory to start with a display that has never been used.

`cmd/mimic` only parses its flags; the drawing and the keys are in [`internal/mimic`](../../internal/mimic). It
reads everything from the app's own API: the frames from `/api/preview`, the state from `/api/status`, and the
switches from `/api/dev`.

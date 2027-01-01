# The dashboard

React and TypeScript, built by Vite into `internal/webui/dist` and served by the app. No router, state library,
UI kit or icon set: what is needed of those is here and small.

```bash
npm install
npm run mock     # a simulated display on http://localhost:5190
npm run dev      # the dashboard on http://localhost:5180, talking to it
```

| Command | What it does |
| --- | --- |
| `npm run build` | Checks the types and builds into `internal/webui/dist`, which the next build of the app embeds. |
| `npm test` | Runs the tests once. `npx vitest` keeps running them. |
| `npm run typecheck` | Checks the types of the dashboard and the mock. |

`PORT` moves either server and `API_URL` says which display the dashboard talks to:

```bash
PORT=5290 npm run mock
PORT=5280 API_URL=http://localhost:5290 npm run dev
API_URL=http://localhost:8080 npm run dev      # the real app, under `make dev`
```

## The simulated display

`mock/` answers every route of the API from memory. The address of the page picks what kind of display it is:
`http://localhost:5180/?scenario=locked#/`. `mock/scenarios.ts` lists them, and so does
<http://localhost:5190/mock>: `everything` (the default), `fresh`, `setup`, `locked` (the PIN is 1234),
`unreachable`, `slow`, `failing`, `empty`, `full`, `readonly`, `forgetful`, `offline`, `music`, `no-spotify`, `off`,
`hot`, `pattern`, `update`, `installing` and `update-failed`.

Each scenario is a display of its own that keeps what is changed on it. `curl -X POST localhost:5190/mock/reset`
starts them all again. For a request made by hand, add `?scenario=` to it.

"Pretended time" on the Preview sheet, under Settings, sets the display's clock: that is how to see Christmas Day, a
birthday, the countdown or a midnight on any day.

## Where things are

```
src/
  App.tsx, gate.ts   the gates: is the display there, is it set up, has this phone entered the PIN
  Shell.tsx          the app behind them: one page at a time above the dial, and the sheets over it
  gateActions.ts     what a page tells the gates (useGate)
  sheets.ts          finds a sheet by its name
  messages.ts        what is said above the dial for a moment, with its Undo
  api/               types, requests, useResource, useStatus, useSettings, useDisplayActions, picture addresses
  router/            #/photos/<album> and back, sheets, and the phone's history below them
  test/              what the tests need before they start
  theme/             the two palettes, sizes, icons, light and dark
  motion/            every duration and easing: the Fly-by, the Dial, the Tip, the Moon and the stars
  components/        what pages are made of
  display/           what several pages know of the display: names, times and sizes in words, what is showing,
                     what is wrong, how full the card is, and the live picture's frames
  pages/<name>/      one directory for each page, with the mock of its part of the API in mock.ts
mock/                the server, and the parts of it that belong to no page
```

## Writing a page

A page is the default export of `pages/<name>/index.tsx`. It is given `{ detail, mode, query }` (`PageProps`): the
rest of its address, so `#/photos/<album>/rearrange` is `detail` and `mode` "rearrange". A page keeps everything of
its own in its directory; what it needs from another page belongs in `components/` or `display/`.

### Its frame

The header, the dial, the page's width and the gutters are already round it. A page opens with one `Sentence`, the
only `h1`, that says what is going on. The words in it that can be changed are `Word`s and open a sheet:

```tsx
<Sentence lines={2} isLive>
  Showing the <Word action={() => openSheet("planets")}>planets</Word> until{" "}
  <Word action={() => openSheet("schedule")} stop=".">10:30 pm</Word>
</Sentence>
<RowGroup title="The display">
  <OpenRow name="Spotify" note="Linked" picture={<ThemedIcon name="spotify" size={54} />} action={…} />
</RowGroup>
```

When pages change, each element with `data-line` moves by itself. The components have it; give it to whatever else
stands on a line of its own, and not to something inside another line. A page that fills the screen without scrolling
is `height: var(--page-height)`.

### Sheets

A sheet does one job. It is the default export of `pages/<name>/sheets/<sheet>.tsx`, renders a `Sheet`, and is opened
from anywhere by the name of its file, which is therefore used once in the whole dashboard:

```tsx
openSheet("edit-album", { id });                   // from a sheet: one deeper, with "Back"

const EditAlbum = ({ details }: SheetProps) => <Sheet title="Edit album">…{details.id}…</Sheet>;
```

- What a sheet is about goes in `details`, as strings. They are kept in the phone's history: no secrets.
- Each open sheet is a step in that history, so the phone's Back closes it. Escape, the shade and a pull downwards
  do too. The focus goes in, stays in and comes back by itself.
- `exit="done"` for settings, which are saved as they are made; `exit="cancel"` for a form. After a form was sent
  call what `useLeaveSheet()` returns: it does nothing if the owner has closed the sheet meanwhile.
- `navigate(page, detail, mode)` closes every sheet. A sheet under another keeps its state; a closed one loses it.

### Which component

| For | Use |
| --- | --- |
| The way to a sheet, with what is set now | `OpenRow`, with a `RowSymbol` or a `ThemedIcon` as `picture` |
| On or off | `SwitchRow`; `Switch` alone, with `isTipping` for the display itself |
| One of a few | `SelectRow`; `SelectField` in a form |
| One of the panel's screens, forests or corner widgets | `PictureButton` |
| Any number of several | `StarButton` |
| The brightness | `MoonSlider`. It calls `setValue` when let go, so each call can be a save |
| Typing | `Field`: `text`, `digits`, `password`, `pin`, `search`, `time`, `date`, two in a `FieldPair`. Wrap them in a `form` |
| A date that is a setting | `DateField`, which keeps it when the box is left; `hasTime` for a time of day with it |
| A date in a form | `DateBox` |
| The one main thing to do | `PrimaryButton`; without an `action` it submits its form |
| Anything else to do | `TextButton`, `isDanger` for what takes something away. Several stand in `Actions` |
| Anything hard to take back | A sheet that is a `ConfirmSheet`. It shows the wait and the failure itself |
| A quieter line | `Note` |
| Why something was turned down | `Problem`, always rendered |
| Something slow | `ProgressBar`, with `done={null}` when nobody can say how far it is |
| What the panel shows now | `LivePicture`, which fills its place. Its `isOn` is `isDisplayOn(display, settings)` |
| A screen as lamps | `LedPicture` with `toScreenPicture(…)` |
| One of the owner's icons | `ThemedIcon` |

### Loading, empty, error

Read with `useResource` and show with `WhenLoaded`, which goes from placeholder to content or to the reason with
"Try again":

```tsx
const albums = useResource<Album[]>("/api/albums");

<WhenLoaded resource={albums} failure="Your albums couldn't be loaded." placeholder={<Placeholder kind="rows" count={3} />}>
  {(all) => …}
</WhenLoaded>
```

- On a sheet, and for a part of a page, add `isPart`: the page's sentence then stays what it is.
- The placeholder is the size of what is coming.
- An empty list is said by the page's sentence, with a `PrimaryButton` for what to do about it.
- Data stays on screen when a later refresh fails. Where its age matters, look at `resource.error` as well.
- The display being locked or out of reach is not the page's business: the gates cover the page, and it is still
  there with everything typed into it when the display is back.

### Changing something

- A setting: `const { data, change } = useSettings()`, then `change({ music: { takes_over: false } })`. It shows at once,
  goes back with a message if it is refused, and resolves to whether it was taken. In a form use `save`, which
  throws the refusal for a `Problem` beside it.
- What the display does at once: `showLayout`, `steerSlideshow`, `playPiece` and `stopPiece` of `useDisplayActions()`.
- Anything else: `send("PATCH", "/api/albums/…", { … })` from `api/client.ts`. It adds the header the display
  insists on. A `Blob` is sent as it is, with its own type.
- A failure is an `ApiError` whose `message` is a sentence to show: next to a form with `Problem`, for a control
  that changes in place with `notifyError(error)`. In a `catch`, `toApiError(error)` gives you one.
- A list that should change at once: `const undo = albums.change((all) => …)`, and `undo()` if it is refused.
  `setResource(path, data)` puts an answer where every page finds it.
- The header says "Saving…" for every `send` that takes longer than a moment. Pass `{ quiet: true }` when the control shows its own
  progress, `limitMs` for an upload, and `keepalive` for what has to arrive although the page is going away.
- `useStatus()` is the display's status, polled for everybody: never poll `/api/status` yourself. Call its
  `refresh()` after a change that alters what is showing.
- Success that can be seen needs no message. `notify("Summer deleted", undo)` is for when the thing is gone. There is
  one message at a time; with an Undo it waits behind a sheet, and it goes when another page of the dial is opened.

`useGate()` has what only some pages need: `session` (`dev`, `pin_set`, `version`), `checkSession()` after the PIN
was set or changed, `expectRestart()` before asking for something that restarts the display, and `deviceWasReset()`
after a reset was accepted. An update needs nothing: the gates see it in the status, explain the silence while the
display restarts, and load the page again when the version has changed.

### Look and motion

- Colours, sizes and durations are custom properties: `theme/palettes.css`, `theme/layout.css`,
  `motion/motion.css`. A page's CSS module names no colour, no duration and no easing of its own. `--link` is for
  links and marks.
- An animation that is worked out in code belongs in `motion/`, and asks `prefersReducedMotion()` before it starts.
- Everything works from 320 px to a laptop, in light and dark, by keyboard, and with a screen reader's names on
  controls. The security policy allows no inline scripts or styles; React's `style` is fine.

### Words

Plain and short, British spelling, "the display" for the device and "your phone" for the phone. Sentences end with a
full stop; titles, labels and buttons do not. A button is the verb of what it does, and while busy its "-ing" form
with "…". Times go through `formatTime`, sizes through `formatBytes`, counts through `formatCount`. The display's own
times are read with `readTime`, never through `Date`, which would turn them into the phone's zone.

### Its mock

`pages/<name>/mock.ts` exports its routes and its part of the simulated display (`createPhotos(scenario)` and so
on). Node runs these files as they are, so they import each other with the `.ts` ending, import types with
`import type`, and are never imported by the page itself.

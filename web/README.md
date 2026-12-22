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
`unreachable`, `slow`, `failing`, `empty`, `full`, `readonly`, `offline`, `music`, `no-spotify`, `off`, `hot`, `pattern`,
`update`, `installing` and `update-failed`.

Each scenario is a display of its own that keeps what is changed on it. `curl -X POST localhost:5190/mock/reset`
starts them all again. For a request made by hand, add `?scenario=` to it.

## Where things are

```
src/
  App.tsx, gate.ts   the gates: is the display there, is it set up, has this phone entered the PIN
  Shell.tsx          the app behind them: one page at a time above the tab bar
  gateActions.ts     what a page tells the gates (useGate)
  api/               types, requests, useResource, useStatus, useSettings
  router/            #/photos/<album> and back
  theme/             the two palettes, sizes, icons, light and dark
  motion/            every duration and easing, the page change and the entrance
  components/        what pages are made of
  display/           the display in words: layout names, times, sizes, what is showing and why, its details
  pages/<name>/      one directory for each page, with the mock of its part of the API in mock.ts
mock/                the server, and the parts of it that belong to no page
```

## Writing a page

A page is the default export of `pages/<name>/index.tsx`. It is given `{ detail, query }` (`PageProps`): the rest
of its address, so `#/settings/spotify?linked=1` is `detail` "spotify" and `query.get("linked")` "1". A page keeps
everything of its own in its directory; what it needs from another page belongs in `components/` or `display/`.

### Its frame

```tsx
<Page>                      {/* isWide for a grid of pictures */}
  <Heading title="Summer" blurb="14 photos" back={{ text: "Photos", href: toHref("photos") }} />
  <Group title="Slideshow" note="Said below the card.">
    <Row label="Music takes over"><Toggle … /></Row>
  </Group>
</Page>
```

One `Heading` a page: it is the only `h1`, and takes a `LandingIcon` as `icon` when it also has a way back. `Screen` (the header and tab bar) is already around it.

### Which component

| For | Use |
| --- | --- |
| A card of lines | `Group`, with only rows directly inside it: it draws the lines between them |
| A fact, a control on the right, or the way to another page | `Row` with `value`, children, or `href` |
| On or off | `Toggle` in a `Row`; give both the same label |
| One of two to four short names | `Segmented` |
| One of several that need explaining | `ChoiceList` (the layouts are `LAYOUT_OPTIONS` in `display/options.ts`) |
| A number | `Slider`. It calls `setValue` when let go, so each call can be a save |
| Typing | `Input`: `text`, `password`, `pin`, `search`, `time`, `date`. Wrap it in a `form` so that Enter works |
| The one main thing to do | `Button`. `tone="plain"` for others, `tone="danger"` only in a dialog |
| Something to do from a list of rows | `Action`, with `isDestructive` if it opens a question |
| Anything hard to take back | `ConfirmDialog`. It shows the wait and the failure itself |
| Any other sheet over the page | `Dialog`. It is open while it is rendered |
| Something the owner should know | `Notice`, at the top of the page |
| Something slow | `Progress`, with `done={null}` when nobody can say how far it is |
| One of the owner's icons | `LandingIcon` (125 px, top of a page) or `ThemedIcon`. There are no others: use words |

### Loading, empty, error

Read with `useResource` and show with `ResourceView`, which goes from skeleton to content or to the reason with
"Try again":

```tsx
const albums = useResource<Album[]>("/api/albums");

<ResourceView resource={albums} errorTitle="Couldn't load your albums" skeleton={<Group><Skeleton rows={3} /></Group>}>
  {(all) => (all.length === 0 ? <EmptyState title="No albums yet" text="Make one to add photos to." /> : …)}
</ResourceView>
```

- The skeleton is the size of what is coming: `rows`, or `shape="1 / 1"` for a picture.
- An empty list says what there is none of and what to do next, with a `Button` if this page can do it.
- Data stays on screen when a later refresh fails. Where its age matters, look at `resource.error` as well.
- The display being locked or out of reach is not the page's business: the gates cover the page, and it is still
  there with everything typed into it when the display is back.

### Changing something

- A setting: `const { data, change } = useSettings()`, then `change({ music: { takes_over: false } })`. It shows at once,
  goes back with a message if it is refused, and resolves to whether it was taken. In a dialog use `save`, which
  throws the refusal for the dialog to show: messages are behind it.
- Anything else: `send("PATCH", "/api/albums/…", { … })` from `api/client.ts`. It adds the header the display
  insists on. A `Blob` is sent as it is, with its own type.
- A failure is an `ApiError` whose `message` is a sentence to show: next to a form with `ErrorText`, for a control
  that changes in place with `notifyError(error)`. In a `catch`, `toApiError(error)` gives you one.
- A list that should change at once: `const undo = albums.change((all) => …)`, and `undo()` if it is refused.
  `setResource(path, data)` puts an answer where every page finds it.
- The header says "Saving…" and "Saved" for every `send`. Pass `{ quiet: true }` when the control shows its own
  progress, and `limitMs` for an upload.
- `useStatus()` is the display's status, polled for everybody: never poll `/api/status` yourself. Call its
  `refresh()` after a change that alters what is showing.
- Success that can be seen needs no message. `notify("Deleted Summer")` is for when the thing is gone.

`useGate()` has what only some pages need: `session` (`dev`, `pin_set`, `version`), `checkSession()` after the PIN
was set or changed, `expectRestart()` before asking for something that restarts the display, and `deviceWasReset()`
after a reset was accepted. An update needs nothing: the gates see it in the status, explain the silence while the
display restarts, and load the page again when the version has changed.

### Look and motion

- Colours, sizes and durations are custom properties: `theme/palettes.css`, `theme/layout.css`,
  `motion/motion.css`. A page's CSS module names no colour, no duration and no easing of its own. `--accent` is for
  links and marks; the palettes' `--primary` is too pale to read on white.
- No animation outside `motion/`: the owner chooses those, and they replace what is there.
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

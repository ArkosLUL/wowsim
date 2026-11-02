# uitest

Playwright regression tests for the sim UI. They run on the host: the repo's `node_modules` is installed
from Linux, so this directory has its own.

## Run

Needs Node, Chrome, and a sim server holding the build under test, usually the dev server
([dev-environment, Run](../../docs/guide/dev-environment.md#run)).

```sh
cd tools/uitest
npm install
UITEST_URL=http://localhost:3334 npx playwright test            # :3334 is the default
npx playwright test tests/results                               # one area
npx playwright show-trace test-results/<test>/trace.zip         # a failure's trace
```

- Start or refresh the dev server with `tools/acore/dock.sh dev-up`: it rebuilds, recreates the container
  and waits until it answers. A UI change and a Go change both need it.
- `UITEST_BROWSER=chromium` uses Playwright's pinned Chromium instead, after `npx playwright install chromium`.
- Each test gets a fresh browser context, so localStorage never leaks between tests.

## Layout

| Path | Holds |
|---|---|
| `tests/lib/page.ts` | `SPECS`, `openSim(page, spec)`, `openRaid`, `openSimTab(page, id)`, `watchForErrors(page)`, which skips requests the network dropped (`net::`) |
| `tests/lib/fixture.ts` | `loadFixture(name)`, `showFixture(page, fixture, { url, settings })`, `label(player)` |
| `tests/lib/acore.ts` | `stubServer(page, reply)`, a stubbed `/acoreRoster`, with `errorReply` and the server's error texts; `dropServerRoster(page)` aborts it |
| `tests/smoke.spec.ts` | every spec page, the raid page and the results page load without a console error; `watchForErrors` itself |
| `tests/<area>/` | one directory per area (`results`, `gear`, `raid`, `settings`, `rankings`, `caps`), its helpers beside the specs |
| `tests/caps/` | the Caps & Priority tab: `caps_tab` (caps), `caps_priority`, `caps_reforge` (also `suggestReforges` without a page, and the floor hint per role), `caps_live` and `roster_import` (the AzerothCore window's server fetch) and `server_reforge` (the tab's character picker and its tree labels, the healer rule in the picker and the window, send preview and Confirm, with `/acoreRoster` and `/acoreReforge` stubbed), which stub `stat_values.json`, `/statCaps` or `/statSlopesAsync` where a test needs fixed numbers |

## Fixtures

The results page takes its data from `postMessage`, so tests replay a recorded run instead of simulating
one. `showFixture` posts the settings first, as the sim page does: until then only the damage tab shows.
`loadFixture` derives each raider's label, raid slot, unit index and DPS from the run, so tests never
hard-code sim numbers.

| Fixture | Holds |
|---|---|
| `raid25.simrun.json.gz` | the 25-player P1 raid, 100 iterations, no log |
| `raid25-logged.simrun.json.gz` | the same raid over 15 s, 10 iterations, with the first iteration's log |
| `results-multitarget.simrun.json.gz` | 6 raiders in 2 parties and an empty slot, 3 targets (1 untanked), 20 s, 20 iterations, with the log |
| `results-single.simrun.json.gz` | one Marks hunter against one target, 20 s, 20 iterations, with the log |
| `results-prepull.simrun.json.gz` | raid25's Demo warlock alone, whose Shadow Bolt lands before the pull; 20 s, 5 iterations, with the log |

The `raid25` ones come from `sim/optimizer/raidctx/testdata/raid25.json` through `gen_fixture`, each `results-*`
one from the trimmed copy beside it, `<name>.request.json`:

```sh
tools/acore/dock.sh exec go run --tags=with_db ./tools/uitest/gen_fixture \
  -infile sim/optimizer/raidctx/testdata/raid25.json \
  -outfile tools/uitest/fixtures/raid25-logged.simrun.json.gz -iterations 10 -duration 15
```

Flags: `-iterations`, `-seed` (101), `-logs` (on), `-duration` (overrides the encounter's). A name ending in
`.gz` is written gzipped. Only a proto change calls for regenerating: the tests read their numbers from the
fixture, so sim changes don't break them.

## Gotchas

- The repo `tsconfig.json` excludes this directory: its Playwright types break `dock.sh tsc`.
- The healing tab has its own topline: scope a locator to `.damage-content` for the damage one.
- The Log tab builds its rows only while open, but then every one: opened on `raid25-logged` or a long real
  raid sim, each step slows to seconds as the trace snapshots the page, and a failure's trace can crash the
  worker. Use `results-multitarget` or a short fight.
- Icon dropdowns (buff categories, flasks) and APL submenus open on hover, and a click on the toggle closes
  them again. `DropdownPicker` buttons open on click.
- Wowhead's `tooltips.js` draws tooltips over the next click target: stub it (`stubWowheadTooltips` in
  `tests/settings/helpers.ts`).
- `fill()` of a ~100 KB import takes about 20 s; `setInputFiles` on `.importer-upload-input` is instant.
- `page.route` also catches the net worker's fetches: stubbing `**/optimizeGearAsync` or `**/asyncProgress`
  fails a batch job right after its request. To check a request without an optimizer run, decode the
  stubbed route's body with `OptimizeGearRequest.fromBinary` (`tests/raid/bis_batch.spec.ts`).
- `/acoreRoster` needs a live AzerothCore database, so stub it with a roster from
  `ui/raid/acore_harness/testdata` (`stubServer` in `tests/lib/acore.ts`); a dev server
  without `--acore*` flags then does. The page's AzerothCore importer fetches it on open, and that
  server's 503 fails `watchForErrors`: a test opening the importer or the Caps tab without a stub calls
  `dropServerRoster` (the tab reads the roster when it first opens). Match it with a regex that takes a
  query string: `**/acoreRoster` lets one slip past. The one test that asks the real route runs only with `UITEST_ACORE_LIVE=1`,
  against a server started with those flags; it only reads.
- A page tells a sim server from wasm by fetching `sim_worker.js` (`simServerAvailable`). To fake wasm,
  stub only requests whose `resourceType()` is `fetch`, or the worker itself won't load. That only hides the
  server buttons: the sims still go to the server. A `--wasm` dev server tests the wasm path.
- A spec page keeps its settings in localStorage under `__wotlk_<spec>__currentSettings__`, except
  enhancement's `__wotlk_enhacement_shaman` prefix (`storageKey` in `tests/settings/helpers.ts`).

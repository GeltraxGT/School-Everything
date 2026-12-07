# Screenshot pipeline

How screenshots are produced and verified in this sandbox. Every command
below ran here on 2026-12-07. Do not claim a screenshot you did not produce
with one of these two paths.

## What did not work

- `/opt/meta-chromium/chrome` (the live-browser payload, Chromium
  158.0.8127.123) refuses direct headless use. Bare invocation fails with
  `Hatch WebGL domain policy is required for browser startup`. Adding the
  policy flags (`--hatch-webgl-allowed-domains-file` with the file under
  `/var/lib/hatch-browser/rootfs-base/usr/share/hatch/chromium/` and its
  sha256) gets past that error, but `--screenshot` then exits 0 and writes
  no file. That binary is driven by the live browser service, not by
  `--screenshot`. Do not retry it.
- `npx playwright install` was not needed and not attempted; the browsers
  below were already cached.

## Web screenshots (Playwright-core + cached headless shell)

The working path is Playwright-core driving the cached Chromium headless
shell. The `playwright-core` package is reused from an existing checkout
in this workspace; no download was required.

```sh
# One-time check: the cached shell exists
ls ~/.cache/ms-playwright/chromium_headless_shell-1248/chrome-headless-shell-linux64/chrome-headless-shell

# From the direction folder, e.g. docs/ui-explorations/
node ../_shared/screenshot-web.cjs 01-institutional-swiss-grid/web/index.html \
  01-institutional-swiss-grid/screenshots
```

`_shared/screenshot-web.cjs` launches the headless shell, opens the HTML
over `file://`, and writes four PNGs into the direction's `screenshots/`:

| File | Size | Contents |
|---|---|---|
| `web-desktop-light.png` | 1440x900 | Viewport shot, light theme |
| `web-desktop-dark.png` | 1440x900 | Same viewport after clicking the dark-mode toggle |
| `web-desktop-full.png` | 1440x (full height) | Whole page, light theme, proves all screens render |
| `web-mobile-light.png` | 390x844 | Viewport shot, light theme, mobile layout |

Verify with `file screenshots/*.png` (dimensions) and by opening the PNGs:
the light desktop shot must show the masthead, the login form, and the
start of the admin overview; the dark shot must be dark; the mobile shot
must show the single-column layout.

If `playwright-core` cannot be resolved from the default path, set
`PLAYWRIGHT_CORE=/path/to/playwright-core` before running the script.
If the 1248 shell is gone after a VM replacement, check
`~/.cache/ms-playwright/` for the newest `chromium_headless_shell-*`
directory and update the path in the script.

## Flutter goldens

Goldens are produced by `flutter test` with `matchesGoldenFile`. The
golden test pumps each flow at phone size (390x844, 3.0 dpr).

```sh
cd Scratch-build/apps/ui-explorations
export PATH="$HOME/flutter-sdk/bin:$PATH"
flutter test --update-goldens   # regenerate after an intentional visual change
flutter test                    # must pass; goldens live in test/goldens/
```

Goldens are committed under `apps/ui-explorations/test/goldens/` and
copied into the direction's `screenshots/` as `flutter-<flow>.png` so a
reviewer sees web and mobile side by side.

Golden fonts: `flutter test` renders text with the Ahem block font unless
the app font is loaded explicitly. The exploration app bundles Roboto
(Apache 2.0, from the Flutter SDK cache, in `assets/fonts/` with its
license, declared in `pubspec.yaml` and set as the theme font family),
and `test/d01_golden_test.dart` loads it in `setUpAll` with a
`FontLoader` before pumping. Later direction tests must do the same in
their own golden test file. If goldens come back as solid blocks, the
`FontLoader` step is missing.

## Re-run checklist (end of every direction)

1. `node _shared/screenshot-web.cjs <dir>/web/index.html <dir>/screenshots`
2. `flutter test` in `apps/ui-explorations` (green, goldens committed)
3. `file <dir>/screenshots/*.png` and open at least the desktop-light and
   one Flutter golden to confirm they show the intended screens.

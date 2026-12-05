# Agent guidelines

Instructions for AI coding agents working in this repository.

## Tests

Do not add new tests. This applies to new `_test.go` files, new test functions
in existing files, and new test cases, fixtures or `testdata/`.

- The only test is `internal/server/markdown_test.go`. Keep it passing, and
  update its existing cases when you deliberately change the markdown output.
- Verify changes by building, running `make lint`, and trying the change in
  the running app (`go run ./cmd/serve`) instead of writing a test.
- Only add a test when the user explicitly asks for one in their request.

## README screenshot

`docs/images/journey.png` shows a journey through the app in three overlapping
iPhone screens.

### When to update it

Update it after a significant UI change to the event list, the event page, the
band page or anything they share: a new layout, theme, header or tab bar, or
elements added to or removed from those screens. Small fixes and changes to
other pages don't need a new image. If you can't capture it as part of the
change, tell the user it is out of date.

### How to make it

Always ask the user which event and which band from its line-up to show before
capturing, even when updating an existing image. Don't reuse the previous
choice or pick one yourself.

1. Use real data: the production instance for a deployed change, only reading
   from it. For an undeployed change, run the local server on a copy of a
   [production backup](docs/backup.md). Ask the user if you can't reach either.
2. Open the app in Safari on the iOS Simulator (iPhone 18 Pro, dark theme) and
   take three full-screen captures into a temporary directory with
   `xcrun simctl io <udid> screenshot <file>.png`:
   1. the event list, with the chosen event in view
   2. the chosen event, opened from the list
   3. the chosen band's page, opened from the line-up
3. Reload a page before capturing it if a card still shows a tap highlight.
4. Compose them, back to front:

   ```sh
   uv run docs/images/compose.py list.png event.png band.png
   ```

5. Look at the result. The status bar and Safari toolbar must be gone, with
   nothing of the app cut off, and the chosen event and band must stay
   recognizable on the two screens underneath. Adjust the constants in
   `compose.py` if the device or layout has changed.
6. Keep only `journey.png` in the repository, not the captures, and update its
   alt text in the README to name the chosen event and band.

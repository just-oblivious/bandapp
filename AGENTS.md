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

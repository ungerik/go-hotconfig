# Repository Guidelines

## Testing

This repository is a multi-module Go workspace (`go.work`) with tests in the root module (`unger.software/go-hotconfig`) and the `loadenv` submodule (`unger.software/go-hotconfig/loadenv`).

Run all tests across both modules:

```bash
go test ./... && (cd loadenv && go test ./...)
```

### Expectations

- Test observable behavior, invariants, and contracts — test count is not a goal.
- Keep fast unit tests for parsers, concurrency/locking, file-watching/reload behavior, and storage invariants.
- When fixing a bug, write a regression test that fails before the fix.
- When adding error handling or behavior branches, cover each user-visible outcome and failure mode.
- Never commit code that makes existing tests fail.

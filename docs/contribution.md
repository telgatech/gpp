# Contribution guidelines

Pull requests are welcome. For a larger feature, open a GitHub Discussion first so we can agree on the design before implementation.

## Keep each pull request focused

Submit one feature or fix per pull request. Keep unrelated changes in separate pull requests so each change can be reviewed and discussed on its own.

## Cover behavior with tests

Add tests for the full behavior introduced or changed by your contribution, including relevant edge cases and regressions. For compiler changes, cover the affected stages and user-visible behavior rather than only testing a helper in isolation.

Before submitting, run the test and example checks used by CI:

```sh
go test ./...
./scripts/smoke-examples.sh
```

If a change affects the documentation site, also build it:

```sh
npm run docs:build
```

## Update examples and documentation

Add or update runnable examples when a language feature or workflow changes. If a change affects GPP's user-facing surface—such as language syntax or semantics, CLI behavior, or a public package API—update the relevant guide and specification in the same pull request. Keep the examples and documentation consistent with the implemented behavior.

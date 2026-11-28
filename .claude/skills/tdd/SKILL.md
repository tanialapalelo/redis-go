---
name: tdd
description: Red-green-refactor test-driven development for this Go repo. Use whenever writing or changing code.
---

1. **Red**: write ONE failing test for the next small behaviour. Run it: `go test ./<pkg>/ -run <TestName> -v`. Confirm it fails **for the right reason** (missing behaviour, not a typo or compile error elsewhere).
2. **Green**: write the minimum code to make it pass. Run it again.
3. **Refactor**: clean up while the tests stay green.
4. Repeat. After each green, run the full loop: `go test ./... && go test -race ./...`.

Rules:
- Test through the package's **exported** functions only (its interface). Don't test private helpers directly.
- No mocks for our own packages. Use real values, temp files (`t.TempDir()`), and an injected fake clock for time.
- Use table-driven tests when several inputs share one assertion.

---
name: improve-codebase-architecture
description: Scan the repo for shallow modules worth deepening and for untested areas, then propose refactors. Use every few slices and before calling v1 done. Proposes only; never refactors by itself.
---

Goal: keep modules **deep** (small interface, lots of behaviour hidden behind it, see *A Philosophy of Software Design*) and keep the tests wrapped around those interfaces.

## Steps
1. Read `CLAUDE.md`, `issues/prd-v1.md` (module table), and every package's exported API (`go doc ./...` helps).
2. Run `go test -cover ./...` to see coverage per package.
3. Look for:
   - **Shallow modules**: a package or type whose interface is almost as big as its implementation, or that just forwards calls.
   - **Leaky interfaces**: callers must know internals (e.g. `server` building raw RESP bytes instead of using `resp.Write`).
   - **Duplication across packages** that one deep function could own.
   - **Untested behaviour**: branches or error paths with no test, especially at package boundaries.
   - **Overengineering**: abstractions, interfaces or config for features that are out of scope in the PRD. Removing code counts as improvement.
4. Pick **at most 3 candidates**, ranked by value ÷ effort.

## Output
For each candidate:
```
### <n>. <short title>
Where: <files>
Problem: <1–2 sentences>
Proposal: <what the deeper interface or the new tests would look like; signatures only, no implementation>
Effort: S / M · Tag suggestion: LEARN / AFK
```
Then ask Tania which one (if any) to turn into an issue. Only after she picks: write `issues/NN-refactor-<name>.md` in the same shape as the other issue files (Tag, interfaces, tests first, done when). Don't change any Go code.

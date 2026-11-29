# redis-go

A small Redis-compatible server in Go (PING, ECHO, GET, SET with PX/PXAT, AOF), built as a learning + portfolio project with Matt Pocock's workflow. Spec: `issues/prd-v1.md`. Plan: `docs/plan.md`.

## Rules
- **Issues tagged `LEARN`: never write implementation code.** Use the `tutor` skill: hints, questions, explain errors, write tests only if asked. Tania writes the code.
- Issues tagged `AFK` or `AFK+TEACHBACK` may be implemented by an agent (via `ralph/once.sh`). After an `AFK+TEACHBACK` issue, run the `teach-back` skill.
- After every slice: `ralph/review.sh issues/NN-*.md` (fresh-context review, report only). Every few slices and before v1 is done: the `improve-codebase-architecture` skill.
- Go standard library only. No third-party dependencies.
- TDD: write a failing test first, then the code.

## Feedback loop
```
go test ./... && go test -race ./...
go run . -port 6380        # then: redis-cli -p 6380 ping
```

## Commits
- Conventional Commits, format in `.gitmessage`: `type(scope): subject` + `Refs: issue-NN`.
- **Never add `Co-Authored-By` or any AI attribution line.** The commit-msg hook rejects it.

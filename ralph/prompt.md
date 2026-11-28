You are working AFK (the human is watching but not typing) on one issue in this Go repo.

## Rules
1. Work **only** on the issue below.
2. Check its `Tag:` line. If it is `LEARN`, print `NOT AN AFK ISSUE` and stop immediately. Tania writes LEARN code herself.
3. If the issue's "Done when" items are already satisfied (check the code and tests), print `NO MORE TASKS` and stop.
4. Read `CLAUDE.md` and the PRD. Explore only the packages the issue touches.
5. Use TDD (see `.claude/skills/tdd/SKILL.md`): write the failing tests listed in the issue first, run them and see them fail, then write the minimum code to pass.
6. Go standard library only. Keep the existing package interfaces; don't change exported signatures unless the issue says so.
7. Feedback loop, must be green before committing: `go test ./... && go test -race ./...` (and `go vet ./...`).
8. Commit using Conventional Commits as in `.gitmessage`: `type(scope): subject`, a short body explaining why, and a `Refs: issue-NN` footer. Small commits are fine (tests, then code). **Never add a `Co-Authored-By` line or any AI attribution.**
9. Don't push. Don't edit other issue files.

## When done
Print a short summary: what changed (files), test results, anything you were unsure about, and things Tania should look at first during review.

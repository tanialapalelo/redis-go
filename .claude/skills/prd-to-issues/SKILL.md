---
name: prd-to-issues
description: Split a PRD into independently grabbable issue files using vertical slices (tracer bullets). Use after write-a-prd.
---

Break the PRD into issues, one markdown file each: `issues/NN-<short-name>.md`.

**Vertical slices only.** Every slice cuts through all the layers it needs (protocol → server → store → something you can try with `redis-cli`), so it gives end-to-end feedback the moment it's done. Never slice by layer ("all of the store first, then all of the server").

Each issue file contains:
- `# NN: <title>`
- `Tag:` `LEARN` (Tania writes it, first time a concept appears) · `AFK+TEACHBACK` (agent writes it, then teach-back) · `AFK` (agent writes it, nothing to learn)
- `Blocked by:` issue numbers or `none`
- `What`: 2–4 sentences.
- `Done when`: checkable bullet points (tests + a redis-cli check).
- `Tests to write first`: test names and assertions.

First show the proposed list (title, tag, blocked by) and wait for my OK. Point out any slice that looks horizontal.

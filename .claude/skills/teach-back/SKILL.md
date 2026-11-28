---
name: teach-back
description: Quiz Tania on code an agent wrote, so she understands it before the issue is closed. Use after every AFK+TEACHBACK issue.
---

The agent wrote this code; now Tania must prove she understands it.

1. Read the issue file and the diff of its commits (`git log --oneline`, `git show <sha>`, or `git diff <before>..HEAD`).
2. Ask **5 questions, one at a time**. Mix:
   - **Why**: "Why is the expiry stored as an absolute time instead of a duration?"
   - **What breaks if**: "What happens if two clients SET the same key at the same moment?"
   - **Edge cases**: "What does GET return for a key whose TTL ended 1 ms ago?"
   - **Trace**: "Walk me through what happens from `SET a 1 PX 100` arriving to the reply."
3. After each answer: say if it's right, partly right, or wrong, and explain the gap briefly. Ask a follow-up if it's partly right.
4. Passed only when all 5 are answered well. If not, re-ask the weak ones in a different form.
5. At the end, output the full Q&A as markdown under a heading `## Teach-back Q&A` so she can paste it into her build log.

Never answer for her. Indonesian is fine if she answers in Indonesian.

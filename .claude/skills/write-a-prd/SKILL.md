---
name: write-a-prd
description: Turn a grilling session or feature idea into a PRD (the destination document) saved under issues/. Use after grill-me.
---

Write a Product Requirements Document from what we've agreed (usually the grill-me conversation above). If something important is still unclear, ask before writing.

Save it as `issues/prd-<feature>.md` with these sections:

1. **Problem**: what's wrong today, from the user's point of view.
2. **Solution**: one paragraph.
3. **User stories**: "As a <who>, I want <what>, so that <why>". Numbered.
4. **Implementation decisions**: what was decided and why.
5. **Modules**: packages created or changed. Mark the deep module(s) we'll test around, and give each module's interface in one line.
6. **Testing decisions**: what gets tested and at which boundary.
7. **Out of scope**: what we decided NOT to do (this is the definition of done).

Before writing, show me the proposed module list and wait for my OK.

---
name: plan
description: Turn a goal, a discussion or a spec into proposed cards on the nakaban board (backlog), each with a clear description and a checklist. Use when the user asks to plan work, break a task down, or "put it on the board".
argument-hint: "[what to plan]"
---

# Plan work on the nakaban board

The board's MCP tools come from the `nakaban` server configured for this repository. If they
are missing, tell the user to connect the board (Board settings → Connect an agent) and stop.

1. Call `board_overview` to see the active sprint, its goal and what is already on the board.
   Do not propose a card that duplicates an existing one; mention the existing card instead.
2. Read enough of the repository to plan concretely: real file names, real commands.
3. Split the goal into cards that each deliver one reviewable result in roughly half a day of
   work or less. Prefer vertical slices over layers ("login form posts to the API" rather than
   "all the frontend").
4. For each card call `create_card` with:
   - a short imperative title ("Add nightly backup timer");
   - a description that says what is done when the card is done and how the user can check it;
   - a `checklist` of 2–7 concrete steps.
   Cards always land in the backlog; you cannot move them further.
5. When a card depends on a decision you cannot make (scope, a trade-off, credentials), call
   `ask_question` on that card instead of guessing. The user answers on the board.
6. Finish with a short list of the cards you proposed (ids and titles) and the open questions.
   Remind the user that moving a card to **todo** is how they approve it.

Never start working on the cards you just proposed: they are not approved yet.

Arguments: $ARGUMENTS

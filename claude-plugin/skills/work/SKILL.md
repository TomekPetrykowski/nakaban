---
name: work
description: Work through approved cards on the nakaban board — take the next card from todo, keep its checklist current, and submit it for review with a summary. Use when the user says to start working, "take the next card", or names a card to do.
argument-hint: "[card id, e.g. HL-12]"
---

# Work on approved cards

The board's MCP tools come from the `nakaban` server configured for this repository.

1. Pick the card:
   - if the user named one ($ARGUMENTS), call `get_card` on it;
   - otherwise call `next_card`. If nothing is in todo, say so and stop: only the user approves
     work by moving cards from the backlog to todo.
2. Read the whole card with `get_card`: description, checklist, images, and **open questions**.
   If a question you asked earlier has an answer, use it. If the user asked you something there,
   answer with `reply_to_thread` before you start.
3. Call `start_card` (todo → in-progress).
4. Do the work. After each finished checklist step, tick it with `checklist_update`; add steps
   you discover with `checklist_add`. The user watches this progress live.
5. If you hit a decision only the user can make:
   - it can wait → `ask_question` on the card and continue with something else, or
   - you must stop and ask in the terminal → call `request_attention` first, then ask.
6. When the card is done, verify it (tests, build, a manual check), then call
   `submit_for_review` with a summary: what changed, where, and how the user can check it.
   Attach screenshots with `attach_image` when the change is visible.
7. If you cannot finish, `release_card` puts it back in todo; say why in a question on the card.

Do one card at a time. Never move a card to finished: only the user accepts work.

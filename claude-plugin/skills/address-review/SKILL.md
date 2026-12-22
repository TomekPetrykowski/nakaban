---
name: address-review
description: Address the user's review on a nakaban card — take it back from accepting, fix every open comment, reply in each thread and submit again. Use when the user says to fix review comments, "address the review" or "the card has comments".
argument-hint: "[card id, e.g. HL-12]"
---

# Address review comments

The board's MCP tools come from the `nakaban` server configured for this repository.

1. Find the card: the one the user named ($ARGUMENTS), or call `list_cards` and look for cards
   with open review comments.
2. If the card is in **accepting**, call `take_back_for_changes`; it moves the card to
   in-progress and returns the open threads. If the user already used "Request changes", the
   card is in progress already: read the threads with `get_card`.
3. For each open thread, in order:
   - make the change it asks for (or decide, with a reason, that it should not be made);
   - reply with `reply_to_thread`: what you changed and where, or why you did not.
     Do not resolve threads: only the user resolves them.
4. Address open comments on the card the same way.
5. Verify the whole card again (tests, build), then `submit_for_review` with a summary of this
   round's changes.

If a comment is unclear, reply in its thread with your question instead of guessing.

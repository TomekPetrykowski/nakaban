---
name: export
description: Save a snapshot of the nabakan board into the repository as markdown under .nabakan/. Use when the user asks to export, snapshot or save the board in the repo.
---

# Export the board into the repository

1. Call `export_board` (finished cards are included unless the user says otherwise; pass
   `include_finished: false` to leave them out).
2. Delete the board's folder under `.nabakan/` first, so cards that were removed or moved do
   not linger, then write every returned file at the path it names, relative to the repository
   root. Write the contents exactly as returned.
3. Show the user `git status --short .nabakan/` and offer to commit. Do not commit unless asked.

Images stay on the nabakan server and are linked by URL.

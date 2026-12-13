# Account deletion

Any user can permanently delete their own account from the app. Deletion is a hard delete: no soft-delete flag, tombstone or audit row is kept, and the user's allow-list entry goes with it.

## Changes to earlier plans

- [onboarding.md](onboarding.md): removing a user from `/admin` now also removes their banks at Plaid and clears the same leftovers as self-deletion.
- [init.md](init.md) §0 (Decisions): users can delete themselves; an admin who is the only admin cannot.
- [terms.md](terms.md): `DELETE /api/me` sits beside the terms endpoints in the session-only group, so a user who has not accepted the terms can still delete their account, and the terms screen offers it under **I agree**.

## API

- `DELETE /api/me` with `{"confirmation": "I want to delete my account"}` (surrounding whitespace ignored, case sensitive). Any other phrase is a 422 and nothing changes.
- The only admin gets a 409 and must make someone else an admin first.
- Before touching the database, every connection's Plaid item is removed with `/item/remove`. A bank Plaid refuses, or every bank when the user has no Plaid keys, is still deleted locally and listed in `unrevokedInstitutions` so the user can remove it from their Plaid dashboard. A failure to list connections or read credentials aborts the deletion.
- One SQL statement deletes the `users` row, which cascades to sessions, provider credentials, connections, accounts, transactions, investment holdings and transactions, budgets and alerts, push subscriptions, and OAuth grants, tokens and authorizations. The same statement deletes the user's rate-limit rows (keyed by user or connection ID), investment securities only this user referenced, and OAuth clients only this user granted.
- The response clears the session cookie. Scheduled sync lists connections each run, so it stops with no extra work.
- Alpaca keys are only stored; Alpaca has no API to revoke them, so deleting the row is all fin can do.
- Any new per-user table must reference `users (id) ON DELETE CASCADE`.

## Frontend

- `/settings` ends with a **Delete account** card, and the terms screen has a quieter **Delete account** button under **I agree**. Its button opens a dialog listing what is erased, with a text field that must read exactly "I want to delete my account" before **Delete my account forever** enables.
- On success the browser's push subscription is dropped, the query cache cleared and the app returns to `/login` with a toast; banks Plaid did not confirm are named in a persistent warning toast.

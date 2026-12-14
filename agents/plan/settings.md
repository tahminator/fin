# Settings page

The toolbar holds **Refresh all connections**, a divider and a cog that opens `/settings`. The theme toggle, the connected-apps button and sign out move from the toolbar onto the Settings page.

## Changes to earlier plans

- [onboarding.md](onboarding.md): the provider key forms move from `/settings` to `/settings/keys`. `/keys` redirects there.
- [mcp.md](mcp.md) §11: connected apps move from `/apps` to `/settings/apps`, titled **MCP**. `/apps` redirects there.
- [onboarding.md](onboarding.md): the admin page moves from `/admin`, linked from the bottom of Home, to an **Admin** row on Settings at `/settings/admin`.
- [account-deletion.md](account-deletion.md) and [terms.md](terms.md): the **Delete account** card and the **Terms you accepted** link stay at the bottom of `/settings`.

## Page

`/settings` is a lazy route under the authenticated shell. Top to bottom:

1. **Appearance**: a Light / Dark / System picker that writes the same `fin-theme` preference as the old toggle.
2. **Integrations**: two rows with a title and no subtitle. **Provider keys** pushes `/settings/keys` (the Plaid and Alpaca forms) and **MCP** pushes `/settings/apps` (the MCP endpoint and connected apps). Both open as detail panels over Settings with a **Settings** back button and swipe-back.
3. **Admin**, for admins only: pushes `/settings/admin`, the allowed-user list from [onboarding.md](onboarding.md), with a **Settings** back button. `/admin` redirects there.
4. **Sign out**.
5. The **Delete account** card, then the **Terms you accepted** link with the app version under it. The version no longer sits at the bottom of Connections.

Onboarding and the terms screen keep their own theme and sign-out buttons, because Settings is unreachable until those gates pass.

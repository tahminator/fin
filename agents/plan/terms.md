# fin — Operator terms plan

Every user must accept a short terms page before using fin, because the operator runs fin with each user's own Plaid keys. The base application is planned in [init.md](init.md) and onboarding in [onboarding.md](onboarding.md). Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

This plan changes these sections of earlier plans:

- init.md §4 (Database): migration `000022_add_users_terms_accepted_at` adds `users.terms_accepted_at`.
- init.md §5.3 (Repository interfaces): `UserRepository` gains `AcceptTerms`; `ConnectionRepository.ListByStatus` becomes `ListByStatusWithAcceptedTerms`.
- init.md §5.6 (HTTP surface): `PUT /api/me/terms`; `/api/me` returns `termsAccepted`; every other `/api` route answers 403 until the terms are accepted.
- mcp.md: `/mcp` answers 403 for users who have not accepted the terms.
- onboarding.md §4: the terms screen comes before the provider keys onboarding; the admin list shows who accepted.

## 1. Decisions

| Topic       | Decision                                                                                                                                                         | Why                                                                                    |
| ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Terms       | The operator uses the user's Plaid keys and data only to run fin for them, never for anything else; rotating the Plaid secret cuts fin off at any time           | A written agreement between the operator and each user who brings their own keys        |
| Who accepts | Every user, new or existing, before anything else in the app                                                                                                     | Existing users have the same arrangement as new ones                                   |
| Storage     | `users.terms_accepted_at timestamptz`, null until accepted                                                                                                       | One column; the time is the record of acceptance                                       |
| Versioning  | `domain.TermsUpdatedAt`; an acceptance older than it no longer counts. Bump it when the terms change materially and everyone accepts again                       | No version table for a handful of users                                                |
| Enforcement | Backend: `RequireTerms` after `RequireSession` on every `/api` route except `GET /api/me`, `POST /api/auth/logout` and `PUT /api/me/terms`; `/mcp` checks the token's user; scheduled sync skips users who have not accepted | The UI gate alone would leave the API, MCP and background sync using keys without consent |

## 2. Frontend

`AuthenticatedLayout` and the consent page render the terms screen with **I agree** and sign out until `termsAccepted` is true. `/terms` shows the accepted terms and is linked from `/settings`.

## 3. Operations

- Run the migration before rolling out. Until each user accepts, their scheduled syncs pause and the app and MCP server refuse them.

## 4. Verification

- Unit tests: `/api` routes answer 403 before acceptance and for an outdated acceptance, `/api/me` and accepting still work, MCP refuses users without a current acceptance, and the scheduler asks for connections with accepted terms.
- Manual: sign in as a user who has not accepted, see the terms first, accept, then continue to onboarding or Home.

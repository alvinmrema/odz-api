# ODZ API Project Handoff

Last updated: 2026-04-27

This file captures the product decisions, architecture direction, and current build state from the working sessions. It is intended to make it easy to continue the project after cloning it on another computer.

## Product Understanding

ODZ is a betting marketplace focused on Tanzania. The product has two main public actors:

- Users: register, verify account details, browse tipsters and betslips, purchase active betslips, follow tipsters, comment, like, and interact socially.
- Tipsters: are created/issued by an admin, must have verified email, can create betslips, publish them, maintain their tipster profile, post social updates, and earn money when users purchase their betslips.

Bookmakers are not users of the platform. They are reference data used on betslips so a tipster can show where users can find odds, for example SportyBet, Betway, or Betika.

Admins are separate from users and tipsters. Admins use the same backend infrastructure through `/admin/v1`, but they are stored in separate admin tables and authenticate separately.

## Important Product Decisions

- Tipster accounts are not self-created by users. Admin creates/issues tipster profiles.
- Users and admins are fully separate identities.
- Admins use email + password + email OTP MFA.
- First admin can be seeded manually in the database for now.
- Admin sessions should be shorter than user sessions.
- Admin actions should be recorded from the start through audit logs.
- Public product APIs live under `/api/v1`.
- Internal/admin APIs live under `/admin/v1`.
- Public Swagger docs are available at `/swagger/*`.
- Admin Swagger docs are intended for development/testing only and are available at `/admin/swagger/*` in development.
- Betslips are purchased only before expiry.
- Expired betslips can be visible because they no longer carry forward purchase value.
- Purchases table should represent successful completed purchases only.
- Payment attempts/requests are tracked separately in `purchase_requests`.
- Payment processing currently uses an internal DB-backed flow and can later move to a message queue.
- Temboplus is the intended mobile money provider for Tanzania MNOs.
- Payment callbacks should not block the main user flow.
- Tipster earnings are calculated from successful purchases with a platform commission.
- Tipster payout operations are handled/administered separately from earnings.
- Social features are important for launch, but moderation/admin safety can come after the core product loop is useful.

## Architecture Direction

The current codebase uses feature-based organization:

- `internal/features/auth`
- `internal/features/users`
- `internal/features/tipsters`
- `internal/features/betslips`
- `internal/features/bookmakers`
- `internal/features/purchases`
- `internal/features/social`
- `internal/features/admin/...`

Each feature generally follows:

- `types.go`: domain/internal types
- `requests.go`: HTTP request DTOs
- `responses.go`: HTTP response DTOs
- `ports.go`: service/store interfaces
- `service.go`: business logic
- `store_postgres.go`: PostgreSQL persistence
- `handler.go`: HTTP handlers and Swagger annotations
- `routes.go`: route registration
- `errors.go`: feature errors

The project is still a modular monolith. That is a good fit for now. Payment provider processing can later be split into a worker or separate service if traffic demands it.

## Implemented Feature Areas

### Identity and Auth

- OTP request/verification flow.
- Explicit registration journey.
- Access token + refresh token hybrid session model.
- Refresh token backed by stored sessions.
- User middleware for authenticated routes.
- Email verification by code.
- `/auth/me` and `/users/me` are kept purposeful rather than duplicated blindly.

### Admin Auth

- Separate admin table and admin login challenges.
- Email + password + email OTP MFA.
- Admin sessions and shorter session concept.
- Admin routes under `/admin/v1`.
- Admin Swagger docs for development.

### Users

- User profile retrieval and update.
- Admin user create/list/get/update/delete.
- User search/filtering support on admin side.

### Tipsters

- Public tipster discovery.
- Admin tipster creation and management.
- Tipster profile update by tipster for scalable self-maintenance.
- Tipster step-down/deactivation path.
- Tipster performance metrics from settled betslips and legs.
- Tipster earnings summary, earnings entries, payouts, and payout cancellation paths.

### Bookmakers

- Public bookmaker listing/search.
- Admin bookmaker creation/update/delete/listing.
- Bookmakers are reference data only, not interacting platform users.

### Betslips

- Tipsters create draft betslips.
- Draft betslips can be edited/deleted.
- Betslips can be published when valid.
- Published betslips can be discovered.
- Users only see full active betslip details if purchased.
- Expired published betslips can be visible.
- Admin can settle betslip legs.
- Betslip and leg settlement feeds tipster performance.

### Payments and Purchases

- Purchase request flow for mobile money collection.
- Purchase request triggers provider collection flow.
- Temboplus provider abstraction exists.
- Payment webhook handling exists.
- Webhook events are recorded.
- Reconciliation/polling fields exist.
- Background reconciler exists.
- Successful purchase creates purchase record.
- Purchases unlock betslip access.
- Admin payment visibility and reconciliation endpoints exist.
- Tipster earnings are generated from successful purchases.
- Platform commission is configurable by basis points.

### Admin Finance

- Admin finance summary endpoint.
- Top earning tipsters report.
- Reports are computed from earnings, payouts, betslips, users, and tipster profiles.

### Social

The first launch-ready social slice is implemented:

- Feed: `GET /api/v1/social/feed`
- Tipster posts: `GET /api/v1/social/tipsters/{tipsterUserID}/posts`
- Create tipster post: `POST /api/v1/social/posts`
- Post detail: `GET /api/v1/social/posts/{postID}`
- Comments: `GET/POST /api/v1/social/posts/{postID}/comments`
- Comment replies via `parent_id`
- Follow/unfollow tipsters
- List my followed tipsters
- Like/unlike posts
- Like/unlike comments

Replies are currently returned as a flat list with `parent_id`; nested/threaded response formatting can come later.

## Database/Migration Notes

Migrations currently include:

- Users, OTP challenges, email verifications, sessions.
- Tipster profiles.
- Bookmakers.
- Betslips and betslip legs.
- Purchases.
- Posts, comments, follows, post likes, comment likes.
- Admins, admin login challenges, admin sessions, admin audit logs.
- Betslip settlement fields.
- Purchase requests, webhook events, reconciliation fields.
- Tipster earnings and payouts.

Use Goose via Makefile. The Makefile includes migration helpers, including targeted up/down migration support.

## Environment Variables

Do not commit real secrets. `.env` exists locally and should remain private.

Important configuration groups include:

- Database: `DATABASE_URL`
- Server: `PORT`, environment setting
- User auth secrets and TTLs
- Admin auth secrets and TTLs
- Payment provider settings for Temboplus
- Payment callback/webhook verification config
- Payment reconciliation config
- Platform commission basis points

When setting up on a fresh machine, create a local `.env` with the same variable names but machine-specific values.

## Swagger Docs

Swagger docs are generated into:

- Product docs: `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`
- Admin docs: `docs/admin/admin_docs.go`, `docs/admin/admin_swagger.json`, `docs/admin/admin_swagger.yaml`

After adding or changing handlers/Swagger annotations, run:

```bash
make gen-docs
```

## Verification Commands

The Go build cache can be sandbox-restricted in some environments, so tests were run with:

```bash
GOCACHE=/tmp/odz-go-build-cache go test ./...
```

Common workflow:

```bash
gofmt -w <changed-go-files>
GOCACHE=/tmp/odz-go-build-cache go test ./...
make gen-docs
GOCACHE=/tmp/odz-go-build-cache go test ./...
```

## Suggested Next Product Work

The core next product-side improvements are:

1. Tipster profile social stats: follower count, post count, recent posts, and whether the viewer follows the tipster.
2. Betslip-to-social bridge: optionally create a social post when a tipster publishes a betslip.
3. Personalized feed polish: authenticated users can default to followed tipsters with discovery fallback.
4. Notifications foundation: new post from followed tipster, comment reply, purchase success, payment failure, payout status.
5. Better nested comment responses if the frontend needs thread rendering.

## Suggested Next Admin/Operations Work

These are important but less product-facing:

1. Admin audit log viewing and filtering.
2. Report content: users report posts/comments/tipsters.
3. Admin moderation queue.
4. Hide/soft-delete posts and comments while retaining audit history.
5. Operational settings for commission, supported MNOs, payout thresholds, and platform switches.

## Notes for Future Continuation

- Keep product and admin APIs separate in routes and docs.
- Keep admin identity separate from user identity.
- Avoid letting tipsters settle their own betslip results; admin settlement is preferred for trust.
- Purchases should only be recorded after successful payment confirmation.
- Payment request state belongs in `purchase_requests`, not `purchases`.
- Social features are good enough for launch with the current feed/follow/comment/like slice.
- Moderation is important, but it is mostly trust/admin infrastructure and can follow core product polish.

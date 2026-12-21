# Reverta MVP: development plan

Source material: `docs/Reverta Brand, PRD & PDD.pdf` (PRD/PDD, 12 Dec 2026) and `design specs/` (tokens, fonts, logos, `rv-` component CSS).
Stack: **Laravel for Go** (`go.laravel.com`, v0.3.0, beta) backend and **React 19 + TypeScript + Vite + Tailwind v4** frontends, on PostgreSQL. The PDD's Next.js recommendation is dropped.

## Product decisions that override the PRD (14 Dec 2026)

1. **The developer funds construction with their own money.** They recover it, plus profit, from rent over the lease term, then hand the building back. No money is released to the developer per milestone.
2. **Milestones track progress only (DL-2 to DL-4).** The developer submits each stage with a note and evidence; the landowner approves it or returns it. Milestones carry no amounts. Approving the first one moves the deal to `construction`; approving the final milestone moves it to `leasing`.
3. **Escrow holds payments until both parties agree to release them (replaces ES-1 to ES-3):**
   - MVP: the developer's **upfront payment to the landowner**. The developer pays it through a normal checkout (decision 9); it's released to the landowner once both sides have confirmed the signing.
   - Later: **rent**, in particular a tenant's first payment, held until landlord and tenant both confirm.
   - The proposal no longer has an `escrow_commitment`.
4. **Rental listings come later:** developers and other property owners will be able to list apartments for rent. This isn't in the MVP, but escrow is designed so a hold can belong to a deal now and a tenancy later.
5. **A listing is a property, not only land.** It can be bare land or a site with an existing building. The owner chooses what they want done: a new build on bare land; on an existing building, either a renovation (refurbish or extend) or a rebuild (demolish and build new). The owner describes the existing structure, and developers propose against the owner's choice.
6. **The lease includes construction (16 Dec 2026).** A 25-year lease with 18 months of building leaves 23.5 years of rent. The start date isn't the day a proposal is accepted or the day the building is finished: both parties agree it in the agreement, and the lease ends `lease_years` after it. This overrides `ApproveMilestone` setting the lease dates below.
7. **A deal is binding only once both sides have signed an agreement (16 Dec 2026).** The flow:
   1. The owner accepts. The proposal's terms are locked, the listing is hidden from new developers, and other open proposals stay open.
   2. Reverta provides one neutral agreement filled in from the deal. The two sides settle only the commencement date, the milestones and who is responsible for what. Either side can edit, reword, add or remove the default milestones.
   3. The developer pays the upfront amount into escrow (skipped if it is zero).
   4. Everyone signs the printed document with witnesses. The owner uploads it and confirms the signature first, then the developer.
   5. The developer's confirmation releases the money, turns down the other proposals, creates the milestones and makes the deal binding. Signing grants the handover, which takes effect on the commencement date.
   6. Either side can end talks before both have confirmed, and the listing reopens. Once the developer has paid, they can't end talks alone; if the owner does, the money goes to the developer's wallet.

   **The document (17 Dec 2026).** `documents.Agreement` writes it out from the deal, adapted from a lawyer's agreement for a real one-off deal. By default the developer carries every cost and task: the development, approvals, construction, defects, taxes and maintenance. The owner's only default duty is the one on tenancies. Where the two sides give a responsibility to the owner in Schedule 3, the schedule prevails over the clauses. Everything the platform holds is filled in: names, street address, plot, title documents, commencement, completion and expiry dates, money, units, milestones. The lease ends the day before its anniversary. Lawyers will replace this wording later.

   There are no checks to confirm on the platform before signing (17 Dec 2026): signing shows that both sides have done their due diligence, such as the inspection. The owner's duty is that no tenancy, with the notice period the law requires, runs past the commencement date. The owner doesn't have to enforce an eviction. What the agreement says about anyone still in the building after that date needs a lawyer's wording.

   This replaces the separate release confirmations for the upfront payment in decision 3. The fixed wording (default, force majeure, disputes, reversion) is a placeholder until a lawyer approves it.
8. **The owner can be paid upfront, in units, by a share of the rent, or any mix (16 Dec 2026).** A proposal's `owner_units` lists which of the building's `units` go to the owner, who keeps all the rent from them. It may be empty, and can't hold more of a kind than the building has. The rent share applies to the units the developer lets. A deal with neither usually means a larger upfront payment and a shorter lease. A proposal may even offer none of the three, only the building when a short lease ends: the form advises the developer that this rarely gets attention, but lets it through.
9. **Payments go through a provider that can be swapped (17 Dec 2026).** Paystack first. The `payments` package holds one small `Gateway` interface (open a checkout, check a payment, read a webhook); `PAYMENT_GATEWAY` picks the provider, and a sandbox stands in on a developer's machine.
   - The developer pays the exact upfront amount like any online order. There are no virtual accounts.
   - A signed webhook tells us a payment arrived. We always confirm it with the provider before recording it.
   - The owner then sees that Reverta holds the money. The developer's signing confirmation releases it to the owner's wallet.
   - Held money has a time limit, `ESCROW_DAYS` (14 by default), fixed for each payment when it arrives. If the owner hasn't signed by then, the developer can end the talks alone and gets the money back.
   - Money lives in wallets: one per user, and Reverta's own `escrow` wallet, whose balance is everything held for all deals. Each movement is an append-only entry, and all balances together always equal the payments received.
   - A payment its deal no longer needs (paid twice, or after the talks ended) goes to the payer's wallet.
   - A payment disputed with the payer's bank freezes the escrow until an admin closes the dispute at `/admin/escrow`. If Reverta kept the money, it unfreezes and the owner gets the frozen days back. If the bank took it, the money comes off the books and the developer has to pay again. If the money had already been released, the owner keeps it and the developer's wallet goes below zero.
   - Refunds go to the developer's wallet by default. Refunding to the original payment method through the provider's API can be added later.
10. **Confirming a signature must be hard to do by mistake.** The developer's confirmation moves money, so it needs the owner's signed copy on file, a clear statement of the amount being released, and a deliberate confirmation. Later, witnesses join on the platform and attest to what they saw, so each side can trust the other's signatures.
11. **Letting stays flexible (18 Dec 2026).** A strict process would lose customers.
    - When the last milestone is approved, the platform creates every unit of the agreed building, with placeholder names like "Mini-flat 1" that can be changed later.
    - The developer then sets each unit up for rent: name, photos, videos, price, description and facilities. Facilities are typed once for the building and every unit has them. A unit can be given its own list, which then stops following the building's.
    - At this stage the developer also chooses the owner's units, as many of each kind as agreed. The owner approves the choice or asks for others with a note. Until then the developer manages every unit. If the owner gets no units, there is nothing to choose. An owner who stays silent is reminded, and after `MILESTONE_DAYS` (7) the choice counts as approved.
    - Every unit is listed for rent as soon as the owner's units are settled.
    - Each unit has a manager, who sets it up, lets it and collects its rent: the developer, or the owner for their own units once approved. Both sides see everything about every unit, including prices and tenants.
    - Rent can be paid two ways. The manager fills in the tenant's details, collects the rent by hand and records it, or shares a payment link with the tenant. Both will also work for units outside a deal.
    - Rent is yearly (the default), monthly or daily. Rent falls due on each anniversary of the start date and is overdue after `RENT_GRACE_DAYS` (5). A period shows 30 days before it falls due, and the first one at once, so rent paid ahead can be recorded. A daily let is one period for the whole stay. A tenant who leaves partway through a period pays their share of it. A unit has one tenant at a time.
    - The owner's share is worked out on all the rent actually collected, with no costs taken off. The developer sends it by hand, from their wallet on the platform or outside it with evidence attached, and the owner confirms they got it. Nothing is split automatically.
    - Later: a tenant platform where vetted tenants apply, pay directly and report maintenance. Who pays for repairs to the owner's units during the lease is left open for now.

---

## 1. Architecture

There are three audiences and two frontends. One Go backend serves both.

| Surface | Users | Tech | Served from | Auth |
| --- | --- | --- | --- | --- |
| **Landing** | public | Inertia + React (inside the Go app) | `reverta.ng/` | none |
| **Admin** | Reverta ops | Inertia + React (inside the Go app) | `reverta.ng/admin` | session cookie (framework `web` group, CSRF) |
| **Portal** | landowners, developers | standalone Vite SPA (React Router + TanStack Query) | `app.reverta.ng` (static hosting) | bearer token against the JSON API |
| **API** | the portal (later: mobile) | Go handlers in `routes/api.go` | `reverta.ng/api/v1` | `auth.Via(tokens.User)` request guard |

Why it's split this way:
- **Landowners and developers share one SPA.** The deal room (overview, milestones, escrow, documents, lease) is the same screen for both, with role-gated actions. Two separate apps would duplicate the most polished screens of the demo. Each role gets its own navigation and home (`/owner`, `/dev`) inside the same build.
- **Admin stays in Inertia.** Admin screens are internal, form-heavy and low-traffic, so session auth, server-side validation and no API work make them the cheapest to build.
- **Bearer tokens for the portal.** `routes/api.go` is the framework's stateless group: JSON errors, CORS enabled for `/api` by default, and a documented request-guard pattern. It also covers a future mobile app.
  - Mitigations: opaque random tokens stored as SHA-256 hashes, an expiry (30 days, sliding), revocation on logout, and a strict CSP on the SPA.
  - *Alternative:* HttpOnly session cookies, with the SPA and API on the same site and `AllowSameSite` CSRF. This is safer against XSS, but the JSON-on-`web`-group behaviour isn't documented as clearly. We can revisit it before a real pilot.
- **One account has one role** (PRD). The portal refuses admin logins, and the admin area refuses landowners and developers.
- **Business rules live once, in Go `actions/`.** Both the API handlers and the admin Inertia handlers call the same actions, so the two backends can't drift.

## 2. Repo layout (monorepo)

```
reverta-backend/          Go app (Laravel for Go), created with `laravel new`; its own package.json for the Inertia build
  AGENTS.md, .agents/     framework conventions and skills, shipped by the installer
  bootstrap/app.go        routes, middleware (CORS origins, CSRF), migrations, seeders, schedule
  routes/web.go           landing + /admin Inertia routes
  routes/api.go           /api/v1 JSON routes for the portal
  handlers/               flat packages; API ones prefixed by resource, admin ones prefixed "admin"
  actions/                domain operations in transactions: proposals.go, milestones.go,
                          escrow.go, leasing.go, activity.go, notify.go
  models/                 one file per model, with enums and policy abilities
  resources/              JSON shapes per model (what the API returns), see §5
  database/{migrations,factories,seeders}/
  commands/               rent:generate, deals:handover, tokens:prune, schedule.go
  resources/js/           Inertia pages: Landing, Admin/*
  tests/feature/          Go HTTP tests: api_*_test.go, admin_*_test.go

reverta-portal/           Vite + React SPA for landowners and developers (dev server :5174, proxies /api → :8000)
  src/styles/             tokens.css + fonts (copied unchanged from design specs)
  src/app/                router, providers (QueryClient, Auth), route guards
  src/api/                fetch client (base URL, bearer token, 401 → logout), typed endpoints, types.ts
  src/features/           auth, owner, developer, properties, proposals, deals, escrow, lease, notifications
  src/layouts/            PortalShell (sidebar / bottom tabs / top bar), DealLayout
  vitest + MSW tests

packages/ui/              (introduced when the admin UI starts) shared design system for both apps
  tokens.css, fonts, Tailwind theme preset, rv-bundle.css
  components: Button, Badge, StatCard, EscrowCard, MilestoneTimeline, ComparisonGrid, LedgerTable,
              CountdownCard, DocumentTile, EmptyState, NairaInput, PhoneInput, Stepper, skeletons,
              shadcn/ui primitives (Dialog, Tabs, Dropdown, Sheet, Toast, Table, Input)
  lib/format.ts           formatNaira(kobo), formatDate → "3 Dec 2026", formatPct(bps)

docs/, design specs/      unchanged
```

Postgres is provided by the developer (not Docker); point `DATABASE_URL` in `reverta-backend/.env` at it.

**Working style:** the build goes in small steps. Each step is one reviewable change (a migration, a handler and its test, a page), it ends green, and it's handed over for review before the next step starts.

## 3. Cross-cutting rules

| Concern | Rule |
| --- | --- |
| Money | `int64` kobo in the DB, Go and JSON (`*_kobo` fields). Only `formatNaira` in `packages/ui` converts. Display `₦12,500,000` with tabular numerals. |
| Percentages | Owner rent share as **basis points** (`3000` = 30.00 %). |
| Dates | `date.Now(ctx)` only. JSON uses ISO 8601. The UI shows `3 Dec 2026`. Rent `period` = `YYYY-MM`. |
| State transitions | Only in `actions/`, inside `db.Transaction`. Each one checks role and state, writes `activity_logs` and creates notifications. An illegal transition returns `422` with a message. |
| Concurrency | `LockForUpdate` on the escrow hold row (deposit, confirm, release) and the property row (acceptance). |
| Authorization | Policy abilities in model files. Cross-tenant access returns **404**. Route groups are guarded by role middleware. API responses include `can` flags (`can.approve`, `can.submit`), so the SPA never re-implements rules. |
| API conventions | `/api/v1`. Error shape: `{message, errors: {field: [..]}}` with `422` for validation, `401`, `403`, `404`. Lists are paginated `{data, meta}`. |
| Escrow | A **hold** is one payment from a payer to a payee (upfront payment now, rent later). Money only moves through its **append-only ledger** (no update or delete path, a `CHECK (amount_kobo > 0)` and a DB trigger that rejects UPDATE/DELETE). Held balance = deposits − releases − refunds, via `SUM`. A release needs **both parties' confirmations**. |
| Files | Attached files are a jsonb list of `File` {key, type, original_name, mime, size, uploaded_at} on their parent (property photos and documents, milestone evidence, deal documents), not separate tables. The storage path is derived from the key and never stored. Uploads append atomically in SQL (`col = col || ?`). Photos go on a public disk. Title documents and milestone evidence go on a **private** disk. The API returns **short-lived signed URLs** (an `<img>` or `<a>` can't send a bearer header). Admin gets the same through its session. Local disk in dev, Cloudflare R2 in prod. |
| Copy | Sentence case, no exclamation marks or emoji, and every empty state names the next step. |

## 4. Data model (migrations)

All tables have `id`, `created_at`, `updated_at`. **No database enums:** status and type columns are plain `String(...).Length(30)`, and the allowed values live in Go (typed constants in the model, validation rules on input, transitions only in `actions/`), so adding a value never needs a migration.

| Table | Columns | Constraints / notes |
| --- | --- | --- |
| users | name, email, phone, password, role (`landowner`/`developer`/`admin`) | unique email; admins seeded only |
| api_tokens | user_id, token_hash, name, last_used_at, expires_at | unique token_hash; pruned daily |
| properties | owner_id, title, state, city, area, address (nullable; street and number, shown only to the owner, admins and, in the agreement, both sides), plot_size_sqm, intended_use, site_condition (`bare_land`/`existing_building`), development_type (`new_build`; or `renovation`/`rebuild` on an existing building, the owner's choice), existing_structure (nullable text), description, desired_terms, title_status (`pending`/`verified`/`rejected`), title_note, title_reviewed_by/at, status (`listed`/`in_talks`/`in_deal`/`developed`/`handed_back`), photos and documents (jsonb `[]File`) | index (status, title_status, state, city) |
| proposals | property_id, developer_id, lease_years, development_plan, units (jsonb `[{type, count}]`), owner_units (same shape, the owner's part of them), floors (1 = bungalow), construction_months, upfront_payment_kobo, owner_share_bps, status (`pending`/`accepted`/`rejected`/`withdrawn`), reject_reason | **partial unique** (property_id, developer_id) WHERE status='pending' |
| deals | proposal_id, property_id, owner_id, developer_id, status (`agreement`/`cancelled`/`active`/`construction`/`leasing`/`handed_over`), lease_start, lease_end, handed_over_at, documents (jsonb `[]File`) | unique proposal_id; partial unique property_id WHERE status not in ('handed_over', 'cancelled') |
| agreements | deal_id, commencement_date (nullable), milestones (jsonb `[{name, month}]`, months after commencement), responsibilities (jsonb `[{task, party}]`, party `owner`/`developer`/`both`), version, history (jsonb), owner_agreed_at, developer_agreed_at | unique deal_id. Either side may revise; a new version clears the other side's agreement |
| milestones | deal_id, name, position, due_date, status (`pending`/`submitted`/`approved`), note, return_note, submitted_at, approved_at, evidence (jsonb `[]File`) | unique (deal_id, position) |
| escrow_holds | subject (`subject_type`/`subject_id`: a deal now, a tenancy later), purpose (`upfront_payment`/`rent`), payer_id, payee_id, amount_kobo, status (`awaiting_deposit`/`held`/`released`/`refunded`), payer_confirmed_at, payee_confirmed_at, released_at | `CHECK (amount_kobo > 0)`; one upfront-payment hold per deal |
| escrow_entries | hold_id, type (`deposit`/`release`/`refund`), amount_kobo, created_by | append-only (trigger) |
| units | property_id, deal_id (nullable: set while managed under a deal), manager_id, label, unit_type, for_owner, description, facilities (jsonb, null = the building's `unit_facilities`), photos, videos, rent_kobo (nullable until decided), rent_cycle (`day`/`month`/`year`) | unique (property_id, label). Rent is the asking price. Units outlive the deal, ready for direct rentals after handover |
| tenancies | unit_id, tenant_name, tenant_phone, rent_kobo, rent_cycle, start_date (any day), end_date (nullable) | the agreed terms. Yearly is the usual residential let; a shortlet is a `day` tenancy whose end_date is check-out |
| rent_payments | tenancy_id, period_start, period_end (any dates; one year, one month, or a whole stay), amount_due_kobo, amount_paid_kobo, paid_at | unique (tenancy_id, period_start); end > start; paid between 0 and due. Rent is due in advance on period_start. Status is **derived** (`RentPayment.Status`): paid / partial / overdue (not paid in full more than the grace days, default 5, after period_start) / upcoming |
| notifications | user_id, type, message, link (portal or admin path), read_at | in-app only |
| activity_logs | deal_id, actor_id, action, detail (jsonb) | DL-6 |
| sessions, cache, jobs, password_reset_tokens | framework | |

**Default milestones:** Approvals obtained, Foundation, Structure, Finishing, Ready for leasing. They carry no money. They start as a plan in the agreement, spread over `construction_months` from the commencement date, and become real milestones once both sides sign.

## 5. Backend

### Core actions (shared by API and admin)

- `AcceptProposal`: in one transaction, lock the property and assert it's `listed` and the proposal open. Then set the proposal to accepted and the property to `in_talks`, and create the deal as `agreement`. Other open proposals stay open but on hold. The milestones, the escrow hold and turning down the others come later in the agreement flow (decision 7).
- `EndTalks`: the deal must be at `agreement` and the actor one of its two sides, with a reason. Cancel the deal, reopen the listing, and close the accepted proposal (`rejected` if the owner ended it, `withdrawn` if the developer did). Money in escrow goes back to the developer's wallet. The developer can't do this before the owner's deadline to sign, and nobody can while the payment is disputed.
- `ReviseAgreement` / `ApproveAgreement`: the deal must be at `agreement` and the version the latest. Acceptance creates version 1 from Reverta's standard draft. A revision counts as its author's agreement and clears the other side's. Nobody can agree without a commencement date after today, and the last milestone always falls when the accepted construction time ends.
- `AddSignedCopy` / `ConfirmOwnerSigning`: both sides must agree and any upfront payment must be `held` and not disputed. The copy can be one file or a photo of each page. While one is on file, the terms can't change. Once the owner has confirmed, the developer can't take the money back, even after the deadline. The owner can take the confirmation back until the developer confirms, to correct a mistake.
- `ConfirmDeveloperSigning`: needs the owner's confirmation, the same version, and the exact amount in escrow repeated back. In one transaction: release the money to the owner's wallet, keep the signed text, set the lease dates and `active`, create the milestones, and turn down the other open proposals. It can't be undone.
- `ReportSignedCopy` / `ReviewSignedCopy`: a developer who finds the owner's copy wrong reports it instead of confirming, and an admin decides at `/admin/escrow`. If the copy is wrong, the owner's confirmation is cancelled and they get half of `ESCROW_DAYS`, counted from the admin's decision, to put it right. After that the developer can end the talks and take the money back.
- `SubmitMilestone`: the developer uploads evidence first (at least one photo or document), then submits with an optional note. The milestone must be `pending` and every earlier one approved. The owner sees nothing until it's submitted, and nothing can change while they check it.
- `ReturnMilestone`: `submitted` → `pending`, with a note on what to put right.
- `FinishReviews` (hourly, scheduled): an owner has `MILESTONE_DAYS` (7 by default) to answer a submitted milestone, fixed when it's submitted. They're reminded in the last third of that time. After it, the milestone counts as approved and is marked `auto_approved`.
- `ApproveMilestone`: the milestone must be `submitted` and the actor the landowner. No money moves. Since the two sides can rename milestones, their order decides: the first approval moves the deal to `construction`, and the last one moves it to `leasing` and the property to `developed`. The lease dates were set at signing.
- `RecordDeposit` (from the payment provider, after we check the payment with them): `awaiting_deposit` → `held`, with a deposit entry.
- `ConfirmRelease` (payer or payee; for rent later, since signing releases the upfront payment): stamps that party's confirmation. When both have confirmed, a release entry is written and the hold becomes `released`, in the same transaction. `RefundHold` (admin) writes a refund entry for a disputed or cancelled hold.
- `RecordRentPayment` (rejects over-payment).
- `GenerateRentRecords`: idempotent upsert. Runs when a tenancy is created and daily through `rent:generate` (LS-5).
- `LeaseSummary`: expected vs collected by month, the overdue list, owner share (collected × bps / 10000), and the countdown to `lease_end`.
- `Handover`: `leasing` → `handed_over`, property → `handed_back`. Runs from the admin action and daily through `deals:handover`.
- `IssueToken`, `RevokeToken`.

### Portal API (`routes/api.go`, prefix `/api/v1`)

| Method and path | Role | Handler pkg | Req |
| --- | --- | --- | --- |
| POST /auth/register, /auth/login; DELETE /auth/session; GET /me | public / any | `registrations`, `tokens`, `me` | AU-1, AU-2 |
| POST /auth/forgot-password, /auth/reset-password | public | `passwordresets` (reset link points to the portal) | AU-4 |
| GET /owner/dashboard, GET /dev/dashboard | owner / dev | `ownerdashboard`, `developerdashboard` | |
| GET, POST /properties; GET, PATCH /properties/:id | owner (own), dev (listed, verified/pending) | `properties` (role-scoped Index, edit lock) | PR-1, 3, 4, 5 |
| POST, DELETE /properties/:id/photos, /documents (multipart) | owner | `propertyphotos`, `propertydocuments` | PR-1, PR-2 |
| GET /properties/:id/proposals | owner | `propertyproposals.Index` (comparison payload incl. best-per-row) | PP-3 |
| POST /properties/:id/proposals; GET /proposals | dev | `proposals` | PP-1, PP-2 |
| POST /proposals/:id/acceptance, /rejection, /withdrawal | owner / owner / dev | `acceptances`, `rejections`, `withdrawals` | PP-2, 4, 5 |
| PUT /deals/:id/agreement; POST /deals/:id/agreement/approval | parties, during talks | `agreements`, `agreementapprovals` | decision 7 |
| GET /deals/:id/agreement/document | parties | `agreementdocuments` | decision 7 |
| POST, PATCH /deals/:id/payments | developer, once both agree | `dealpayments` (open the checkout; check how it went) | decision 9 |
| GET /wallet | any | `wallets` (own balance and entries) | decision 9 |
| POST /webhooks/payments/:gateway | the payment provider, signed | `paymentwebhooks` | decision 9 |
| POST /deals/:id/signed-copies; DELETE /deals/:id/signed-copies/:key | owner, once the money is in escrow | `signedcopies` (private files) | decision 7 |
| POST, DELETE /deals/:id/owner-signature | owner | `ownersignatures` (confirm; take back before the developer confirms) | decisions 7 and 10 |
| POST /deals/:id/developer-signature | developer, after the owner | `developersignatures` (binds the deal, releases the money) | decisions 7 and 10 |
| POST /deals/:id/signed-copy-report | developer, after the owner | `signedcopyreports` | decision 10 |
| POST /deals/:id/cancellation | parties, before both sign | `cancellations` | decision 7 |
| GET /deals; GET /deals/:id | parties | `deals` (header, terms, `can` flags) | DL-1 |
| GET /deals/:id/milestones, /escrow, /documents, /lease, /activity | parties | `dealmilestones`, `dealescrow`, `dealdocuments`, `leases`, `dealactivity` | DL-1, ES-3, LS-4, DL-6 |
| POST /escrow-holds/:id/confirmation | payer or payee | `escrowconfirmations.Store` (releases once both have confirmed) | escrow decision 3 |
| POST, DELETE /milestones/:id/evidence (multipart) | dev | `milestoneevidence` | DL-3 |
| POST /milestones/:id/submission, /approval, /return | dev / owner / owner | `milestonesubmissions`, `milestoneapprovals`, `milestonereturns` | DL-3, DL-4, ES-2, LS-1 |
| POST /deals/:id/documents | parties | `dealdocuments` | DL-5 |
| PUT /deals/:id/owner-units | developer, once the building is finished | `ownerunits` | decision 11 |
| POST /deals/:id/owner-units/approval, /return | owner | `ownerunitapprovals`, `ownerunitreturns` | decision 11 |
| PUT /deals/:id/facilities | developer | `facilities` (shared by every unit) | decision 11 |
| PATCH /units/:id; POST, DELETE /units/:id/photos, /videos | the unit's manager | `units`, `unitphotos`, `unitvideos` | LS-2 |
| GET /units/:id | the unit's manager, both sides of its deal | `units.Show` (tenants and their rent) | LS-3 |
| POST /units/:id/tenancies; PATCH /tenancies/:id | the unit's manager | `tenancies` (let a listed unit; set, move or clear the end date) | LS-2 |
| POST, DELETE /rent/:id/receipts | the unit's manager | `rentreceipts` (rent collected by hand; a mistake can be taken off within a day) | LS-3 |
| GET /notifications (+ unread count); PATCH /notifications/:id; POST /notifications/read-all | any | `notifications` | NT-1, NT-2 |
| GET /files/:signed | signed URL | `files` (streams from the private disk) | PR-2, DL-3 |

### Admin (`routes/web.go`, Inertia, session)

| Route | Handler pkg | Req |
| --- | --- | --- |
| GET / (landing), GET /og meta | `landing` | |
| GET/POST /admin/login, POST /admin/logout | `adminsessions` | AU-2 |
| GET /admin/verification, /admin/verification/:property; POST /admin/properties/:id/title-review | `admintitlereviews` | VR-1, VR-2 |
| GET /admin/escrow; POST /admin/payments/:id/dispute-outcome | `adminescrow` (balance, book check, disputes, holds, movements), `admindisputes` | decision 9 |
| POST /admin/deals/:id/signed-copy-review | `adminsignedcopies` | decision 10 |
| GET /admin/deals, /admin/deals/:id; POST /admin/escrow-holds/:id/deposit, /refund | `admindeals`, `adminescrowdeposits`, `adminescrowrefunds` | escrow decision 3 |
| POST /admin/deals/:id/handover | `adminhandovers` | rule 8 |
| GET /admin/notifications | `adminnotifications` | NT-1 |

## 6. Frontends

### Shared design system (`packages/ui`)
- Copy `tokens.css` and the fonts. A Tailwind v4 theme maps the tokens to utilities (`bg-surface`, `text-ink`, `border-line`, `bg-escrow-soft`…), plus the spacing, radius, type scale and the 640/1024/1280 breakpoints. Light/dark follows `prefers-color-scheme` plus `data-theme`. No raw hex anywhere.
- Turn the five `rv-` components into typed React components, keeping the `rv-` classes, and add the composite components from §2. shadcn/ui primitives are re-themed with the tokens. Lucide icons at 20 px, 1.5 stroke.
- The package is consumed as source by both Vite builds, with no separate build step.

### Portal (`/portal`): landowner and developer screens
- **Stack:** React Router (data routers), TanStack Query (server state, polling the unread count every 30 s), React Hook Form + Zod (client checks; the server stays authoritative and its 422 errors map onto fields).
- **Auth:** the token is kept in memory and in `localStorage`. On a `401` the portal clears the token and redirects to `/login`. Route guards redirect by role.
- **Routes** (PDD routes kept):
  - Public: `/login`, `/signup` (role picker cards, +234 phone), `/forgot-password`, `/reset-password`.
  - Landowner: `/owner`, `/owner/properties`, `/owner/properties/new`, `/owner/properties/:id/edit` (stepped form), `/owner/properties/:id/proposals` (comparison grid).
  - Developer: `/dev`, `/dev/properties` (filters, verified-only on), `/dev/properties/:id`, `/dev/properties/:id/propose` (live summary panel), `/dev/proposals`.
  - Shared: `/deals`, `/deals/:id` + tabs `milestones`, `escrow`, `documents`, `lease` (nested routes under `DealLayout`), `/notifications`. During talks `/deals/:id` is the agreement, and `/deals/:id/edit` sends a new version of it, and `/deals/:id/document` is the full text to read and print. The developer comes back from the checkout to `/deals/:id/payment`. `/wallet` is each user's balance and history.
- **Polish targets:**
  - ComparisonGrid and the deal room.
  - Skeletons and empty states for every list, the locked-property state, and the escrow states (awaiting deposit, held with who has confirmed, released).
  - Optimistic updates only for marking notifications read. Money-moving actions wait for the server.
- **Dev:** Vite proxies `/api` → `localhost:8000`, so there's no CORS in development.

### Inertia app (inside the Go repo)
- **Landing:** tagline, how it works in 3 steps, and CTAs to `app.reverta.ng/signup?role=landowner|developer`. OG image and favicon come from `design specs/assets`.
- **Admin:** verification queue with document viewer and verify/reject dialog, the all-deals list with the escrow deposit form and handover action, and notifications. It uses `packages/ui`, so it looks the same as the portal.

## 7. Phases

Every phase ends green: `go test ./...`, `go vet ./...`, `npm run types:check` and `npm run check` in all workspaces, and `vitest`. Each phase adds factories and seed data so the product stays demoable.

| # | Phase | Scope | Done when |
| --- | --- | --- | --- |
| 0 | **Foundation** (1.5 days) | Done: `reverta-backend` (`laravel new`) and the `reverta-portal` starter (Vite, React, TS, Tailwind with design tokens, fonts, logo, `/api` proxy, API health check). Next: router, query client, API client, PortalShell; Inertia AdminShell and a landing stub; CORS origins plus env config; `git init` and GitHub Actions CI | Both apps render the styled shell in light and dark mode; the portal reaches `/api/v1/health` through the proxy; CI green |
| 1 | **Auth and roles** (1.5 days) | AU-1 to AU-3, AU-4: API register/login/logout/me with hashed tokens; role guards for API and admin; admin session login; seeded admin; portal signup with role picker, login and guards | Go tests: tokens issued, hashed, expired and revoked; each role reaches only its own routes; admins rejected by the API login and portal users by the admin login. Portal: the full sign-up → home flow |
| 2 | **Properties and title verification** (2 days) | PR-1 to PR-5 (API plus portal stepped form, list, browse with filters, detail); uploads; signed file URLs; VR-1 to VR-3 (admin queue, viewer, verify/reject; status and note visible to the owner) | Landowner lists, admin verifies, developer finds it with filters. Tests cover isolation (404s), the edit lock and signed URL expiry |
| 3 | **Proposals** (1.5 days) | PP-1 to PP-5; proposal form with live summary; comparison grid; acceptance transaction plus milestone generation (DL-2) and the upfront-payment escrow hold | Tests: one pending per developer (including concurrent submits), withdraw rules, acceptance atomicity, six milestones and one hold created |
| 4 | **Deal room, milestones and escrow** (2 days) | DL-1, DL-3, DL-4, DL-6; progress-only milestones; escrow holds with admin deposit, two-party release confirmation and admin refund; deal status transitions | Tests: submit, return, resubmit, approve; deal moves to construction and then leasing; a release needs both confirmations; a release without a deposit is refused; the ledger can't be edited |
| 5 | **Leasing** (1.5 days) | LS-1 to LS-5; units, tenancies, payments; rent generation command plus schedule; lease tab with rent grid, overdue list, owner share and countdown; admin handover | Tests with `client.Travel`: overdue after the grace day, owner share maths, lease dates, handover |
| 6 | **Dashboards, notifications and documents** (1 day) | Owner and developer dashboards; NT-1, NT-2 in the portal and admin; DL-5 | Every transition notifies the right users; the badge updates through polling |
| 7 | **Demo data, polish and deploy** (1.5 days) | Demo seeder (2 landowners, 3 developers, 8 properties, competing proposals, one deal mid-construction, one in leasing with 12 months of rent and an overdue tenant); states, mobile and a11y pass; Playwright run of the demo script across the portal and admin; deploy; rehearse twice | The 15-minute demo runs on the public URLs with no errors |

That's about **12.5 working days**. The extra 2 days compared with a single Inertia app come from the API layer, token auth, SPA plumbing and the shared UI package. If the date is fixed, cut in this order: LS-5 (enter rent rows manually), NT-1/NT-2, DL-5, the DL-6 UI (keep the writes), PP-5, AU-4, PR-5.

## 8. Testing

- **Go:** feature tests per module.
  - API tests use JSON assertions with a bearer token header. Admin tests use `ActingAs` and Inertia page assertions. Upload tests use `webtest.File`.
  - Name tests after requirement IDs (`TestPP4_AcceptCreatesDeal`).
  - Must-cover: role and tenant isolation on every route, every rejected state transition, the escrow held balance never going negative, release only after both confirmations, rent maths, token expiry and revocation.
- **Portal:** Vitest + Testing Library + MSW for the comparison grid, proposal live summary, milestone actions, naira input and the auth guard.
- **End to end:** one Playwright spec that follows the demo script against a seeded DB (Phase 7).

## 9. Deployment

| Piece | Target |
| --- | --- |
| Go app (API, admin, landing) | Single binary plus `public/build` in a multi-stage Docker image, on Fly.io, Render or a VPS (Laravel Cloud is the framework-native option). Web process, plus a worker for `queue:work` and the scheduler. Migrations run on deploy. |
| Portal | `vite build` static output on Cloudflare Pages or Netlify at `app.reverta.ng`, with an SPA fallback to `index.html`. `VITE_API_URL=https://reverta.ng/api/v1`. |
| Data | Managed Postgres (Neon or Supabase), Cloudflare R2 for files. |
| Config | CORS `AllowedOrigins` = the portal origin only. CSP on the portal. Demo passwords go in the pitch notes, not the repo. |

## 10. Risks and open questions

**Risks**
- Laravel for Go is **pre-1.0 beta**. Pin `go.laravel.com v0.3.0` and read its bundled docs, not PHP Laravel's.
- Keeping the API contract and the SPA types in sync is manual (`portal/src/api/types.ts`). Each API test asserts the JSON shape, so drift breaks a Go test first. If drift becomes painful, move to OpenAPI and codegen.
- Bearer tokens in `localStorage` are exposed to XSS. This is acceptable for a simulated-money demo, but revisit it (HttpOnly cookie sessions) before handling real deals.
- Title documents are sensitive: private disk, signed short-lived URLs, no public links.

**Spec gaps where this plan picks a default (please confirm)**
1. The final milestone is called "Handover to leasing" (DL-2) and "Ready for leasing" (rule 2). The plan uses **Ready for leasing**.
2. ~~The milestone split~~: no longer applies, milestones carry no money (product decision 2).
3. "Best value" per comparison row: higher is better for upfront, share and units; lower for construction months. **Lease years is unranked.**
4. Developers see `verified` and `pending` listings (verified-only defaults on). Rejected listings are hidden. **Proposals only on verified titles.**
5. Property status goes `in_talks` (proposal accepted) → `in_deal` (both signed) → `developed` (leasing starts) → `handed_back` (handover).
6. Rent records start at the tenancy start date. The grace day is 5.
7. Domains: `reverta.ng` for landing, admin and API, and `app.reverta.ng` for the portal, pending the brand and domain checks in the PRD.

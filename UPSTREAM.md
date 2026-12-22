# What Homarr's REST API is missing

This provider uses only Homarr's REST/OpenAPI surface (see "Why the surface is
small" in the [README](README.md)): a managed resource needs a create, a REST
read-back and an update or delete. This file lists, item by item, what Terraform
users would want to manage, what Homarr offers today, what upstream would have to
change, and what the provider would then add.

* **Provider:** 0.4.0, verified against Homarr 2.17.1.
* **Homarr:** 2.17.1, tag `v2.17.1` = `b7950da68` (2026-12-19), the latest
  release. Rechecked against `origin/dev` @ `52999a3ee` (2026-12-21); the REST
  surface is identical. What changed since 2.5.2 is in
  [REST changes since 2.5.2](#rest-changes-since-252).
* **References:** `v2.17.1:<path>:<line>` is the Homarr tree at the tag; a
  reference to an older tag, such as `v2.9.1:`, records the state at that
  release. `origin/<branch>:` is an unmerged upstream branch, and `t2o:` is
  `trpc-to-openapi@3.3.0/dist/esm`, the version Homarr still pins and patches
  (`v2.17.1:patches/trpc-to-openapi.patch`, unchanged since 2.9.1).
  [#7174](https://github.com/homarr-labs/homarr/pull/7174) is cited by procedure
  and endpoint names, never by line, because it is open and its lines will move.
  Within an item, a bare file name such as `board.ts:686` refers to the file
  cited in full earlier in that item; router files live under
  `packages/api/src/router/`.

Upstream discussion of the largest gap, board content, is in
[homarr-labs/homarr#6435](https://github.com/homarr-labs/homarr/issues/6435),
closed on 2026-10-02.

## Summary

| # | Capability | REST today | Main upstream change | Priority | Effort | Existing upstream work |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | [Board content](#1-board-content-sections-tiles-options) | write-only `PUT /content` (it updates only placements that already exist; since 2.9.0 it rejects out-of-bounds ones; since 2.17.0 boards with deck cards need `expectedRevision`, which no REST read returns), `POST /items` (first tab), item-layout `PATCH`; per-item read, options patch and delete are tRPC/MCP only (2.14.0) | `GET /api/boards/{id}/content` with `contentRevision`; per-item `GET`/`PATCH`/`DELETE` (REST meta on the 2.14.0 procedures) | high | M | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open; split requested, conflicts with `dev`, its `GET /content` lacks `contentRevision`); `origin/add-more-openapi` items router (stale); #6435 |
| 2 | [Layouts, column count](#2-board-layouts-and-column-count) | write-only `PUT /layouts`: without `initialLayouts` it rewrites every row from the client's array and needs the mobile id; since 2.17.0 `initialLayouts` merges three ways (409 on conflict) and its response is the only way to see stored layouts | `GET /api/boards/{id}/layouts`, or `mobileLayoutId` in create output | high | S | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, conflicts with 2.17's `saveLayouts`): layouts `GET`, per-layout `PATCH`, `mobileLayoutId` and gutters on create; #7925 (2.17.0): `initialLayouts` |
| 3 | [Board permissions](#3-board-permissions) | none | `GET`/`PUT /api/boards/{id}/permissions[/users\|/groups]`; validate principals | high | S | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open) |
| 4 | [Groups](#4-groups) | none (a user's memberships only, via `GET /api/users/{id}/sign-in-information`, 2.15.0) | register `groupRouter`; meta and output on 10 procedures plus an authoritative members `PUT` | high | M | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, conflicting, split requested): all 11 endpoints; `origin/add-more-openapi` 7ea71a57b (stale) |
| 5 | [A user's group membership](#5-a-users-group-membership) | create-only `groupIds`, no id returned; memberships readable since 2.15.0 (`GET /api/users/{id}/sign-in-information`) | `PUT /api/users/{id}/groups`; `{id}` from create; optionally `groupIds` in `GET /api/users/{id}` | high | S | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, conflicting, split requested); #7078 widgets only |
| 6 | [Integrations](#6-integrations) | request proxy and connection test only (the test refuses read-only keys since 2.11.0) | CRUD, kinds, permissions; throw instead of `{error}`; `skipConnectionTest`; 4xx before writing | high | M | #6874, #7014 (released); #7296 (released in 2.11.0, `externalUrl`, tRPC only); [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, conflicting with `dev`) |
| 7 | [Search engines](#7-search-engines) | none | flat input schema; CRUD returning an id (409 on duplicate `short`); `/api/settings/search` | medium | S | none |
| 8 | [API keys](#8-api-keys) | none | `GET`/`POST`/`DELETE /api/api-keys` (+ `GET {id}`), with `oauthClientId` to tell OAuth keys apart and `readOnly` | medium | S (M with name and expiry) | none (#7146 only added MCP OAuth keys to the same table; #7297, released in 2.11.0, added read-only keys over tRPC and the UI only) |
| 9 | [Media and icons](#9-media-and-icons) | none | JSON/base64 upload; media `GET`/`DELETE`; `GET /api/icons` | medium | M | none (#7702 and #7934 changed icon search only) |
| 10 | [Other server settings](#10-other-server-settings) | `board` key only | `GET`/`PATCH /api/settings/{key}` with strict schemas | medium | M | `/api/settings/board` pattern (#6213); [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open), `board` key only: only changed home-board ids checked; 2.13.0 theme router is tRPC/MCP only |
| 11 | [App tile options](#11-app-tile-options) | covered by 1; options are stored unvalidated and often partial; since 2.9.0 legacy `openInNewTab` is rewritten to `openIn`; since 2.12.0 a tile `dockerContainer` overrides the app's link | nothing beyond 1; server-side option validation recommended | medium | S | #7196 (released in 2.9.0): `openIn` rewrite; #7428 (released in 2.12.0): tile `dockerContainer`; [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open): the same rewrite on the item `PATCH` |
| 12 | [Clearing an email](#12-clearing-a-users-email) | `PUT /api/users/profile` cannot clear | treat `email: null` as clear | low | S | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open) |
| 13 | [Certificates](#13-certificates-delete-list-trusted-hostnames) | `GET /{fileName}`, `POST /root` | `DELETE`, a list, trusted-hostname endpoints | medium | S | #7033, create-only by design |
| 14 | [Docker and Kubernetes](#14-docker-and-kubernetes) | none for Docker or Kubernetes; since 2.15.0 an app's container link through `/api/apps` (admin), managed by 0.4.0 | nothing needed | low | — | #7498 (released in 2.15.0): app container link |
| 15 | [Other routers](#15-other-configuration-like-routers) | none | cron jobs, assistant, custom widgets, widget secrets, bootstrap | low–medium | S–L | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, conflicts with `dev`, split requested) for `POST /api/users` → `{id}` only; unmerged disable-users branch |
| 16 | [Board lifecycle details](#16-board-lifecycle-details) | works, with surprises; since 2.5.0 a deleted home board blocks settings saves; since 2.17.0 a new board rarely becomes the creator's home board | 409 on create, 403 vs 404, settings cleanup on delete, copy source | medium | S | [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, conflicts with `dev`, split requested): 409, 403 and only changed home-board ids checked; delete cleanup and copy source dropped |

## REST changes since 2.5.2

From 2.6.0 to 2.17.1 only one release adds a REST endpoint: 2.15.0 adds
`GET /api/users/{userId}/sign-in-information`, so the generated document has 53
operations instead of 52. None is removed or renamed, the allow-list is
unchanged (`v2.17.1:packages/api/src/open-api.ts:19-34`), and the `info` and
`certificates` routers have no diff since 2.9.1. Every other new capability is
tRPC- or MCP-only. Behaviour changes on existing endpoints:

* **2.7.0 (#7238):** `POST /api/apps` and `PATCH /api/apps/{id}` no longer trim
  `href` or refuse `javascript:` (`v2.17.1:packages/validation/src/app.ts:5-8`);
  `""` still becomes `null`. The provider keeps refusing both as its own policy.
* **2.7.0:** the eight `wazuh*` widget kinds are merged into `wazuh` (#7211), so
  `POST /api/boards/items` and `PUT /content` answer 400 for the old kinds;
  `thingport-*` widget kinds are added (#7223), and `sportarr` and `thingport`
  integration kinds widen the request proxy's `integrationKind`
  (`v2.17.1:packages/definitions/src/widget.ts:46-49`, `:69`;
  `v2.17.1:packages/definitions/src/integration.ts:512`, `:902`).
* **2.9.0 (#7351):** placement bounds are checked on `PUT /content`,
  `POST /items` and the item-layout `PATCH` (item 1).
* **2.9.0 (#7196):** the app tile option `openInNewTab` becomes `openIn`, and
  legacy keys are rewritten on `PUT /content` and `POST /items` (item 11).
* **2.10.0:** zod goes from 4.4.3 to 4.6.6, which regenerates the schema shapes
  of the OpenAPI document without changing what is accepted, and
  `POST /api/invites` keeps `expirationDate` without seconds valid through a
  union (`v2.17.1:packages/api/src/router/invite.ts:62`).
* **2.11.0 (#7297):** a request with an unknown `ApiKey` gets 401 with body
  `{"error":"UNAUTHORIZED"}` before routing
  (`v2.17.1:apps/nextjs/src/app/api/[...trpc]/route.ts:37-39`). Read-only API
  keys: every mutation, and every query with meta `readOnly: false`, answers 403
  "This credential only permits read-only operations"
  (`v2.17.1:packages/api/src/trpc.ts:130-135`,
  `v2.17.1:packages/api/src/credential-access.ts:5-6`). The only such REST query
  is `GET /api/integrations/{id}/test-connection`. Keys are still created only
  over tRPC and the UI, which proposes read-only keys (item 8).
* **2.12.0:** the connection test's `error` enum gains `openmediavault` and
  `frigate`.
* **2.13.0 (#7497):** board tabs: a board has one to five main-canvas roots
  (`v2.17.1:packages/definitions/src/section.ts:24`), sections take an optional
  `name` (the tab name), `PUT /content` answers 400 outside that range, and
  `POST /api/boards/items` places the item in the tab with the lowest `yOffset`
  (`v2.17.1:packages/api/src/router/board.ts:2514-2523`). Header preferences move
  to format 4 (`v2.17.1:packages/validation/src/header-preferences.ts:12`): a
  built-in `boardTabs` and `tabsDisplay`; a `PATCH` that sends version 3 is 400,
  and stored formats 1–3 are migrated on read. The `smartHome-controls` widget
  kind is added (#7521).
* **2.13.0 (#7468):** board `primaryColor`, `secondaryColor` and `itemRadius`
  become nullable on `GET`/`PATCH /api/boards/{id}/settings`; `null` inherits
  the instance theme, which has no REST path, and new boards get `null` (items
  10 and 16).
* **2.14.0:** containers take `autoExpand` options on `PUT /content` (#7394);
  header preferences take widget items (#7608), and header writes become a
  compare-and-swap that answers 409 "Header preferences changed too often to
  update" after five retries
  (`v2.17.1:packages/api/src/router/user/preferences.ts:139`); integration kinds
  `homey` and `yuvomi`.
* **2.15.0:** apps take an optional `dockerContainer` link, `name@endpointId`
  (#7498; `v2.17.1:packages/validation/src/app.ts:24-34`,
  `v2.17.1:packages/api/src/router/app/docker-container-link.ts:9-24`; item 14).
  `GET /api/users/{userId}/sign-in-information` (#7420,
  `v2.17.1:packages/api/src/router/user.ts:507-583`) returns a user's provider,
  email, subject and groups, for the user themselves or an admin; it is the first
  REST read of group memberships (items 4 and 5). Integration kinds `pfsense` and
  `youtarr`.
* **2.16.0:** the `metricGraph` widget kind (#7685), also for header widgets;
  integration kind `dockhand`. On SQLite, `DELETE /api/apps/{id}` now sets the
  `app_id` of linked integrations to `null` (#7763; bug 15).
* **2.17.0:** container decks and guarded saves: `PUT /content` takes optional
  `expectedRevision`, `saveId` and `includeCreatedItems`, answers 409 for a stale
  revision, and requires `expectedRevision` when the stored or submitted board
  has deck cards (`v2.17.1:packages/api/src/router/board.ts:1785-1820`); only
  tRPC queries return `contentRevision`. A section kind change, duplicate ids and
  two placements in one layout are now 400. `PUT /api/boards/{id}/layouts` takes
  optional `initialLayouts` and `recoverLayoutIds` for a three-way merge (#7925;
  item 2). `POST /items` and the item-layout `PATCH` are deck-aware.
  `POST /api/boards` makes the new board the creator's home board only when no
  user, group or server home board applies (`board.ts:721`, `:762-767`; item 16).
  Board settings gain `containerOpacity` (#7876). The connection test's `error`
  enum gains `credentialVerificationUnavailable`. Integration kinds `freshrss`
  and `recasaos`.
* **2.17.1:** client-only.

`origin/dev` @ `52999a3ee` after 2.17.1 changes no REST behaviour; its generated
document is identical to 2.17.1's.

## Open upstream PR #7174

[#7174](https://github.com/homarr-labs/homarr/pull/7174), "feat(api): extend the
REST API for boards, users, groups and integrations", is open against `dev`; it
is not merged and in no release. Its head is `4ad24b623` (2026-11-25), on top of
a merge of `dev` at `c7d848199` (2026-11-24), which is after 2.14.0 and before
2.15.0. It adds 30 operations (82 against 52 at its base, 83 against `dev`'s 53
once merged); the endpoint set is the same as at `936634deb`, the head this file
was first written against. By the PR's own composition they are 9 board, 12
group and user, and 9 integration operations. GitHub reports it as conflicting
with `dev`. On 2026-12-10 the maintainer ajnart asked for it to be split into
three smaller PRs and brought up to date with `dev`, and the label `needs triage`
was replaced by `specced-out`; on 2026-12-15 it was labelled `ready for test`.
No author reply and no new commit have followed.

ajnart has also changed the branch. His 470f24583 drops `sourceBoardId` with its
migrations, the `app` option validation and defaults, the clean-up of instance
home boards on board delete and the onboarding change, moves the principal and
membership checks into shared `permission-principals.ts` and
`group-membership.ts`, and reuses stored integration secrets only while the URL
is unchanged. His 70e8c7592 makes `isActionAllowedAsync` treat the new 403 as
not allowed. His head commit 4ad24b623 hides internal error messages from REST
callers, serializes layout and placement writes per board in-process, makes the
integration update one transaction with 409 on a concurrent change, and skips
the layout repair on reads for read-only API keys. One PR covers several items,
so everything it adds is described below as proposed, not as what Homarr has
today, and every provider feature that relies on it is gated on the Homarr
release that ships it; older releases keep today's workarounds.

| Item | What #7174 delivers | Still missing |
| --- | --- | --- |
| [1](#1-board-content-sections-tiles-options) | `GET /api/boards/{id}/content` in the `PUT /content` shape; `GET`/`PATCH /api/boards/{boardId}/items/{itemId}` as new procedures, and `DELETE` as REST meta on `dev`'s 2.14.0 `deleteItem` | `contentRevision` in the read, without which a REST client cannot save a board with deck cards on 2.17; section endpoints; placement on `POST /items`; a `PUT` that inserts and deletes placements of existing entries |
| [2](#2-board-layouts-and-column-count) | `GET /api/boards/{id}/layouts` (no repair for read-only keys); `PATCH /api/boards/{boardId}/layouts/{layoutId}`; only changed layout rows written; `mobileLayoutId` and gutters on create | built on the pre-2.17 `saveLayouts`; `initialLayouts` (2.17.0) already gives `PUT` clients its concurrency protection; adding or removing one custom layout still needs the full-array `PUT` |
| [3](#3-board-permissions) | meta and output on `GET /api/boards/{id}/permissions` and both `PUT`s; 400 for a repeated principal, 404 for an unknown one | optional per-grant endpoints; the existence check is not locked |
| [4](#4-groups) | `groupRouter` registered: 11 admin-only endpoints, including an authoritative members `PUT`; complete positions list | per-group position; `transferOwnership`; the branch predates 2.17.0's escaped `LIKE` name check and home-board query; bug 7 for desktop-only groups on mobile |
| [5](#5-a-users-group-membership) | `groupIds` in `GET /api/users/{userId}`; `PUT /api/users/{userId}/groups`; `{id}` and atomic memberships on `POST /api/users` | a check-then-write race on group ids; its `groupIds` read overlaps 2.15.0's `sign-in-information` |
| [6](#6-integrations) | the whole `integrationRouter`: kinds, list, get, create, update, delete, permissions; `BAD_REQUEST` with the failure category; `skipConnectionTest`; 4xx before writing; `null` keeps a secret only while the URL is unchanged; `externalUrl`; a transactional update with 409 | a non-transactional create; the llama.cpp `expectedApiKeyRevision` of 2.17.0; optional secret kinds not listed by kinds |
| [11](#11-app-tile-options) | legacy `openInNewTab` rewritten to `openIn` on the item `PATCH`, as 2.9.0 does on `PUT /content` and `POST /items` | option validation and defaults (dropped in 470f24583); tiles stay as partial as they are sent |
| [12](#12-clearing-a-users-email) | `email: null` or `""` clears; `provider` in `GET /api/users` | nothing but a release |
| [16](#16-board-lifecycle-details) | 409 on create; 403 for a visible board; only changed home-board ids validated; layout ids from duplicate | the name check is still check-then-insert; delete still leaves the instance home boards; onboarding unchanged; no `sourceBoardId` |

Of the [bugs](#upstream-bugs-found-along-the-way) below, it proposes fixes for
1, 2, 3, 4, 8, 12, 13, 16 and 19, and for 14 only the blocked settings saves.
Item 10 has no row, but #7174 changes its `board` key: only changed home-board
ids are checked. The `{id}` from `POST /api/users` (item 5) also serves item
15. Items 7, 8, 9, 13 and 14 are untouched.

A merge with `dev` must resolve `packages/api/src/open-api.ts`, the generated
`open-api-schema.json` (to be regenerated with 83 operations), and the routers
that `dev` rewrote after the PR's base: in `board.ts`, the 2.17.0 deck and
revision versions of `saveBoard`, `saveLayouts` and `deleteItem`, which the
PR's endpoints must adopt, with `contentRevision` added to
`GET /api/boards/{id}/content`; in the integration router, the transactional
create and the llama.cpp `expectedApiKeyRevision` check of 2.17.0; in
`group.ts` and the home-board query, the 2.17.0 fixes for the `LIKE` check and
bug 7; and in `user.ts`, the 2.15.0 `sign-in-information` procedure next to the
PR's `groupIds`.

#7297 (read-only API keys, item 8) and #7296 (an integration `externalUrl`,
item 6), open when this file was last written, were released in 2.11.0; neither
adds REST endpoints.

## 0. How a tRPC procedure becomes REST

The REST handler serves only `openApiRouter`
(`v2.17.1:apps/nextjs/src/app/api/[...trpc]/route.ts:46-54`) and authenticates
only with the `ApiKey` header, never with a session cookie (`route.ts:16`,
`:28-39`). Since 2.11.0 (#7297) a key that is sent but unknown is refused before
any procedure runs, with HTTP 401 and the bare body `{"error":"UNAUTHORIZED"}`
(`route.ts:37-39`) instead of the tRPC error body of point 8; provider 0.4.0
decodes both. That router is an allow-list
(`v2.17.1:packages/api/src/open-api.ts:19-34`): the whole `app`, `board`, `info`,
`invite`, `serverSettings` and `user` routers, and two procedures each from
`certificates` and `integration`.

Every item below has to pass this checklist:

1. **`.meta({ openapi: { method, path, tags, protect: true, summary, description } })`**
   is set on the procedure; inside a registered router, procedures without it
   are skipped (`t2o:utils/procedure.mjs:34-50`). `protect` only shapes the
   document (`t2o:generator/paths.mjs:89-90`); access is enforced by the
   procedure builder (`publicProcedure`, `protectedProcedure`,
   `permissionRequiredProcedure`, `v2.17.1:packages/api/src/trpc.ts:146-207`).
   Every builder starts from `credentialProcedure` (`trpc.ts:130-137`), which
   since 2.11.0 (#7297) refuses a read-only API key with 403 "This credential
   only permits read-only operations" for every mutation and for a query whose
   meta sets `readOnly: false`
   (`v2.17.1:packages/api/src/credential-access.ts:5-6`). The procedure type
   decides, not the HTTP method, which t2o does not tie to it
   (`t2o:adapters/node-http/procedures.mjs:14-15`): a write must be a mutation,
   and a read that acts on an upstream service needs `readOnly: false`, as
   `GET /api/integrations/{id}/test-connection` has
   (`v2.17.1:packages/api/src/router/integration/integration-test-stored-connection.ts:12-14`),
   the only REST operation that does.
   Optional authentication cannot be expressed, so `open-api.ts:51-56` rewrites
   `security` by hand for `GET /api/boards` and `GET /api/apps/{id}`.
2. **The router or procedure is registered in `open-api.ts`.** Meta alone is not
   enough since the allow-list replaced `generateOpenApiDocument(appRouter)`
   (#5579); the stale `origin/add-more-openapi` branch predates that change. The
   handler takes the first registered path pattern that matches, ignoring case
   (`t2o:adapters/node-http/procedures.mjs:20-31`, `t2o:utils/path.mjs:7-10`), so
   a static path must be declared before a parameterised sibling
   ([#7174](https://github.com/homarr-labs/homarr/pull/7174) declares
   `GET /api/integrations/kinds` before `GET /api/integrations/{id}`).
3. **`.output(zod)` is set.** Without it document generation throws "Output
   parser expects a Zod validator" (`t2o:generator/paths.mjs:58-63`). What zod
   cannot express is patched into the document by hand: since 2.17.0
   `open-api.ts:57-64` replaces `required` with `dependentRequired` in the
   `PUT /api/boards/{id}/content` response.
4. **The input is a top-level `ZodObject`**, or the generator throws "Input
   parser must be a ZodObject" (`t2o:generator/paths.mjs:74-79`). `.and()`
   intersections and discriminated unions are rejected. Homarr's
   `convertIntersectionToZodObject` merges only object∧object and **drops
   refinements**, at runtime too
   (`v2.17.1:packages/api/src/schema-merger.ts:4-21`; bug 10). t2o itself leaves
   root refinements out of the documented request body only
   (`t2o:generator/schema.mjs:94-108`), which `open-api.ts:71-83` patches back
   for `PATCH /api/users/preferences`.
5. **GET and DELETE inputs travel as path or query parameters**, so every field
   is a string, number, boolean, bigint or date, or an array of one (the query
   key repeated), and path parameters are required keys of the input object
   (`t2o:generator/schema.mjs:6-75`, `t2o:adapters/node-http/core.mjs:72-93`).
   Homarr patches t2o to always coerce non-string values
   (`v2.17.1:patches/trpc-to-openapi.patch:7-8`).
6. **Request bodies are JSON.** `POST`, `PUT` and `PATCH` need
   `Content-Type: application/json`, otherwise the handler answers 415
   (`core.mjs:52-61`); the REST route sets that header when it is missing
   (`route.ts:41-44`). The fetch adapter would parse x-www-form-urlencoded
   (`t2o:adapters/fetch.mjs:21-26`), but that check rejects it, and there is no
   multipart, so `zod-form-data` inputs such as `certificate.addCertificate`
   (`v2.17.1:packages/api/src/router/certificates/certificate-router.ts:85-91`)
   and `mediaUploadSchema` (`v2.17.1:packages/validation/src/media.ts:45`) cannot
   be exposed.
7. **Responses are plain `JSON.stringify`, not superjson** (`core.mjs:18-27`). A
   `Date` becomes an ISO string, as `GET /api/invites` already shows
   (`v2.17.1:packages/api/src/router/invite.ts:14-28`); `Map` and `Set` become
   `{}`, and a `BigInt` makes the response a 500.
8. **Failures throw `TRPCError`**, whose code maps to an HTTP status
   (`t2o:adapters/node-http/errors.mjs:2-24`) and a body
   `{message, code, data, issues}` (`core.mjs:141-162`): a zod input error is a
   400 "Input validation failed" with `issues`, and `data` carries the
   `zodError`, `error` and, since 2.9.0, `isBoardLayoutBoundsError` fields of
   Homarr's `errorFormatter` (`trpc.ts:84-92`).
   A procedure that *returns* `{ error }` gives a REST client HTTP 200.
9. **Housekeeping:** the tag in `open-api.ts:84-95`, a path assertion in
   `v2.17.1:packages/api/src/test/open-api.spec.ts:7-15`, and a regenerated
   `apps/docs/public/api/open-api-schema.json` (`scripts:update-openapi`,
   `v2.17.1:package.json:313`), which CI compares with the generated document
   (`v2.17.1:scripts/check-openapi-schema.mts:25-40`, run as `check:openapi` by
   `v2.17.1:.github/workflows/ci.yml:217-218`).

[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes to register
`groupRouter` and the whole `integrationRouter` instead of the two-procedure
`integration` sub-router (`integration.request` and `integration.testConnection`
keep their paths and operation ids), to add `GET /api/integrations/kinds` to the
optional-authentication override (point 1), and a `groups` tag. Its REST route
also passes `isOpenApiRequest: true` into the tRPC context, which integration
create and update use to keep connection-test details out of REST error bodies
(item [6](#6-integrations)). It branches from dev before 2.15.0 and now
conflicts with dev, `open-api.ts` and the generated schema included, so a merge
also needs a regenerated `open-api-schema.json` (point 9).

tRPC already accepts the `ApiKey` header, and since 2.11.0 refuses an unknown
one with the same 401
(`v2.17.1:apps/nextjs/src/app/api/trpc/[trpc]/route.ts:34-46`). Homarr's docs
tell REST users to "Use tRPC for advanced operations", and to read board content
through tRPC `board.getBoardByName` before `PUT /api/boards/{id}/content`, since
2.17.0 for its `contentRevision` too
(`v2.17.1:apps/docs/docs/management/api/index.mdx:13-19`);
[#7174](https://github.com/homarr-labs/homarr/pull/7174) leaves that page
unchanged. REST-only is the provider's own rule, kept because tRPC payloads are
superjson-encoded (`trpc.ts:83`) and change freely between releases.

## 1. Board content: sections, tiles, options

**Terraform users want** an authoritative `homarr_board_content` resource owning
every section and tile of a board, tabs and deck cards included, and/or a
`homarr_board_item` resource for one tile (`board_id`, `kind`, `options`,
`title`, `css_classes`, `border_color`, `integration_ids`, a placement per
layout), plus a data source — all with drift detection and import by board id.

**Homarr has today:**

* `board.saveBoard`, `PUT /api/boards/{id}/content`
  (`v2.17.1:packages/api/src/router/board.ts:1785-1807`, body `saveBoardAsync`
  `:1810-2319`). Input `boardSaveSchema` =
  `{id, sections[], items[], expectedRevision?, saveId?, includeCreatedItems?}`
  (`v2.17.1:packages/validation/src/board.ts:169-183`). Needs modify access
  (`board.ts:1811`), admin to add or reconfigure Custom Widgets
  (`:1862-1866`), and checks a changed timetable base URL (`:1868-1875`). It
  answers 400 when it is sent a duplicate id or two placements of one entry in
  one layout (`getSubmittedIds`, `:3629-3641`, since 2.17.0), when a stored
  section would change `kind` (`:1840-1845`, since 2.17.0), when a container
  or item placement names an unknown layout or section or does not fit the
  columns of its parent section (since 2.9.0, #7351; `:1853-1859`;
  `v2.17.1:packages/validation/src/board-layout-bounds.ts:33-82`), so a board
  whose stored placements are already out of bounds cannot be saved back
  unchanged, and when it leaves no main-canvas root or more than five (board
  tabs, since 2.13.0; `:1860`, `:2892-2906`). It rewrites legacy `app` option
  keys (`:1869`; item 11). It replaces the *set* of sections and items: omitted
  ones are deleted (`:1932-1933`, `:2099-2108`). Ids are client-chosen and
  inserted as sent (`:1909`, `:1941`); they are table-wide primary keys
  (`v2.17.1:packages/db/schema/sqlite.ts:405`, `:435`), so a client must
  generate globally unique ones. Existing entries are **not** fully replaced:
  * placements of a new item or container are inserted as sent
    (`board.ts:1951-1969`, `:1972-1989`);
  * for an existing item or container it only `UPDATE`s the placement rows that
    match `(id, layoutId)` (`:2028-2043`, `:2060-2075` on PostgreSQL;
    `:2224-2235`, `:2253-2266` on SQLite). A placement for a layout the entry
    has no row in is silently ignored, and an omitted placement is kept;
  * an existing section's `kind` cannot change (400 above), while an existing
    item's `kind`, `options` and `advancedOptions` are overwritten
    (`:1925-1930`, `:2021-2026`); a changed `kind` also gives the item a new
    `instance_id` (`:1927`; column since 2.17.0, `sqlite.ts:436`);
  * deleting a section deletes the item placements inside it (cascade,
    `sqlite.ts:362-364`), and a later `PUT` cannot re-create them for an
    existing item.

  Since 2.17.0 the save is guarded by a content revision. `expectedRevision`
  (64 characters) must equal the board's current `contentRevision`, a SHA-256
  over the stored layouts, sections, items, placements and integration links
  (`getBoardContentRevision`, `:3255-3276`), or the `PUT` answers 409 `Board
  changed since it was loaded. Reload the board before saving.`
  (`:1822-1831`, `:3278-3279`); with it, the response is
  `{contentRevision, createdItems?}`, without it an empty body
  (`boardSaveResultSchema`, `:118-121`). A repeated `saveId` returns the stored
  result from `board_save_receipt` instead of a 409 (`:1825-1828`,
  `:2109-2119`). `expectedRevision` is optional, except that a `PUT` without it
  answers 409 `Reload the board and pass its contentRevision as
  expectedRevision when saving deck cards.` whenever the stored or submitted
  board has a container with deck cards (`options.smart.states`;
  `:1814-1820`). **No REST operation returns `contentRevision`**: only the
  tRPC and MCP reads built on `getFullBoardWithWhereAsync` do (`:3463`), so a
  REST-only client cannot save a board that has decks. Deck rules
  (`:1877-1905`; `v2.17.1:packages/validation/src/container-deck.ts`): each
  item of a deck belongs to one card's `itemIds` (at most 32 cards, 128 items
  per card), items on different cards may share cells, placed items missing
  from every card join the first card with room, and a stored deck submitted
  without its `smart` options answers 409. An item updated by the `PUT` but
  removed meanwhile answers 409 (`:2884-2890`).
* `board.addItem`, `POST /api/boards/items` (`board.ts:2475-2593`, input
  `validation/board.ts:215-225`): returns `{itemId}` and places the item at the
  first free cell of the main-canvas root with the lowest `yOffset` (ties by
  id) — on a board with tabs (2.13.0) the first tab — in every layout
  (`board.ts:2514-2561`); it takes an optional `size` but no section, tab or
  position. Since 2.9.0 it bounds-checks the computed placements as well
  (`:2563-2567`). Since 2.17.0 it writes through `writeBoardPlacementsAsync`
  (`v2.17.1:packages/db/queries/board-placement.ts:19-52`), which locks the
  board row on PostgreSQL. Provider 0.4.0 uses it for the
  `homarr_board_add_item` action.
* `board.updateItemLayout`,
  `PATCH /api/boards/{boardId}/items/{itemId}/layouts/{layoutId}`
  (`board.ts:2721-2797`): moves or resizes an existing placement inside its
  section, answering 400 out of bounds and 409 on overlap (`:2756-2776`). Since
  2.9.0 the column check is the one `PUT /content` uses, with the message
  `Item "<id>" exceeds section "<sectionId>" bounds in layout "<name>": …`;
  "Item layout exceeds its section bounds" remains only for a row beyond 32767.
  Since 2.17.0 it is deck-aware: the item stays on its card, only items on the
  same card collide, and nested containers only on the first card
  (`:2761-2771`). The action uses it to position the new tile.
* **No REST read.** `board.getBoardByName` (`board.ts:1253-1267`, MCP meta, no
  `openapi` meta, no `.output()`) and the home-board query (`:1251`) return
  `getFullBoardWithWhereAsync` (`board.ts:3394-3464`): the board row, creator,
  layouts sorted by breakpoint (`:3477`), sections including the per-user
  `collapsed` flag (`:3492`) and, for tabs, `name`, items
  `{id, instanceId, kind, options, advancedOptions, layouts[], integrationIds[]}`
  (`:3498-3513`), the caller's permission rows (`:3436-3447`), and since 2.17.0
  `contentRevision` and `lastEditorRevision` (`:3460-3463`). Sections, items,
  placements and integration ids come in no defined order: the query has no
  `orderBy` (`:3406-3448`). Items go through a per-kind union (`:3530-3540`);
  one that fails to parse is logged and skipped (`:3542-3550`), and since
  `saveBoard` diffs against the same parse (`getBoardForWriteAsync`, `:1813`,
  `:3234-3237`), `PUT` neither updates nor deletes it. A section that fails to
  parse makes the read throw (`:3552-3558`). Sections go through a schema with a
  legacy `dynamic`→`container` transform
  (`v2.17.1:packages/validation/src/shared.ts:125-129`); options are
  superjson-parsed records (`board.ts:3483`, `:3509`). The read path may write:
  it repairs protected layouts (`:3455-3458`).
* Since 2.14.0 (#7611) three per-tile procedures exist for MCP and tRPC, with
  no `openapi` meta: `board.getItems` (`board.ts:2594-2633`; view access, one
  item or a page of at most 50 ordered by id, stored rows including unparseable
  items and `instanceId`), `board.updateItemOptions` (`:2634-2670`; merges
  top-level option keys and answers 409 when the item's `instanceId`, `kind` or
  stored options changed meanwhile,
  `v2.17.1:packages/api/src/router/board/item-options.ts:8-29`) and
  `board.deleteItem` (`board.ts:2671-2720`; since 2.17.0 it also drops the item
  from deck cards).
* Options are **not** validated per widget kind;
  `validateWidgetConfigurationsAsync` checks integrations only
  (`board.ts:197-252`), and the Custom Widget and timetable checks above are the
  only option checks. `kind` is an enum of 68 widget kinds
  (`v2.17.1:packages/definitions/src/widget.ts:1`); 2.13.0 added
  `smartHome-controls`, 2.16.0 `metricGraph`.
* No section endpoints; the section router has only the per-user
  `changeCollapsed`
  (`v2.17.1:packages/api/src/router/section/section-router.ts:12-72`).

**Upstream must:**

1. Add **`GET /api/boards/{id}/content`**: wrap `getFullBoardWithWhereAsync` with
   `.meta({openapi:{method:"GET", path:"/api/boards/{id}/content", tags:["boards"], protect:true}})`,
   input `z.object({id: z.string()})`, the access check of `getBoardSettings`
   (modify, `board.ts:1288`) or `getBoardByName` (view, `:1264`), and an output
   shape-compatible with the `PUT /content` input, so read→modify→write
   round-trips, plus the `contentRevision` that `PUT` needs as
   `expectedRevision` on a board with deck cards:
   ```
   { id, name, contentRevision,
     layouts:  [{ id, name, role: "mobile"|"base"|"custom", columnCount, leftGutterColumnCount, rightGutterColumnCount, breakpoint }],
     sections: [ { id, kind: "empty", xOffset, yOffset, name? }
               | { id, kind: "container",
                   options: { title, customCssClasses, borderColor, showLabel, collapsible, showOpenAll, scrollable, autoExpand, smart? },
                   layouts: [{ layoutId, parentSectionId, xOffset, yOffset, width, height }] } ],
     items:    [{ id, kind, options: {...}, advancedOptions: { title, customCssClasses, borderColor },
                  integrationIds: [...], layouts: [{ layoutId, sectionId, xOffset, yOffset, width, height }] }] }
   ```
   Export `emptySectionSchema` and `containerSectionSchema` from
   `validation/shared.ts` (`:55-61`, `:108-123`) and build the output union
   without the legacy transform; define items as one flat `ZodObject`
   (`kind: z.enum(widgetKinds)`, `options: z.record(z.string(), z.unknown())`,
   plus the `sharedItemSchema` shape). Leave out the per-user `collapsed` flag
   and the permission rows. Since a read-only API key (2.11.0) may call a
   query, the read should not repair layouts for such a key.
2. Add per-tile endpoints, for a `homarr_board_item` that does not own the whole
   board: `GET /api/boards/{boardId}/items/{itemId}` (same item shape);
   `PATCH /api/boards/{boardId}/items/{itemId}` with
   `{options?, advancedOptions?, integrationIds?}`, reusing the checks in
   `board.ts:1861-1875`; `DELETE /api/boards/{boardId}/items/{itemId}`; optionally
   an explicit `sectionId` (tab or container, and a deck card) and `layouts` on
   `POST /api/boards/items`. The 2.14.0 procedures `getItems`, `deleteItem` and
   `updateItemOptions` already do most of this; they need `openapi` meta and an
   `.output()`, and `updateItemOptions` covers only `options`.
3. Optionally, containers: `POST /api/boards/{boardId}/sections`, and
   `PATCH`/`DELETE /api/boards/{boardId}/sections/{sectionId}`.
4. Optionally, make `PUT /content` authoritative for the placements of existing
   items and containers too — insert missing ones and delete omitted ones, or
   reject them with 400 — instead of ignoring them.

`boardRouter` is already registered whole
(`v2.17.1:packages/api/src/open-api.ts:21`), so meta and output are enough. There
are no blockers: release-widget tokens live in `widget_secret`, not in options
(item [15](#15-other-configuration-like-routers)), and view-level users can
already read options over tRPC and MCP (`board.ts:1253-1267`, `:2594-2633`).
Without `contentRevision` in the read, though, boards with decks stay
read-only over REST.

**The provider would add:**

* `homarr_board_content`: `board_id`; computed `layout_ids` (role → id);
  `sections` (`id` optional and computed, `kind`, `name` for a main-canvas root
  (tab), `title`, `css_classes`, `border_color`, `show_label`, `collapsible`,
  `show_open_all`, `scrollable`, `deck_json` for the container's `smart`
  options with semantic JSON equality, `placements`); `items` (`id`, `kind`,
  `options_json` with semantic JSON equality, `title`, `css_classes`,
  `border_color`, `integration_ids`, `placements`), where a placement is keyed
  by layout role or id and holds
  `{x, y, width, height, section_id | parent_section_id}`. Create and update
  `PUT` the full arrays with the `contentRevision` of the last read as
  `expectedRevision`, keeping the gutter roots from that read; a 409 means the
  board changed outside Terraform and is reported as such. Read is
  `GET /content`; delete `PUT`s only the root empty sections, keeping one
  main-canvas root, which 2.13.0 requires. Because of how `PUT` treats existing
  entries, the provider generates globally unique ids, sends a placement in
  every layout when it creates an item or container, and replaces an entry
  (new id) when its section `kind` or the set of layouts it is placed in
  changes. It matches entries by id, never by position. A `PUT` that still
  carries an out-of-bounds placement, for example one stored by the UI before
  2.9.0, fails with 400 and is reported as such.
* `homarr_board_item`: create with `POST /items` and position with the layout
  `PATCH`, read with the item `GET`, update options with the item `PATCH` and
  placement with the layout `PATCH`, delete with `DELETE`. Until `POST /items`
  takes a section, such a tile can live only in the first tab of the main
  canvas, outside any deck. It does not fight UI edits to other tiles. It would
  replace the `homarr_board_add_item` action.
* A `homarr_board_content` data source.

**Priority and effort:** high — the README's main limitation. M (the read alone
is S).

**Existing upstream work:**

* [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, not merged
  or released; head `4ad24b623` of 2026-11-25, last merged with `dev` before
  2.15.0; GitHub reports conflicts with `dev`) proposes points 1 and 2, except
  the optional placement on `POST /items`, with 4 of its 9 board operations
  (30 in all). On 2026-12-10 the maintainer asked to split it into three
  smaller PRs and to bring it up to date with `dev`; it was labelled
  `specced-out`, and `ready for test` on 2026-12-15. Decisions that matter to
  a REST client:
  * `board.getBoardContent`, `GET /api/boards/{id}/content`: view access behind
    login (`protectedProcedure`; an API key counts, but anonymous reads of
    public boards do not, unlike `getBoardByName`). Output `boardContentSchema`
    = `{id, name, layouts, sections, items}` as sketched above, without
    `contentRevision`: sections are `emptySectionSchema | containerSectionSchema`
    without `collapsed` and without the legacy transform (tab `name` and
    `autoExpand` included; deck `smart` options arrive with `dev`'s schema),
    items one flat `boardItemSchema`, layouts `boardLayoutFieldsSchema` with
    `role`. `name` and `layouts` are ignored by `PUT`, so GET→PUT changes
    nothing, unless a stored placement is out of bounds, which `PUT` rejects
    since 2.9.0, or the board has deck cards, which `PUT` refuses without
    `expectedRevision` since 2.17.0. It reuses `getFullBoardWithWhereAsync`, so
    skipped unparseable items and the missing order are as above (clients key
    by id); it skips the layout repair for a read-only API key. It leaves
    `PUT`'s placement handling unchanged.
  * `board.getItem`, `board.updateItem`, `board.deleteItem`:
    `GET` (view), `PATCH` and `DELETE` (modify)
    `/api/boards/{boardId}/items/{itemId}`; `deleteItem` is `dev`'s 2.14.0
    procedure with `openapi` meta added. An unknown item or one of another
    board answers 404 (`Item not found`; `Item not found on this board` from
    `DELETE`); `GET` and `PATCH` do so for an unparseable item too, while
    `DELETE` removes it. A caller who can view but not modify the board gets
    403 (item [16](#16-board-lifecycle-details)).
  * `updateItem` takes `{options?, advancedOptions?, integrationIds?}`
    (`updateBoardItemSchema`, at most 32 unique integration ids). Each supplied
    field replaces the stored value — `options` whole, unlike `dev`'s
    `updateItemOptions` and the tRPC-only `saveItemOptions`, which merge;
    `advancedOptions` whole, with omitted sub-fields reset to their defaults.
    Omitted fields are not written; kind and placements cannot change. It runs
    `saveBoard`'s checks (integration existence, use access and kind support,
    Custom Widget admin, timetable base URL only when `options` is sent) and
    returns the item read back.
  * `deleteItem` removes placements, integration links and widget secrets by
    cascade.
  * The item `PATCH` rewrites legacy `app` option keys to `openIn`, as 2.9.0
    does on `PUT /content` and `POST /items`; option values are still not
    validated (item [11](#11-app-tile-options)).

  Bringing it up to date means taking `dev`'s 2.17.0 `saveBoard` and
  `saveLayouts` and its deck-aware `deleteItem`, adding `contentRevision` to
  `getBoardContent`, and regenerating the OpenAPI document. Left open: point 3
  (section endpoints), explicit placement on `POST /items`, point 4, and MCP
  meta for `getBoardContent`, `getItem` and `updateItem` (MCP keeps
  `getBoardByName`, `getItems` and `updateItemOptions`).
* `origin/add-more-openapi` has an items router (`bd7a9fbd1` 2025-08-31,
  `56aae8885` 2025-12-10) with `GET /api/boards/{boardId}/items`,
  `POST /api/items` and `GET`/`PUT`/`DELETE /api/items/{id}`
  (`origin/add-more-openapi:packages/api/src/router/item/item-router.ts:66-366`),
  using per-kind option schemas from `@homarr/widgets`. Stale: last commit
  2025-12-19, 2,317 commits behind `v2.17.1`, never merged, predates the
  allow-list.
* Discussion: [#6435](https://github.com/homarr-labs/homarr/issues/6435).

## 2. Board layouts and column count

**Terraform users want** `homarr_board.column_count` changeable in place,
`left_gutter_column_count` and `right_gutter_column_count`, computed
`base_layout_id` and `mobile_layout_id`, import by bare id instead of
`<id>,<column_count>`, and optionally `homarr_board_layout` for custom
breakpoints.

**Homarr has today:**

* `createBoard`, `POST /api/boards` (`v2.17.1:packages/api/src/router/board.ts:686-771`),
  creates a 3-column Mobile layout at breakpoint 0 (`:739-748`) and a Base layout
  with the requested `columnCount` and no gutters at breakpoint 768 (`:749-758`).
  It returns `{boardId, name, layoutId}`, where `layoutId` is the **Base** layout
  (`:710`, `:770`) — the provider's `base_layout_id`. The Mobile id is never
  returned, and `boardCreateSchema` takes no gutter counts
  (`v2.17.1:packages/validation/src/board.ts:185-189`). `duplicateBoard` returns
  `{boardId}` only (`board.ts:792`, `:1095`).
* `saveLayouts`, `PUT /api/boards/{id}/layouts` (`board.ts:1328-1622`), demands
  the **complete** array — exactly one mobile (breakpoint 0) and one base layout,
  unique ids and breakpoints, 0–3 gutter columns per side that leave at least
  one column and none on mobile (`validation/board.ts:31`, `:95-146`). New
  layouts must use the `custom` role (`board.ts:1359-1361`); mobile and base
  cannot be removed (`:1362-1364`) and roles cannot change (`:1365-1372`); a
  custom layout left out of the array is deleted (`:1357`, `:1541-1543`). Every
  submitted layout row is rewritten, changed or not (`:1444`, `:1528-1540`), so,
  without `initialLayouts`, a `PUT` built from an older read undoes concurrent
  changes to other layouts. The output is the saved array sorted by breakpoint,
  with server ids for new custom layouts (`:1413`, `:1614-1620`).
* Since 2.17.0 (#7925) `saveLayouts` also takes optional `initialLayouts`, the
  array as the client loaded it, and `recoverLayoutIds`
  (`validation/board.ts:148-162`). With `initialLayouts`, `resolveBoardLayouts`
  (`board.ts:3283-3327`) merges three ways
  (`v2.17.1:packages/api/src/router/board/layouts-to-save.ts:3-31`): a layout the
  client left as loaded takes its stored value, layouts added elsewhere are
  kept, and a layout changed on both sides, or edited by the client and deleted
  on the server, answers 409 "Board changed since it was loaded. Reload the
  board before saving." (`board.ts:3278-3279`); a clashing breakpoint answers
  409 "Layout breakpoint already in use". A new layout's id is derived from the
  client's draft id (`<32 hex>-<cuid>`, `:3297-3305`), so a retry finds the
  layout an earlier lost response saved; `recoverLayoutIds` turns a draft that
  was not saved into a 409, and without `initialLayouts` it answers 400
  (`:3288`). Without `initialLayouts` the array replaces the stored one as
  before.
* Also since 2.17.0, every layouts write re-reads the board in a locked
  transaction (a row lock on PostgreSQL, an immediate transaction on SQLite) and
  answers the same 409 if the board changed after the request read it
  (`board.ts:3329-3381`); writes to one board are also serialized within a
  process (`:139-152`).
* `resetLayout`, `POST /api/boards/{boardId}/layouts/{layoutId}/reset`
  (`board.ts:1623-1714`).
* **No read.** `GET /api/boards` (`boardSummarySchema`,
  `validation/board.ts:197-213`) and `GET /api/boards/{id}/settings`
  (`validation/board.ts:90-93`) carry no layouts; only tRPC/MCP `getBoardByName`
  (`board.ts:1253-1267`) does. Since 2.17.0 a `PUT` whose `layouts` and
  `initialLayouts` hold the same invented Mobile and Base entries merges to the
  stored array, rewrites it unchanged and returns it, ids included — a read only
  through a write, with modify access and a writable API key, so unusable for
  refresh.

**Upstream must** do any one of these, in order of preference:

1. `GET /api/boards/{id}/layouts` with output
   `z.array(z.object({id, name, role, columnCount, leftGutterColumnCount, rightGutterColumnCount, breakpoint}))`,
   reusing `boardLayoutSchema` without its refines (or as part of item 1's read).
2. `PATCH /api/boards/{boardId}/layouts/{layoutId}` with
   `{name?, columnCount?, leftGutterColumnCount?, rightGutterColumnCount?, breakpoint?}`;
   the server rebuilds the full array and reuses the `saveLayouts` reprojection
   and snapshot check (`board.ts:1349-1621`), so clients never need ids of
   layouts they do not manage.
3. Minimal fix: add `mobileLayoutId` (or all `layouts`) to the outputs of
   `createBoard` and `duplicateBoard`. This helps only boards the provider
   created or copied, not imported ones.
4. Optionally, accept gutter counts in `boardCreateSchema`
   (`validation/board.ts:185-189`).

[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes all four; see
existing upstream work.

**The provider would add:** an updatable `column_count` (`GET` layouts, then the
base layout's `PATCH`; with only the full-array `PUT`, a read–modify–write);
optional gutter counts (0–3, sum below the column count, never on mobile), sent
at create where Homarr accepts them; computed `mobile_layout_id`;
`base_layout_id` and `mobile_layout_id` after import and on
`homarr_board_copy`; drift detection for all of these; import by bare id;
`column_count` in the `homarr_board` data source; optionally
`homarr_board_layout` for custom layouts. All of it is gated on a Homarr release
that ships the endpoints; older releases keep the `<id>,<column_count>` import
and the replacement on a `column_count` change. On 2.17.0 and later an in-place
`column_count` change is possible without new endpoints: learn the stored array
with the no-op `PUT` above, then `PUT` it with the Base column count changed and
the learned array as `initialLayouts`, so a concurrent UI edit answers 409
instead of being lost. 0.4.0 does not do this; drift detection and import still
need a read.

**Priority and effort:** high — today a `column_count` change destroys the
board and its content (0.4.0 still forces replacement). S.

**Existing upstream work:** [#7174](https://github.com/homarr-labs/homarr/pull/7174)
(open, not merged or released) covers 1–4. Decisions that matter to a REST
client:

* `board.getBoardLayouts`, `GET /api/boards/{id}/layouts`: the same access as
  the content read (item 1). It returns every layout through a new
  `boardLayoutFieldsSchema` — `boardLayoutSchema` without its refines — ordered
  by breakpoint, repairing a missing Mobile or Base layout first, as the
  full-board read does, except for a read-only API key. `GET
  /api/boards/{id}/content` (item 1) carries the same layouts.
* `board.updateLayout`, `PATCH /api/boards/{boardId}/layouts/{layoutId}`: modify
  access, the body above, role fixed; it returns the updated layout. The body of
  `saveLayouts` moves into a shared helper, `saveBoardLayoutsAsync`, which merges
  the `PATCH` into the same read it saves against, validates the merged array
  with `responsiveBoardLayoutsSchema` (400 "Input validation failed" with the
  broken rule in `issues`, where tRPC callers get the zod message; 404 for an
  unknown or foreign layout id) and reprojects items and
  sections as `saveLayouts` does. The helper writes only rows whose name, column
  count, gutters or breakpoint changed — for `PUT` too — so concurrent saves of
  different layouts no longer overwrite each other. The `PUT` and the `PATCH`
  are serialized per board within one process, with no row lock, so saves of
  the same layout through several instances sharing a database can still
  interleave.
* `createBoard` also returns `mobileLayoutId`; `layoutId` stays the Base layout.
  It accepts optional `leftGutterColumnCount` and `rightGutterColumnCount` (0–3)
  for the Base layout, answers 400 when they leave no column, and creates the
  side canvases.
* `duplicateBoard` returns `{boardId, baseLayoutId, mobileLayoutId}` (item 16);
  the keys differ from `createBoard`'s `layoutId`.

The PR predates 2.17.0: `saveBoardLayoutsAsync` moves a `saveLayouts` body that
2.17.0 rewrote (`initialLayouts`, the snapshot check, deck updates), so it
conflicts with `dev` and a rebase has to rebuild the helper on the new body.
For clients that send `initialLayouts`, 2.17.0 already gives the `PUT` the
protection the PR's changed-rows-only write was for.

It leaves open adding or removing a single custom layout. That still takes the
full-array `PUT`, which deletes every custom layout missing from the array;
since 2.17.0 `homarr_board_layout` would send `initialLayouts` so that layouts
added elsewhere survive, where before it would have needed a per-board lock in
the provider. Before #7174, #6546 added the layout write and reset and #6213 the
duplicate, both without a read; #7925 (2.17.0) added `initialLayouts`, also
without a read.

## 3. Board permissions

**Terraform users want** an authoritative `homarr_board_permissions` resource
(`user_permissions` = set of `{user_id, permission}`, `group_permissions` = set of
`{group_id, permission}`), optionally per-grant resources, and a data source that
includes inherited permissions.

**Homarr has today** (none of these has `openapi` meta or an output schema;
the procedures are unchanged since 2.9.1):

* `board.getBoardPermissions` (`v2.17.1:packages/api/src/router/board.ts:2323-2394`)
  needs **full** access (`:2324`) and returns
  `inherited: [{permission, group:{id,name}}]`,
  `users: [{user:{id,name,image,email}, permission}]` and
  `groups: [{group:{id,name}, permission}]`. `inherited` lists every group whose
  global permission is a `board-*-all` permission or implies one, `admin`
  included (`:2326-2342`; `v2.17.1:packages/definitions/src/permissions.ts:54-83`).
  The creator's implicit full access and a public board's view access are not
  rows, so neither is listed
  (`v2.17.1:packages/auth/permissions/board-permissions.ts:24-46`).
* `saveUserBoardPermissions` (`board.ts:2395-2433`) and
  `saveGroupBoardPermissions` (`:2434-2474`) take
  `{entityId, permissions:[{principalId, permission}]}`
  (`v2.17.1:packages/validation/src/permissions.ts:3-15`,
  `validation/board.ts:191`); each is an authoritative replace in a transaction.
  An unknown principal fails on the foreign key with a 500.
* Rows are keyed `(boardId, principal, permission)`
  (`v2.17.1:packages/db/schema/sqlite.ts:306-340`): a principal listed twice with
  the same permission fails on the primary key with a 500, and one listed with
  two permissions is stored as two rows. `GET /api/boards` shows only the
  caller's own rows (`board.ts:393-398`, `validation/board.ts:211-212`).
* A caller without full access gets 404 "Board not found", even one who can view
  the board (`v2.17.1:packages/api/src/router/board/board-access.ts:16-64`,
  `:84-89`).

**Upstream must:** add meta and an output schema for
`GET /api/boards/{id}/permissions`; add `PUT /api/boards/{entityId}/permissions/users`
and `PUT /api/boards/{entityId}/permissions/groups` with body
`{permissions:[{principalId, permission}]}` (the path parameter must equal an
input key, `t2o:generator/schema.mjs:9-16`, so keep `entityId` or rename the
field to `id`); optionally per-grant
`PUT`/`DELETE /api/boards/{boardId}/permissions/users/{userId}` and the same for
groups; validate principal ids and reject a principal listed twice before
writing. `open-api.ts` needs no change: the board router is allow-listed whole
(`v2.17.1:packages/api/src/open-api.ts:19-34`).
[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes all of this
except the per-grant endpoints; see existing upstream work.

**The provider would add:** `homarr_board_permissions` — create and update `PUT`
both lists, read is `GET` (the `PUT`s return no body), delete `PUT`s empty lists,
import by board id — with at most one permission per principal; a data source
that also returns `inherited`; per-grant resources if those endpoints land.

**Priority and effort:** high. S.

**Existing upstream work:** [#7174](https://github.com/homarr-labs/homarr/pull/7174)
(open, not merged or released) adds `openapi` meta (tag `boards`) and an explicit
output to the three procedures. Decisions that matter to a REST client:

* `GET /api/boards/{id}/permissions` (`board.getBoardPermissions`, full access)
  validates today's shape through a new `boardPermissionsSchema`; user `name`,
  `image` and `email` are nullable, and `inherited[].permission` can be any group
  permission key.
* `PUT /api/boards/{entityId}/permissions/users` and `…/groups` keep today's
  input, so the path parameter stays `entityId`. Each still replaces every
  explicit grant of its kind in one transaction and answers 200 with an empty
  body.
* After the full-access check and before writing, a principal listed twice
  answers 400 "Principal IDs must be unique" — even with different permissions,
  so a principal holds one permission — and an unknown id answers 404 "User not
  found" or "Group not found". Nothing is written, so existing grants stay; a
  caller without full access cannot probe ids.
* With the access change of item 16, a caller who can view the board but lacks
  full access gets 403 instead of 404.

It leaves open the per-grant endpoints and an unlocked existence check: a
principal deleted between the check and the insert still fails on the foreign
key with a 500.

## 4. Groups

**Terraform users want** `homarr_group` (`name`, `permissions`,
`home_board_id`, `mobile_home_board_id`, `position`), `homarr_group_members`
(authoritative) or `homarr_group_member`, `homarr_group_order`, and `homarr_group`
/ `homarr_groups` data sources, for example to look up `everyone`.

**Homarr has today:** `v2.17.1:packages/api/src/router/group.ts`, changed since
2.4.1 only by the escaped name check of 2.17.0 (#7921). It is not in the
allow-list (`v2.17.1:packages/api/src/open-api.ts:19-34`), so no group endpoint
exists over REST. Every procedure below except `selectable` needs admin; none has
`openapi` meta or `.output()`; all outputs are JSON-safe. The only group data
REST returns is one user's memberships, `homarrGroups[{id, name}]` from
`GET /api/users/{userId}/sign-in-information` (2.15.0; item 5).

| Procedure | Lines | Notes |
| --- | --- | --- |
| `getAll` | 24-46 | `members[{id,name,email,image}]`, no permissions |
| `getPaginated` | 48-82 | |
| `getById` | 83-131 | `id, name, ownerId, homeBoardId, mobileHomeBoardId, position`, `members[{id,name,email,image,provider}]`, `permissions[]`, `owner` or null |
| `selectable` | 133-159 | any user; `id`, `name` |
| `search` | 160-177 | |
| `createGroup` | 224-241 | position = max + 1, owner = caller; returns the id string (`group.ts:240`); name trimmed, 1-64 chars, not `everyone` (`v2.17.1:packages/validation/src/group.ts:8-17`) |
| `updateGroup` | 242-257 | name only |
| `savePartialSettings` | 258-271 | `{id, settings:{homeBoardId?, mobileHomeBoardId?}}` (`validation/group.ts:21-29`); `settings: {}` is a 500, drizzle's "No values to set" (`group.ts:264-270`); an unknown board is a foreign-key 500 (`v2.17.1:packages/db/schema/sqlite.ts:158-163`) |
| `savePositions` | 272-294 | `{positions: ids[]}`, position = index + 1 (`group.ts:276`); the list is not checked, so a partial list leaves duplicate positions and unknown ids are ignored (bug 8) |
| `savePermissions` | 295-338 | authoritative, deduplicated, stored without implied permissions (`group.ts:301-303`); keys in `v2.17.1:packages/definitions/src/permissions.ts:38-47` |
| `transferOwnership` | 339-352 | |
| `deleteGroup` | 353-361 | |
| `addMember` | 362-392 | 403 unless members and the user's provider are managed locally (`group.ts:368`, `:381-386`); re-adding a member is a primary-key 500 (`sqlite.ts:145-149`) |
| `removeMember` | 393-404 | checks only `canManageGroupMembersLocally` (`group.ts:399`); an unknown user or a non-member is a no-op, and an externally synchronised member can be removed until the next sign-in re-adds it |

Create and rename check the new name with an SQL `LIKE` (`group.ts:412-426`):
any existing name it matches answers 409. Since 2.17.0 (#7921) `_`, `%` and `\`
are escaped (`:407-410`, `:415`) and match literally; case handling is still the
database's `LIKE` (case-insensitive for ASCII on SQLite).

The reserved `everyone` group cannot be renamed, deleted, transferred or have its
members changed (`group.ts:428-437`); permissions and home boards are allowed.
It is seeded with a random id and position -1
(`v2.17.1:packages/db/migrations/seed.ts:268-284`), and every user is added to it
at sign-in (`v2.17.1:packages/auth/events.ts:47`, `:95-112`). The groups page
leaves it out of the order
(`v2.17.1:apps/nextjs/src/app/[locale]/manage/users/groups/page.tsx:24-25`, `:28`),
but `savePositions` accepts it. Its id differs per instance and no group
endpoint returns it; since 2.15.0 it appears in the `homarrGroups` of any user
who has signed in, which the provider's `homarr_user_sign_in` data source (0.4.0)
reports.

LDAP users, and OIDC users unless `AUTH_OIDC_GROUPS_LOCAL_MANAGEMENT` is set, have
their memberships re-synced by group name at every sign-in, `everyone` excepted
(`events.ts:33-46`, `:114-192`); since 2.5.0 (#7089) a single-string OIDC groups
claim is synced too (`events.ts:34-35`). `isGroupMembershipManagedLocally`
(`v2.17.1:packages/auth/providers/check-provider.ts:18-29`) encodes this rule.

Group `position` decides whose home board wins: `getHomeIdBoardAsync` takes the
user's lowest-position group other than `everyone`
(`v2.17.1:packages/api/src/router/board.ts:2813-2852`). Up to 2.16 it required
both the device's home board and `homeBoardId`; since 2.17.0 (#7908) it requires
only the device's (`:2835`), so on mobile a group with only a mobile home board
now counts. A group with only `homeBoardId` is still skipped on mobile, against
the order the function documents (`:2800-2812`), and the group `homeBoardId`
fallback (`:2841`) is still dead code (bug 7). Deleting a board clears group home
boards through `ON DELETE SET NULL` (`sqlite.ts:158-163`).

**Upstream must** register `groupRouter` in `open-api.ts` with tag `groups` and
add meta and output to:

* `GET /api/groups` → `[{id, name, position, homeBoardId, mobileHomeBoardId, ownerId, permissions[], memberIds[]}]`
* `GET /api/groups/{id}` → the `getById` shape, plus whether each membership is
  managed locally
* `POST /api/groups` with `{name}` → `{id}` (wrapping the returned string)
* `PATCH /api/groups/{id}` with `{name}`; `DELETE /api/groups/{id}`
* `PUT /api/groups/{groupId}/permissions` with `{permissions[]}` → echo
* `PATCH /api/groups/{id}/settings` with
  `{homeBoardId?: string|null, mobileHomeBoardId?: string|null}` — flatten the
  nested `settings` object, check that the boards exist and accept an empty body
* `PUT /api/groups/positions` with the **complete** `{positions[]}` (a partial
  list leaves duplicate positions), or `position` in the group `PATCH`
* `PUT /api/groups/{groupId}/members` with `{userIds[]}`, authoritative and
  refusing externally managed users, plus idempotent
  `POST`/`DELETE /api/groups/{groupId}/members/{userId}`

[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes all of these;
see existing upstream work.

**The provider would add:** `homarr_group` (create with `POST`, then `PUT`
permissions and `PATCH` settings; read with `GET /api/groups/{id}`; update in
place; delete; import by id; `position` and `owner_id` computed); attachable
`homarr_group_permissions` and `homarr_group_settings` that also work on
`everyone`, whose id differs per instance; `homarr_group_members` for locally
managed users, which reads `isMembershipManagedLocally` and keeps externally
synchronised members in every `PUT`, or per-user `homarr_group_member`;
`homarr_group_order`, which owns the order of every group except `everyone`;
`homarr_group` and `homarr_groups` data sources. A membership belongs either here
or in `homarr_user.group_ids` (item 5), not both. Until then, 0.4.0 offers only
the read-only `homarr_user_sign_in` data source, whose `groups` give one user's
group ids and names, `everyone` included once that user has signed in.

**Priority and effort:** high. M.

**Existing upstream work:** [#7174](https://github.com/homarr-labs/homarr/pull/7174)
(open, not merged or released, conflicting with `dev`) registers `groupRouter`
with tag `groups` and exposes 10 procedures plus a new `saveMembers` as 11
admin-only endpoints that meet every point above. Decisions that matter to a REST
client:

* `GET /api/groups` includes `everyone` and returns `permissions[]` and
  `members[{id, name, email, image}]` objects rather than `memberIds[]`.
* `GET /api/groups/{id}` returns the `getById` shape, with each member's
  `provider` and a new `isMembershipManagedLocally` flag.
* `POST /api/groups` returns `{id}` and `PATCH /api/groups/{id}/settings` takes the
  flat body; both change the tRPC contract.
* Settings answer 404 for an unknown board, treat an empty body as a no-op and are
  allowed on `everyone`; whether the group's members can view the board is not
  checked.
* `PUT /api/groups/positions` requires every group except `everyone` exactly once
  (400 for a duplicate or missing group, 404 for an unknown one, 403 for
  `everyone`), which fixes bug 8.
* `PUT /api/groups/{groupId}/permissions` returns the stored, deduplicated list as
  `{permissions}`.
* `PUT /api/groups/{groupId}/members` replaces members in one transaction and
  returns the stored `{userIds}`. It answers 404 for an unknown user and 403 for
  `everyone` or if it would add or remove an externally synchronised member, so
  those members must stay listed.
* `POST /api/groups/{groupId}/members/{userId}` is idempotent instead of a
  primary-key 500. `DELETE` now refuses externally managed (403) and unknown
  (404) users, so a stale synchronised membership can no longer be ended through
  the API.

Its branch predates 2.15.0: it still has the unescaped `LIKE` check and the
two-column home-board query that 2.17.0 changed (#7921, #7908), so a rebase has to
keep `dev`'s versions. It leaves open a per-group position (only the whole order
can be written), the unexposed `getPaginated`, `selectable`, `search` and
`transferOwnership` (the owner stays read-only), the case handling of the `LIKE`
name check and bug 7. On 2026-12-10 a maintainer asked for the PR to be split into
smaller PRs and brought up to date with `dev`; its 11 group endpoints and the
user-groups endpoint of item 5 form one natural part. `origin/add-more-openapi`
7ea71a57b (2025-08-31, meta for part of the router) is stale history that #7174
supersedes.

## 5. A user's group membership

**Terraform users want** `homarr_user.group_ids` readable and updatable in
place. Today it is create-only: adding or removing a group replaces the user, and
an imported user with `group_ids` configured plans a replacement.

**Homarr has today:**

* Membership is written only at creation: `POST /api/users` accepts `groupIds`
  (`v2.17.1:packages/validation/src/user.ts:89-91`) and inserts them unchecked,
  after the user and outside a transaction
  (`v2.17.1:packages/api/src/router/user.ts:224-232`), so a duplicate or unknown
  id fails with a 500 once the user exists
  (`v2.17.1:packages/db/schema/sqlite.ts:135-150`). Its output is `z.void()`
  (`user.ts:223`), so the new id is not returned either.
* Since 2.15.0 (#7420) membership can be read:
  `GET /api/users/{userId}/sign-in-information` (`user.ts:507-583`) returns
  `homarrGroups[{id, name}]`, the stored memberships sorted by name (`:581`),
  with `provider`, `email` and `subject`. It is allowed for the user itself or an
  admin (403 otherwise, `:534-539`) and is read-only. `everyone` and externally
  synchronised groups are included, so it also reveals the `everyone` id of any
  user who has signed in. `GET /api/users/{userId}` (`user.ts:428-506`, output
  `:430-452`) and `GET /api/users` (`:289-325`) still carry no memberships, and
  the group router is not allow-listed
  (`v2.17.1:packages/api/src/open-api.ts:19-34`; item 4).
* `everyone` membership is added at sign-in when missing
  (`v2.17.1:packages/auth/events.ts:47`, `:95-112`), not at API creation
  (`user.ts:1033-1044`). LDAP and non-local OIDC memberships are re-synced from
  the identity provider at every login (`events.ts:33-46`, `:114+`;
  `v2.17.1:packages/auth/providers/check-provider.ts:18-29`); since 2.5.0 (#7089)
  also when the OIDC groups claim is a single string (`events.ts:34-35`).

**Upstream must:** add `PUT /api/users/{userId}/groups` with `{groupIds}` —
admin only, authoritative, 403 when `!isGroupMembershipManagedLocally(provider)`,
`everyone` implicit — or use the member endpoints of item 4; return `{id}` from
`POST /api/users`; validate group ids before creating the user, and insert the
user and its memberships in one transaction. Reading is covered since 2.15.0 by
`sign-in-information`; `groupIds` in the `GET /api/users/{userId}` output would
save a second request per user but is no longer required.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes all of this;
see existing upstream work.

**The provider would add:** `homarr_user.group_ids` optional and computed,
updated in place with `PUT`, read back from `sign-in-information` (or `GET` user
once it has `groupIds`), ignoring `everyone` (whose id `sign-in-information`
already shows, and `GET /api/groups` of item 4 would list). `homarr_user` manages
only credentials users, whose memberships are always local
(`check-provider.ts:20-21`), so a 403 reaches it only when no enabled provider
allows local member management or for an LDAP or OIDC account imported by an
earlier provider version; it would be reported as an error. The id recovery after
create, the tainting after a failed create and the import caveat would go.
Provider 0.4.0 already reads memberships, through the `homarr_user_sign_in` data
source (`group_ids`, `groups`), but keeps `homarr_user.group_ids` create-only:
without a write endpoint, reading memberships back into the resource would turn
every change made elsewhere, including the `everyone` membership Homarr adds at
first sign-in, into a planned replacement of the user.

**Priority and effort:** high. S.

**Existing upstream work:** [#7174](https://github.com/homarr-labs/homarr/pull/7174)
(open, not merged or released, conflicting with `dev`) meets every point above.
Decisions that matter to a REST client:

* `GET /api/users/{userId}` gains `groupIds`, the stored memberships, so
  `everyone` is included once the user has signed in or was given it at creation.
  Access is unchanged (self or admin). Its branch predates 2.15.0, so this
  overlaps `dev`'s `sign-in-information`, which returns the same memberships
  with names.
* `PUT /api/users/{userId}/groups` (`user.setGroups`, admin) takes `{groupIds}`,
  replaces the memberships in one transaction and returns `{groupIds}` as stored
  afterwards. An existing `everyone` membership is kept and an `everyone` id in
  the body is ignored, so a client can send back what it read; a missing one is
  not added. Repeated ids are harmless.
* It answers 403 when no enabled provider allows local member management, or
  when the user is LDAP, or OIDC without `AUTH_OIDC_GROUPS_LOCAL_MANAGEMENT` —
  the checks of `group.addMember`
  (`v2.17.1:packages/api/src/router/group.ts:368`, `:381-386`) — and 404 for an
  unknown user or group; a rejected request changes nothing.
* `POST /api/users` returns `{id}`, de-duplicates `groupIds` and checks that they
  exist before writing (404, no user created), then inserts the user and its
  memberships in one transaction. It still accepts and stores an `everyone` id.
* `GET /api/users` gains `provider` but not `groupIds`; `GET /api/groups` (item 4)
  lists `everyone` with its id.

It leaves open a race: groups are checked before the transaction, so a group
deleted in between still fails on the foreign key. PR #7078 exposes groups only
to custom widgets.

## 6. Integrations

**Terraform users want** `homarr_integration` (`name`, `url`, `external_url`,
`kind` forcing replacement, sensitive `secrets`, `app_id`),
`homarr_integration_permissions` (users and groups with `use`, `interact` or
`full`), and `homarr_integration`, `homarr_integrations` and
`homarr_integration_kinds` data sources.

**Homarr has today:**

* **REST**, two procedures (`v2.17.1:packages/api/src/open-api.ts:30-33`), both
  requiring *full* access to the integration — `integration-full-all`, which
  admins have, or a per-integration `full` grant
  (`v2.17.1:packages/auth/permissions/integration-permissions.ts:14-29`):
  `POST /api/integrations/request`, a proxy
  (`v2.17.1:packages/api/src/router/integration/integration-request.ts:124-210`)
  that answers 403 without that access
  (`v2.17.1:packages/api/src/router/integration/integration-http.ts:49-54`,
  `:81-82`), and `GET /api/integrations/{id}/test-connection`
  (`v2.17.1:packages/api/src/router/integration/integration-test-stored-connection.ts:12-69`),
  which answers 404 as for a missing integration
  (`v2.17.1:packages/api/src/router/integration/integration-access.ts:90-99`)
  and which the provider exposes as `homarr_integration_connection`. A failed
  test is `{success: false, error}` with a category: `missingSecret`,
  `authorization`, `certificate`, `request`, `statusCode`, `parse`, `unknown`,
  since 2.12.0 `openmediavault` and `frigate`, and since 2.17.0
  `credentialVerificationUnavailable`, a llama.cpp key the server offers no way
  to verify (`integration-test-stored-connection.ts:27-44`). Since 2.11.0
  (#7297) the test is marked `readOnly: false` (`:14`), so a read-only API key
  gets 403 `This credential only permits read-only operations`
  (`v2.17.1:packages/api/src/trpc.ts:130-135`,
  `v2.17.1:packages/api/src/credential-access.ts:5-6`); provider 0.4.0 names
  that cause in its diagnostic.
* **tRPC only**
  (`v2.17.1:packages/api/src/router/integration/integration-router.ts`, no
  `openapi` meta):

| Procedure | Lines | Notes |
| --- | --- | --- |
| `getKinds` | 65-80 | public; `{kind, name, category, requiredSecrets: string[][]}`; no output schema |
| `all` | 81-91 | integrations the caller can use, as `{id, name, kind, url, permissions}` (`:826-852`) |
| `byId` | 157-228 | full access; `{id, name, kind, url, externalUrl, apiKeyRevision, secrets:[{kind, value, updatedAt}], app}`; `value` only for public kinds such as username (`:223`; `v2.17.1:packages/definitions/src/integration.ts:11-33`); `apiKeyRevision` only for a llama.cpp integration with a key (`:780-787`) |
| `create` | 229-307 | permission `integration-create`, plus `app-create` for a new app (`integration-router.ts:247-252`) |
| `update` | 308-454 | full access |
| `delete` | 455-482 | full access |
| `getIntegrationPermissions` | 483-554 | full access; `{inherited, users, groups}`, the same shape as for boards |
| `saveUserIntegrationPermissions` | 555-600 | authoritative `{entityId, permissions:[{principalId, permission}]}` (`v2.17.1:packages/validation/src/integration.ts:55`) |
| `saveGroupIntegrationPermissions` | 601-646 | as above |

* `create` (input `validation/integration.ts:16-37`: `name`, http(s)-only
  `url`, optional `externalUrl`, `kind`, `secrets[{kind,value}]`, a required
  but never read `attemptSearchEngineCreation`, optional `app` as `{id}` or a
  new app) always tests the connection first and on failure **returns**
  `{error}` with HTTP 200 (`integration-router.ts:270-275`); on success it
  returns `{integration:{id, name, kind, url}, appId}` (`:306`). A repeated
  secret kind is a 400 before the test (`Missing or invalid credentials for
  this integration`,
  `v2.17.1:packages/api/src/router/integration/integration-test-connection.ts:26-28`,
  `integration-router.ts:260-268`), since 2.17.0. Since 2.17.0 (#7814) its
  writes run as one transaction (`:277-301`,
  `v2.17.1:packages/db/write-plan.ts:13-50`), so an unknown app id still fails
  on the foreign key as 500 but leaves no partial row.
* `update` (input `validation/integration.ts:39-53`) takes a `url` **without**
  the http(s) restriction and accepts empty secret values; in
  `secrets[{kind, value|null}]`, `null` keeps the stored value and an **omitted
  kind is deleted** (`integration-router.ts:368-399`); `appId` is nullable and
  unchecked, and `kind` immutable. Since 2.12.0 (#7462) it tests the
  connection only with the stored secrets it keeps (`:340-342`), so removing a
  required secret is a 400. Since 2.7.0 (#7243) a changed URL gets no stored
  secrets (`isSameUrl` `:789-795`), so `null` keeps a value only while the URL
  is unchanged; otherwise the secret counts as missing, a 400 (`:343-351`). It
  returns `{error}` on a failed test (`:353-358`). Since 2.17.0 (#7814) it
  decrypts and compares a sent value with the stored one (`isSameSecret`
  `:902-908`, `:370`), so resending an unchanged value rewrites nothing and
  keeps that secret's `updatedAt` (`v2.17.1:packages/db/schema/sqlite.ts:217-219`);
  repeated kinds are a 400 as on create; and the writes run in one transaction
  that re-reads the integration and answers 409 `Integration changed during
  verification. Reload and retry.` if it changed meanwhile (`:401-426`). For a
  llama.cpp integration with a stored key (an optional key since 2.17.0),
  `expectedApiKeyRevision` must equal `byId`'s `apiKeyRevision`, else 409
  `The llama.cpp API key changed. Reload and retry.` (`:328-330`); it then
  returns `{apiKeyRevision, cacheRefreshFailed}` (`:448-453`), and nothing for
  other kinds.
* The permission saves replace all rows in a transaction, but an unknown user
  or group fails on the foreign key and a principal listed twice with the same
  level fails on the primary key, both as 500; listed with two different levels,
  it is stored twice (`sqlite.ts:233-267`; bug 16).
* Deleting a linked app sets `integration.app_id` to `NULL` on every driver
  since 2.16.0 (#7763,
  `v2.17.1:packages/db/migrations/sqlite/0056_fix_integration_app_on_delete.sql`);
  before, SQLite lacked the `ON DELETE set null` that the schema declares
  (`sqlite.ts:205`) and refused the delete (bug 15).

**Upstream must:**

1. Extend the `integration` sub-router in `open-api.ts:30-33` with meta and
   output for `GET /api/integrations/kinds`, `GET /api/integrations`,
   `GET /api/integrations/{id}` (non-public secret values stay `null`;
   `updatedAt` as an ISO string per secret; `externalUrl`; `apiKeyRevision`
   for llama.cpp), `POST /api/integrations` returning the new id and `appId`,
   `PUT /api/integrations/{id}` (with `externalUrl` and
   `expectedApiKeyRevision`), `DELETE /api/integrations/{id}`,
   `GET /api/integrations/{id}/permissions`, and
   `PUT /api/integrations/{entityId}/permissions/users` and `.../groups`.
2. Throw `TRPCError({code:"BAD_REQUEST", message:<category>})` instead of
   returning `{error}`, or declare a discriminated output, so REST callers see a
   non-2xx status.
3. Add `skipConnectionTest` (default `false`) to create and update:
   infrastructure as code provisions integrations before the target service is
   reachable.
4. Make `attemptSearchEngineCreation` optional, and apply the http(s) check to
   `update.url`.
5. Reject invalid input with a 4xx before writing — unknown app ids, repeated
   or unknown principals. (Repeated secret kinds are a 400 since 2.17.0, and
   since 2.12.0 an update is tested only with the secrets it keeps.)

Secret values stay write-only by design; the per-secret `updatedAt`, which
changes only when a value is sent, is the only way to detect drift.

**The provider would add:** `homarr_integration` — `name`, `url`,
`external_url` (optional; `null` clears it, omitting it keeps the stored
value), `kind` (replace), `app_id` (read back as `null` once the app is
deleted), `skip_connection_test`; a sensitive `secrets` map, or on Terraform
1.11+ a write-only `secrets_wo` with `secrets_wo_version`; computed
`public_secrets` and `secret_updated_at`; create with `POST`, read with `GET`,
update with `PUT` always sending **every** kind (`null` for unchanged while
`url` stays, the real values when `url` changes, so `updatedAt` moves only on
a real change) and, for llama.cpp, the `apiKeyRevision` last read as
`expectedApiKeyRevision`, delete; a failed connection test reported with its
category; plus `homarr_integration_permissions` (`inherited` read-only) and the
three data sources. The `integration_ids` of `homarr_board_add_item` could then
be looked up instead of copied from the UI's address bar.

**Priority and effort:** high. M.

**Existing upstream work:** released are the two REST helpers, #6874
(request proxy, 2026-09-21) and #7014 (stored connection test, 2026-10-03),
and, in tRPC only, #7296's `externalUrl` (2.11.0), #7462's test with the kept
secrets only (2.12.0) and #7814's transactional writes, repeated-kind check and
unchanged-value comparison (2.17.0).
[#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, not merged or
released, conflicting with `dev`) registers the whole `integrationRouter`,
whose procedures without `openapi` meta stay off REST, and meets points 1–5
except the llama.cpp revision:

* **Endpoints (1).** All nine, at the paths above, with output schemas.
  `GET /api/integrations/kinds` is public with optional `ApiKey`.
  `GET /api/integrations` lists only integrations the caller can use, with
  `hasUseAccess`, `hasInteractAccess` and `hasFullAccess` flags.
  `GET /api/integrations/{id}` needs full access (404 otherwise) and returns
  `externalUrl`, `value` only for public kinds, and `updatedAt` per secret.
  `POST` keeps the nested `{integration:{id, name, kind, url}, appId}`
  response, not a flat `{id, appId}`, because the UI completion modal and MCP
  read it; the provider takes `integration.id`. `PUT` documents the secret
  rules above (a value replaces, `null` keeps the stored value only while the
  URL is unchanged, an omitted stored kind is deleted; `kind` cannot change)
  and returns nothing. It decrypts and compares a sent value with the stored
  one (a324d2e21), as 2.17.0's tRPC update now does too. Create and update
  accept `externalUrl`, taken in with its merge of `dev`.
* **Failed tests (2).** create and update throw `BAD_REQUEST` whose message is
  the category (`authorization`, `certificate`, `request`, `statusCode`,
  `parse`, `unknown`, `openmediavault` or `frigate`). trpc-to-openapi spreads
  the tRPC error shape, including `data.error`
  (`v2.17.1:packages/api/src/trpc.ts:84-92`), into the REST body
  (`t2o:adapters/node-http/core.mjs:154-161`), so the detailed error is attached
  only when a new `isOpenApiRequest` context flag, set by the REST route, is
  absent: REST bodies carry only the category, as on `test-connection`, and the
  forms keep their detailed error card. The tRPC contract changes with it; the
  UI, MCP and assistant callers are updated.
* **`skipConnectionTest` (3)** skips only the network test: the secrets sent on
  create, or kept on update, must still cover one `requiredSecrets` option, else
  400 `No secret defined for this integration`.
* **Validation (4, 5).** `attemptSearchEngineCreation` is removed rather than
  made optional; zod strips the key when old callers still send it. update
  requires http(s) URLs and non-empty secret values, and tests with the kept
  secrets only, so removing a required secret is a 400; a changed URL reuses
  no stored secret, for the test and for the `skipConnectionTest` check alike.
  Repeated secret kinds return 400 and an unknown app 404 on create and
  update; a repeated principal returns 400 and an unknown user or group 404 on
  the permission saves, all before any write. Its update writes in one
  transaction and answers 409 if the integration changed after it was read.
* **Merging with `dev`.** The head, 4ad24b623 (2026-11-25), was last merged
  with `dev` before 2.15.0. For this item the merge has to keep 2.17.0's
  transactional create, add the llama.cpp `expectedApiKeyRevision` check to
  `PUT` and `apiKeyRevision` to `GET /api/integrations/{id}`, and regenerate
  the OpenAPI schema. On 2026-12-10 the maintainer asked for the PR to be
  split and brought up to date with `dev`; its nine integration endpoints are
  one of the three groups its operations fall into (with 9 board and 12 group
  and user endpoints).

Left open: the head's create still writes in separate statements without a
transaction, which a merge with 2.17.0 resolves; `requiredSecrets` lists only
the `secretKinds` options, not optional kinds such as OpenMediaVault's
`totpSecret` (2.12.0, `v2.17.1:packages/definitions/src/integration.ts:699`),
and secret kinds outside a kind's options are stored unchecked, so the provider
cannot validate `secrets` completely from `GET /api/integrations/kinds`. An
option may be empty: llama.cpp's `[[], ["apiKey"]]` (2.17.0, `:1125`) needs no
secret at all. Kinds and their options change between releases (`sportarr` and
`thingport` in 2.7.0, `homey` and `yuvomi` in 2.14.0, `pfsense` and `youtarr`
in 2.15.0, `dockhand` in 2.16.0, `freshrss` and `recasaos` in 2.17.0, 98 kinds
in all; Homebox also accepts `[["apiKey"]]` since 2.10.0, `:190`), so the
provider would read them from that endpoint rather than hard-code them.

#7296 (ajnart), released in 2.11.0, added a nullable `externalUrl` (trimmed, at
most 2048 characters, `""` stored as `null`; `validation/integration.ts:9-14`)
to integration create, update and `byId`, tRPC and MCP only; its migration
moved each Wazuh `wazuhDashboardUrl` secret into it and deleted the secret
(`v2.17.1:packages/db/migrations/custom/0007_wazuh_dashboard_url.ts`). It
reaches REST with #7174, whose head already carries it in create, update and
the `integrationDetailsSchema` output; the provider would then add the
optional `external_url` above.

## 7. Search engines

**Terraform users want** `homarr_search_engine` (`name`, `short`, `icon_url`,
`description`, `type` = `generic` or `fromIntegration`, `url_template`,
`integration_id`), the instance-wide default engine, and a
`homarr_search_engines` data source.

**Homarr has today:** `v2.17.1:packages/api/src/router/search-engine/search-engine-router.ts`,
unchanged since 2.9.1, no `openapi` meta: `getPaginated` (17-31),
`getSelectable` (32-45), `byId` (47-72, any signed-in user, discriminated by
`type`), `getDefaultSearchEngine` (73-135, silently clears a stale default by
writing settings, `:122-132`; since 2.7.0, #7243, `null` for an anonymous caller
unless the default is `generic`, `:117-120`), `catalog` (136-157), `search`
(158-178), `create` (179-193, `search-engine-create`, returns **void**,
lowercases `short` at `:186`), `update` (194-220, `search-engine-modify-all`,
`short` immutable per `v2.17.1:packages/validation/src/search-engine.ts:32-38`),
`delete` (221-232, `search-engine-full-all`; clears the users' defaults at
`search-engine-router.ts:225-230`, not the instance default).

* The inputs are `discriminatedUnion(...).and(object)`
  (`search-engine.ts:23-38`): not a `ZodObject`,
  and `convertIntersectionToZodObject`
  (`v2.17.1:packages/api/src/schema-merger.ts:4-21`) merges only two objects.
* For `fromIntegration`, `integrationId` is optional (`search-engine.ts:11-14`),
  yet `byId` asserts it is non-null (`search-engine-router.ts:59-65`).
* `short` is a unique column (`v2.17.1:packages/db/schema/sqlite.ts:593`), and
  `create` does not check it first, so a duplicate fails as a 500. Deleting an
  integration deletes its `fromIntegration` engines (`sqlite.ts:597`).
* The instance default is server-settings key `search`
  (`v2.17.1:packages/server-settings/src/index.ts:199-201`), written through the
  unvalidated generic branch of `saveSettings`
  (`v2.17.1:packages/api/src/router/serverSettings.ts:181-185`; item 10). The
  per-user default is already on REST (`PATCH /api/users/search-preferences`,
  `v2.17.1:packages/api/src/router/user.ts:836-856`, and
  `GET`/`PATCH /api/users/preferences`, `user.ts:408-427`, `:760-790`) and
  managed by the user resources.

**Upstream must:** flatten the input to
`z.object({name, short, iconUrl, description: nullable, type: z.enum(searchEngineTypes), urlTemplate?: nullable, integrationId?: nullable}).superRefine(...)`,
requiring `integrationId` for `fromIntegration`; register `searchEngineRouter`
with tag `search-engines`; add `GET /api/search-engines` →
`[{id, name, short, iconUrl, description, type, urlTemplate, integrationId}]`,
`GET /api/search-engines/{id}`, `POST /api/search-engines` → `{id}` (409 for a
duplicate `short`), `PATCH /api/search-engines/{id}` (renaming `short` with a
uniqueness check, or keeping it immutable), `DELETE /api/search-engines/{id}`,
and `GET`/`PATCH /api/settings/search` with `{defaultSearchEngineId: string|null}`,
checked for existence.

**The provider would add:** `homarr_search_engine` (`short` forces replacement
unless renaming is allowed, normalised to lowercase; read with `GET {id}`), a
`default_search_engine_id` on a server-settings resource (item 10), and a
`homarr_search_engines` data source.

**Priority and effort:** medium. S. **Existing upstream work:** none;
[#7174](https://github.com/homarr-labs/homarr/pull/7174) leaves search engines
out.

## 8. API keys

**Terraform users want** `homarr_api_key` (computed `id`, sensitive `key` as
`<id>.<token>`, owner `user_id`, `read_only`) to issue and rotate keys for other
tools, and a `homarr_api_keys` data source.

**Homarr has today:** `v2.17.1:packages/api/src/router/apiKeys.ts`, registered
for tRPC only (`v2.17.1:packages/api/src/root.ts:27`), with no `openapi` meta or
output schema:

* `getAll` (42-61, admin) returns every key, manual and OAuth, as `id`,
  `readOnly`, the OAuth columns and `user{id,name,image,email}`, never the hash.
* `create` (62-84, admin) takes only an optional `{readOnly?}`: the key always
  belongs to the caller, with no name and no expiry, and `{apiKey}` is returned
  once. Without input the key is read-write (`:79`).
* `delete` (85-96, admin, `{apiKeyId}`) deletes any key, OAuth keys included,
  and succeeds silently for an unknown id.
* Since 2.5.0 (#7146), MCP OAuth access tokens are rows of the same table, with
  `oauthClientId`, `oauthClientName`, `oauthRedirectUri` and `oauthIssuedAt`
  (`v2.17.1:packages/db/schema/sqlite.ts:38-51`), inserted by the token grant
  (`v2.17.1:apps/nextjs/src/app/api/mcp/oauth/_grant.ts:290-299`), read-only
  when the grant's scope is `mcp:tools:read` (`:294`); a manual key has
  `oauthClientId = null`. Any signed-in user can list and revoke their own
  OAuth keys with `getOwnOAuth` and `revokeOwnOAuth` (`apiKeys.ts:22-41`).
* The table has no name, expiry, or creation time for manual keys, and a user's
  keys are deleted with the user (`sqlite.ts:46-50`).
* A key authenticates as its owner, with all of the owner's permissions
  (`v2.17.1:packages/auth/api-key/get-api-key-session.ts:40-81`,
  `v2.17.1:packages/auth/callbacks.ts:23-36`), so every key `create` mints
  today is an admin's key.
* Since 2.11.0 (#7297), a key has a `readOnly` column (`sqlite.ts:41`,
  `false` for existing keys), and the UI defaults new keys to read-only
  (`v2.17.1:apps/nextjs/src/app/[locale]/manage/tools/api/components/api-keys.tsx:95`).
  A read-only key gets 403 "This credential only permits read-only operations"
  on every procedure that is not a query, and on a query marked
  `readOnly: false`, over REST, tRPC and MCP alike
  (`v2.17.1:packages/api/src/trpc.ts:130-135`,
  `v2.17.1:packages/api/src/credential-access.ts:5-6`). Since 2.11.0 (#7297), the REST
  route answers 401 `{"error":"UNAUTHORIZED"}` to an `ApiKey` header that
  matches no key before any procedure runs
  (`v2.17.1:apps/nextjs/src/app/api/[...trpc]/route.ts:37-39`).

**Upstream must** register `apiKeysRouter` with tag `api-keys` and add
`GET /api/api-keys` →
`[{id, userId, user{id,name}, readOnly, oauthClientId|null, oauthClientName|null, oauthIssuedAt|null}]`
(never the hash), `GET /api/api-keys/{id}` (404 when missing),
`POST /api/api-keys` with `{userId?, readOnly?, name?, expiresAt?}` →
`{id, apiKey}` (a `userId` other than the caller's needs admin; `name` and
`expiresAt` need a migration, and `expiresAt` a check in
`getSessionFromApiKeyAsync`), and `DELETE /api/api-keys/{id}`, answering 404 for
an unknown id. Returning the token once is acceptable, as for invites.

**The provider would add:** `homarr_api_key` — create keeps the key in state,
read with `GET` (the key stays from state and is `null` after import), every
attribute, `read_only` included, forces replacement, delete; it would refuse to
delete the key the provider itself authenticates with, as it already refuses
for that key's user — and a `homarr_api_keys` data source that separates manual
keys from OAuth keys by `oauthClientId`. Since 0.4.0 the provider already says
so when Homarr refuses a write because its own key is read-only; resources need
a key that is not.

**Priority and effort:** medium. S, or M with name and expiry.

**Existing upstream work:** none for the REST surface.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) does not touch API keys.
#7297 (ajnart), released in 2.11.0, added read-only keys to the tRPC `create`
and the UI only, as described above.

## 9. Media and icons

**Terraform users want** `homarr_media` to upload a local file and get
`/api/user-medias/{id}` back for app and board icons, and a `homarr_icon` data
source to find an icon URL by name for `homarr_app.icon_url`.

**Homarr has today:**

* `v2.17.1:packages/api/src/router/medias/media-router.ts`, registered for tRPC
  only (`v2.17.1:packages/api/src/root.ts:28`), with no `openapi` meta:
  `getPaginated` (20-59) takes an intersection `paginatedSchema.and(...)` and
  lists the caller's own media unless the caller has `media-view-all` and sets
  `includeFromAllUsers` (`media-router.ts:27`); `uploadMedia` (60-109,
  `media-upload`) takes **multipart** `zod-form-data`
  (`v2.17.1:packages/validation/src/media.ts:6-87`: png, jpeg, webp, gif or svg,
  and since 2.9.0, #7299, mp4 or webm, up to 32 MiB; every type but svg is
  checked against the file's leading bytes), returns `[{id, url}]` (`ids[]`
  before 2.9.0), and registers each image, not video, as a local icon with an
  md5 checksum (`media-router.ts:83-106`;
  `v2.17.1:packages/icons/src/repositories/local.icon-repository.ts:17-35`);
  `deleteMedia` (110-136) needs the creator or `media-full-all`, answers
  NOT_FOUND for an unknown id and also removes the icon row.
* No read of one media's metadata. The Next.js route `GET /api/user-medias/{id}`,
  outside the OpenAPI document, serves only the bytes, with a SHA-256 `ETag` of
  what it serves; SVGs are sanitised first
  (`v2.17.1:apps/nextjs/src/app/api/user-medias/[id]/route.ts:96-155`, `:114-126`).
  Since 2.9.0 it also answers `HEAD` and byte ranges, and accepts a `.mp4` or
  `.webm` suffix on the id (`:50-68`, `:82-94`, `:98`).
* `icons.findIcons` (`v2.17.1:packages/api/src/router/icons.ts:9-20`) is public,
  with MCP meta only and no output schema; since 2.16.0 (#7702) the search lives
  in `v2.17.1:packages/icons/src/icon-catalog.ts:122-159`, with the external
  repositories cached. It lists the local repository first, prefers SVGs
  (`icon-catalog.ts:59-67`, `:105-119`) and returns
  `{icons: [{id, slug, icons[{id, name, url}]}], countIcons}`. Since 2.17.0
  (#7934) local icons are limited to what the caller may see: none without a
  session, the caller's own uploads, or all of them with `media-view-all`
  (`v2.17.1:packages/api/src/router/medias/local-icon-access.ts`,
  `icon-catalog.ts:31-46`). Its input is already flat (`searchText?`,
  `limitPerGroup` 1–500, default 12;
  `v2.17.1:packages/validation/src/icons.ts:3-6`).
* Also tRPC-only: `icons.detectFavicon` (2.7.0, #6562, MCP meta;
  `icons.ts:21-36`) returns `{url}` for a website, and `app.detectMetadata`
  (2.9.0, no meta; `v2.17.1:packages/api/src/router/app.ts:236-252`) returns
  `{name, iconUrl}`, preferring a curated icon over the site's own favicon since
  2.11.0 (#7392); both need `app-create`. `detectFavicon` is a query marked
  `readOnly: false` (2.11.0, #7297), so a read-only key is refused.

**Upstream must:** add `POST /api/medias` with JSON
`{name, contentType, contentBase64}` → `{id, url, md5}` (no multipart, point 6
of section 0), keeping the type and size checks; `GET /api/medias/{id}` →
`{id, name, contentType, size, createdAt, creatorId, md5}`; `GET /api/medias`
with flat query fields `search`, `includeFromAllUsers`, `page` and `pageSize`
instead of the intersection; `DELETE /api/medias/{id}`; `GET /api/icons` with
`searchText` and `limitPerGroup` and an output schema, keeping the local-icon
visibility of `findIcons`; and register `mediaRouter` and `iconsRouter` in
`open-api.ts`.

**The provider would add:** `homarr_media` (`source` or `content_base64`;
`content_md5` forces replacement; computed `url`; read with `GET {id}`, delete
with `DELETE`) and a `homarr_icon` data source (name → url, preferring SVG as
`findIcons` already does; local icons only those the API key's user may see),
optionally fed by `detectFavicon` if it gains `openapi` meta.

**Priority and effort:** medium for the icon lookup, low for uploads. M.

**Existing upstream work:** none; #7702 (2.16.0), which builds on PR #7109, is
search performance only, #7934 (2.17.0) only limits which local icons a search
returns, and [#7174](https://github.com/homarr-labs/homarr/pull/7174) does not
touch media or icons.

## 10. Other server settings

**Terraform users want** a `homarr_server_settings` singleton with `analytics`,
`crawling_and_indexing`, `user`, `appearance`, `branding`, `culture`, `search`
and `whats_new` blocks, or one resource per key.

**Homarr has today:** keys and defaults in
`v2.17.1:packages/server-settings/src/index.ts:7-17`, `:171-206`; the router is
`v2.17.1:packages/api/src/router/serverSettings.ts`.

| Key | Fields | Written today |
| --- | --- | --- |
| `analytics` | `enableGeneral`; `instanceId` and `lastSuccessfulSnapshotAt` are server-managed | strict schema (`serverSettings.ts:32`, `:176-180`) |
| `crawlingAndIndexing` | `noIndex`, `noFollow`, `noTranslate`, `noSiteLinksSearchBox` | **unvalidated** merge (`serverSettings.ts:181-185`) |
| `board` | `homeBoardId`, `mobileHomeBoardId`, `enableStatusByDefault`, `forceDisableStatus` | **already REST**, `GET`/`PATCH /api/settings/board` (`:97-142`), managed by `homarr_server_board_settings`; since 2.5.0 (#7146) `saveSettings` sends this key through the same check (`:152-155`) |
| `user` | `enableGravatar` | unvalidated |
| `appearance` | `defaultColorScheme` (`auto`, `light`, `dark`) | unvalidated |
| `branding` | `themeId` (a built-in preset or `custom`), `customTheme` (preset, Mantine theme, light and dark palettes, `customCss`), `appName`, `greeting`, `logoImageUrl`, `faviconImageUrl`, `signInBackgroundImageUrl`, `signInBackgroundOverlay`, `showSignInMarquee` (2.10.0, #7381, default `true`), `authBranding{…}`. Since 2.13.0 (#7468) the instance theme replaces `primaryColor`, `secondaryColor`, `lockPrimaryColor`, `defaultRadius` and `customCss`, which are folded into `customTheme` when read (`index.ts:86-169`) | validated (`index.ts:45-56`; `serverSettings.ts:156-175`; `custom` needs a saved `customTheme`, `:170-172`); also written by the tRPC/MCP `theme.update` (admin; `v2.17.1:packages/api/src/router/theme.ts:73-119`) |
| `culture` | `defaultLocale` | unvalidated; an unsupported locale is stored, and routing falls back to `en` (`v2.17.1:apps/nextjs/src/proxy.ts:62-67`) |
| `search` | `defaultSearchEngineId` | unvalidated; a deleted engine stays until the next default lookup clears it (item 7) |
| `whatsNew` | `enabled`; `lastSeenVersion` is server-managed (2.13.0, #7538) | unvalidated |

Over tRPC: `serverSettings.getAll` (`serverSettings.ts:86-88`, admin),
`saveSettings` (`:143-186`, admin, `{settingsKey, value: record}`, merging any
field of any type into the six unvalidated keys), `getCulture` (`:83-85`,
public) and `getBranding` (`:89-96`, public, MCP meta). The instance theme is
also read and written by `theme.get`, `theme.update` and `theme.getControls`
(admin, MCP meta, no `openapi` meta).

Since 2.5.0 (#7146), `PATCH /api/settings/board` validates the merged result
rather than the input (`saveBoardSettingsAsync`, `:42-80`): both stored home
boards must be public. Onboarding writes its board, private when onboarding
creates it, into both slots
(`v2.17.1:packages/api/src/router/onboard/onboard-router.ts:437`, `:1084-1088`),
and `deleteBoard` leaves the slots as they are
(`v2.17.1:packages/api/src/router/board.ts:1160-1183`), so either one makes every
later change fail with 400, from REST and from the UI; see item 16. The board
input is not strict: unknown keys are dropped without an error
(`serverSettings.ts:24-31`).

[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes, for the
`board` key only, that `saveBoardSettingsAsync` checks only the home board ids
that change. The input, output and status codes of `PATCH /api/settings/board`
stay; the 400 "must reference public boards" then concerns changed ids only.
The clean-up of the slots on board delete and the onboarding change it also
proposed were dropped in 470f24583, so a deleted or private board can still
stay in a slot; it then just no longer blocks other changes.

**Upstream must** copy the `/api/settings/board` pattern for each key, with a
partial, strict input and a full output: `GET`/`PATCH /api/settings/analytics`
(only `enableGeneral` writable), `.../crawling-and-indexing`, `.../user`,
`.../appearance` (`defaultColorScheme` as an enum), `.../branding` (`themeId`
as an enum, `customTheme` with the schema `theme.update` already uses),
`.../culture` (`defaultLocale` as an enum of supported languages), `.../search`
(engine checked for existence, and cleared when the engine is deleted) and
`.../whats-new` (only `enabled` writable). Fix `saveSettings`, which persists
any field with any type for the unvalidated keys. `serverSettingsRouter` is
already registered (`v2.17.1:packages/api/src/open-api.ts:24`), so meta and
output are enough.

**The provider would add:** `homarr_server_settings` with optional nested blocks,
`null` meaning unmanaged as in `homarr_server_board_settings`, each key read with
its `GET`; delete forgets the resource or optionally resets defaults. Or one
resource per key (`homarr_server_branding`, …), plus matching data sources. The
branding block would take `theme_id` and the custom theme as a JSON document,
which also sets the colours and radius that `homarr_board_settings` inherits
with `""` since 0.4.0. With #7174, `homarr_server_board_settings` would no
longer need both home boards managed together on the Homarr releases that carry
it.

**Priority and effort:** medium (branding is the most requested). M.

**Existing upstream work:** `origin/feat/trpc-board-openapi`, merged as #6213,
set up the board-settings pattern only.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, not merged or
released) changes only the home-board check of the `board` key, as above.
Every other key is left as it is; the 2.13.0 theme router (#7468) added tRPC and
MCP access to the theme, not REST.

## 11. App tile options

**Terraform users want**, per tile of kind `app`: `app_id`, `open_in`,
`show_title`, `description_display_mode`, `layout`, `ping_enabled`, the tile's
`docker_container` override and the placement.

**Homarr has today:** these are options of the `app` widget item
(`v2.17.1:packages/widgets/src/app/index.ts:21-121`), not fields of the app,
whose table holds only `id, name, description, iconUrl, href, pingUrl` and,
since 2.15.0, `dockerContainer`
(`v2.17.1:packages/db/schema/sqlite.ts:462-470`): `appId` (default `""`,
`v2.17.1:packages/widgets/src/options.ts:323-327`); `dockerContainer` (since
2.12.0, #7428: `null` by default, else the picker's `{value, label}` with
`value` = `name@endpointId`, `index.ts:25-28`; it overrides the app's own link,
item [14](#14-docker-and-kubernetes),
`v2.17.1:packages/widgets/src/app/component.tsx:94`); `openIn` (`currentTab`,
`newTab` or `newWindow`, default `newTab`, `index.ts:29-47`; the boolean
`openInNewTab`, default `true`, until 2.8.x); `showTitle` (default `true`);
`descriptionDisplayMode` (`normal`, `tooltip` or `hidden`, default `hidden`);
`layout` (`column`, `column-reverse`, `row` or `row-reverse`, default `column`);
`pingEnabled` (default: the server's `enableStatusByDefault`, hidden when
`forceDisableStatus` is set, `index.ts:111-118`). They are written through
`POST /api/boards/items` or `PUT /content` and never read over REST. The server
stores them as submitted, checking neither values nor that the app exists; it
validates only the integrations of a widget
(`v2.17.1:packages/api/src/router/board.ts:197-252`). The one exception, since
2.9.0 (#7196), is `normalizeAppWidgetOptions`
(`v2.17.1:packages/validation/src/app-model.ts:1-11`), which both endpoints run
on `app` items (`board.ts:1869`, `:2498`): unless `openIn` is set, it replaces
`openInNewWindow: true` with `openIn: "newWindow"`, `openInNewTab: false` with
`"currentTab"` and any other legacy key with `"newTab"`; a custom migration
rewrites stored tiles once at start-up
(`v2.17.1:packages/db/migrations/custom/0006_app_widget_open_in.ts:9-33`), and
the renderer does the same. Defaults are filled in only when the UI renders a
tile (`v2.17.1:packages/widgets/src/manifest.ts:149-166`, called from
`v2.17.1:apps/nextjs/src/components/board/items/item-content.tsx:221`, `:526`).
Stored options are therefore often partial: the board's "Add app" action stores
`{appId}`
(`v2.17.1:apps/nextjs/src/components/board/use-board-add-actions.ts:32`),
onboarding `{appId, openIn, showTitle}`
(`v2.17.1:packages/api/src/router/onboard/onboard-router.ts:919`), and the demo
board and widget placement the same, with or without `pingEnabled: false`
(`v2.17.1:packages/db/migrations/demo-board/widgets.ts:326`,
`v2.17.1:packages/db/queries/widget-placement.ts:148`); only the in-place
editor's "create app" stores every default
(`v2.17.1:apps/nextjs/src/components/board/in-place-editor/create-app.tsx:45`).
A tile without `pingEnabled` follows later changes to `enableStatusByDefault`.
The tRPC-only `widget.options.saveItemOptions` merges options, also unvalidated
and without the `openIn` rewrite
(`v2.17.1:packages/api/src/router/widgets/options.ts:81-156`); the tRPC/MCP
`board.updateItemOptions` (since 2.14.0, `board.ts:2634-2670`) merges them the
same way but runs the rewrite.

**Upstream must** do nothing beyond item [1](#1-board-content-sections-tiles-options).
Recommended: validate options server-side against the widget definition and
return them with defaults filled in, so REST round-trips are stable. The
definitions cannot simply be imported by `@homarr/api`: `@homarr/widgets`
depends on it (`v2.17.1:packages/widgets/package.json:52`) and they sit next to
React code. `origin/add-more-openapi:packages/api/src/router/item/item-router.ts:17-38`
imported them by relative path, with `enableStatusByDefault: true` hard-coded,
and filled defaults with `reduceWidgetOptionsWithDefaultValues` (`:105`,
`:145`).

**The provider would add** `homarr_app_tile`, a typed wrapper over
`homarr_board_item` with `kind = "app"`, `app_id` required, `open_in` a string
enum, an optional `docker_container` override (the app's own link is
`homarr_app.docker_container` since 0.4.0), and the other options optional and
computed: as long as the server does not fill defaults, the provider sends every
option it manages and expects partial options back from tiles written
elsewhere.

**Priority and effort:** medium. S on top of item 1.

**Existing upstream work:** #7196 (released in 2.9.0) added `openIn` and the
legacy-key rewrite above; #7428 (released in 2.12.0) added the tile's
`dockerContainer`. [#7174](https://github.com/homarr-labs/homarr/pull/7174)
(open, not merged or released) runs the same rewrite on its item `PATCH` when
`options` is sent, so every REST write stores `openIn`. It no longer validates
options or fills in defaults: the maintainer removed that part, with its
`pingEnabled` default from `enableStatusByDefault`, in 470f24583. The
recommended validation is therefore not proposed anywhere.

## 12. Clearing a user's email

**Terraform users want** `homarr_user.email = null` to clear the email in place.
Setting and changing it in place already works in 0.4.0; removing it replaces the
user.

**Homarr has today:** `editProfile`, `PUT /api/users/profile`
(`v2.17.1:packages/api/src/router/user.ts:584-644`), rejects non-credentials users
(`:619-624`) and computes `emailDirty = input.email && user.email !== input.email`
(`:635-643`), so `null` — and `""`, which `nullableEmailSchema` turns into `null`
(`v2.17.1:packages/validation/src/email.ts:7-11`,
`v2.17.1:packages/validation/src/user.ts:126-130`) — never clears the email, and
the call still succeeds. `changePassword` (`user.ts:678-759`) also rejects
non-credentials users (`:725-730`); `setProfileImage` (`:234-288`) does not. The
identity provider overwrites some fields at sign-in: OIDC the name and, unless an
uploaded data URL is stored, the picture (`v2.17.1:packages/auth/events.ts:58-83`),
LDAP the name (`:49-56`).

**Upstream must** treat `undefined` as keep and `null` as clear in
`editProfile`:

```ts
const emailChanged = input.email !== undefined && input.email !== user.email;
// ...
email: emailChanged ? input.email : undefined,
emailVerified: emailChanged ? null : undefined,
```

External accounts need nothing: their name, email and password belong to the
identity provider by design. Optionally add `provider` to the `GET /api/users`
output (`user.ts:292-301`), which would save the provider one
`GET /api/users/selectable` call per auth provider in the `homarr_user` and
`homarr_users` data sources. `GET /api/users/{userId}` and, since 2.15.0,
`GET /api/users/{userId}/sign-in-information` (`user.ts:507-583`) report it,
but only one user per call.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes both; see
existing upstream work.

**The provider would add:** removing `email` would send `email: null` and update
in place instead of replacing the user, gated on the Homarr version; the user
data sources would read `provider` from `GET /api/users`.

**Priority and effort:** low. S.

**Existing upstream work:** [#7174](https://github.com/homarr-labs/homarr/pull/7174)
(open, not merged or released) makes exactly this change to `editProfile`: an
omitted `email` is kept, `null` or `""` clears it, a different address replaces
it, and both reset `emailVerified`; the same address changes nothing. Input
schema, access rules and status codes stay, and the endpoint description now
documents omitted versus `null`, which the schema cannot express. A client that
sent `null` or `""` to mean "keep" would now clear the email; 0.4.0 omits a null
email and rejects `""` in configuration, so it is unaffected. The PR also adds
`provider` to `GET /api/users`. Nothing is left open but the release.

## 13. Certificates: delete, list, trusted hostnames

**Terraform users want** a `homarr_root_certificate` resource with a real
delete, a `homarr_root_certificates` list data source, and
`homarr_trusted_hostname` (hostname + PEM → thumbprint).

**Homarr has today:** `v2.17.1:packages/api/src/router/certificates/certificate-router.ts`,
admin only, unchanged since 2.9.1.

* **REST:** `GET /api/certificates/{fileName}` (`certificate-router.ts:38-53`)
  returns metadata or `null` — the provider's `homarr_root_certificate` data
  source — and answers 400 for a file that is not a single self-signed root CA
  (`v2.17.1:packages/core/src/infrastructure/certificates/files/root-certificate.ts:29-53`,
  `:110-117`). `POST /api/certificates/root` (`certificate-router.ts:55-80`) is an
  idempotent ensure that answers CONFLICT when different bytes exist
  (`root-certificate.ts:129-135`).
* **tRPC only** (`certificate-router.ts`): `addCertificate` (`:85-116`,
  multipart, any certificate); `trustHostnameMismatch` (`:117-150`,
  `{hostname, certificate}`, stores the `fingerprint256` thumbprint);
  `removeTrustedHostname` (`:151-173`, `{hostname, thumbprint}`);
  `removeCertificate` (`:174-195`, `{fileName}`, also deletes the certificate's
  hostnames).
* **Not REST-ready as they are.** `trustHostnameMismatch` inserts without a
  conflict check (`certificate-router.ts:138-142`), so repeating it fails on the
  `(hostname, thumbprint)` primary key of `trusted_certificate_hostname` with a
  500 (`v2.17.1:packages/core/src/infrastructure/certificates/hostnames/db/sqlite.ts:3-15`).
  `removeCertificate` on a missing file throws a plain `Error`, also a 500
  (`v2.17.1:packages/core/src/infrastructure/certificates/files/index.ts:45-48`).
  `addCertificate` overwrites a file of the same name (`files/index.ts:73`), so
  the UI can replace what the create-only REST call refuses to.
* **No list procedure at all.** The UI pages call core helpers directly
  (`v2.17.1:apps/nextjs/src/app/[locale]/manage/tools/certificates/page.tsx:32`,
  `.../certificates/hostnames/page.tsx:35`; `files/index.ts:12-32`;
  `v2.17.1:packages/core/src/infrastructure/certificates/hostnames/index.ts:8-10`).
  The folder can also hold chains and leaf certificates added through the UI,
  which the metadata read rejects (`root-certificate.ts:41-53`).

**Upstream must** extend `v2.17.1:packages/api/src/open-api.ts:26-29` with
`DELETE /api/certificates/{fileName}` → `{deleted}` (no 500 for a missing file),
`GET /api/certificates` → `rootCertificateMetadataSchema[]`
(`v2.17.1:packages/validation/src/certificates.ts:12-19`) that skips or flags
files that are not a single root CA instead of failing,
`GET /api/certificates/hostnames` → `[{hostname, thumbprint}]`,
`POST /api/certificates/hostnames` with `{hostname, certificate}` →
`{hostname, thumbprint}` (idempotent), and `DELETE /api/certificates/hostnames`
with `{hostname, thumbprint}` in the query, because the thumbprint contains
colons. Policy blocker: #7033 shipped the REST surface as create-only, and the
API documentation promises CONFLICT "without replacement"
(`v2.17.1:apps/docs/docs/management/api/index.mdx:87-88`); a REST delete needs a
maintainer decision.

**The provider would add:** a `homarr_root_certificate` resource (`POST`, `GET`,
real `DELETE`; the content forces replacement), `homarr_trusted_hostname`
(create `POST`, read from the list, delete `DELETE`), and list data sources for
both.

**Priority and effort:** medium. S.

**Existing upstream work:** #7033 (a17845aa1, 2026-10-05, released in 2.2.0),
create-only. [#7174](https://github.com/homarr-labs/homarr/pull/7174) leaves the
`certificates` block of `open-api.ts` as it is.

## 14. Docker and Kubernetes

**Terraform users want** the link between an app and its Docker container;
nothing else here is declarative.

**Homarr has today:** `v2.17.1:packages/api/src/router/docker/docker-router.ts:40-275`,
admin only, MCP meta only, and unavailable unless `ENABLE_DOCKER` (default
`true`) is set (`v2.17.1:packages/api/src/middlewares/docker.ts:7-17`):
`reconcileServices` 41-51, `getServiceHealth` 52-62, `refreshInventory` 63-77,
`getContainers` 78-120, `getEndpoints` 121-130,
`startAll`/`stopAll`/`restartAll`/`removeAll` 131-187, `logs` 188-218 and
`subscribeLogs` 219-274. Docker endpoints come from environment variables —
`DOCKER_ENDPOINTS` (JSON descriptors), else `DOCKER_SOCKET_PATHS` and
`DOCKER_HOSTNAMES`/`DOCKER_PORTS`, else `/var/run/docker.sock`
(`v2.17.1:packages/docker/src/singleton.ts:52-100`,
`v2.17.1:packages/docker/src/env.ts:7-15`) — not from the database. Since
2.15.0 (#7498) an app carries an optional Docker container link,
`dockerContainer` = `name@endpointId`
(`v2.17.1:packages/validation/src/app.ts:24-34`), on `POST /api/apps`,
`PATCH /api/apps/{id}` and the app reads
(`v2.17.1:packages/api/src/router/app.ts:220`, `:308-316`). Setting, changing or
clearing it requires admin (FORBIDDEN), setting it requires Docker to be enabled
(NOT_FOUND) and the container to exist at write time (BAD_REQUEST)
(`v2.17.1:packages/api/src/router/app/docker-container-link.ts:9-24`); an
omitted value on `PATCH` keeps the link, and reads mask it to `null` for
non-admins (`app.ts:384-386`), so a non-admin that echoes that `null` back gets
FORBIDDEN. A tile's own `dockerContainer` option overrides the link (item
[11](#11-app-tile-options)). The Kubernetes router
(`v2.17.1:packages/api/src/router/kubernetes/router/kubernetes-router.ts:5-16`)
offers read-only cluster views: every procedure is an admin query (for example
`kubernetes/router/pods.ts:15-27`), unavailable unless `ENABLE_KUBERNETES` is
set (`v2.17.1:packages/api/src/middlewares/kubernetes.ts:7-17`), with the cluster
taken from `KUBECONFIG` or the in-cluster service account
(`kubernetes/kubernetes-client.ts:164-172`).

**Upstream must** do nothing. An optional read-only `GET /api/docker/endpoints`
(`getEndpoints` with an output schema) would allow a data source, and let the
provider check a container link at plan time; container actions are imperative.

**The provider would add** nothing more: 0.4.0 already manages the app's link as
`homarr_app.docker_container` (Homarr 2.15.0, admin key; `""` removes it, and an
unset attribute keeps a link made in the UI). Configure endpoints and cluster
access in the deployment, for example with the docker or helm provider.

**Priority and effort:** low. Nothing to build.

**Existing upstream work:** #7498 (released in 2.15.0) added the app's container
link over REST; #7428 (released in 2.12.0) the tile option.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) does not touch either
router or the app link; its base predates 2.15.0.

## 15. Other configuration-like routers

All low or medium priority.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) touches only the users
point at the end; the rest has no upstream work.

* **Cron jobs** (medium, S). `v2.17.1:packages/api/src/router/cron-jobs.ts:17-83`,
  admin, no `openapi` meta: `triggerJob`, `startJob`, `stopJob`, `disableJob`
  and `enableJob` take a bare `z.enum` of job names, not an object (point 4 of
  the checklist in section 0); `updateJobInterval` (`:36-46`) takes
  `{name, cron: z.string()}`; `getJobs` (`:59-61`) returns `name`, `cron`,
  `preventManualExecution`, `preventCustomInterval` and `isEnabled` for the jobs
  that are not hidden (`v2.17.1:packages/cron-jobs/src/job-manager.ts:114-137`),
  persisted in
  `cron_job_configuration` (`v2.17.1:packages/db/schema/sqlite.ts:722-726`).
  `updateIntervalAsync` refuses a custom expression for a
  `preventCustomInterval` job with a plain `Error`, a 500
  (`job-manager.ts:30-32`), and stores the expression and stops the task before
  `new Cron` parses it (`:34-48`), so an invalid expression leaves the job
  stopped, and `createTask` throws on it again at the next start
  (`v2.17.1:packages/cron-jobs-core/src/creator.ts:106-119`). Upstream:
  `GET /api/cron-jobs`, `GET /api/cron-jobs/{name}`,
  `PATCH /api/cron-jobs/{name}` with `{cron?, isEnabled?}` — parsing the
  expression before writing, and answering 400 for it and for
  `preventCustomInterval` — and optionally `DELETE /api/cron-jobs/{name}` to
  reset to the default. Provider: `homarr_cron_job` with `cron` optional and
  computed; delete resets the job.
* **Assistant (AI provider) configuration** (low, S).
  `v2.17.1:packages/api/src/router/assistant.ts:631-794`, admin:
  `getAdminConfiguration` (`:631-645`) reports secrets only as
  `apiKeyConfigured` and `customHeadersConfigured`; `updateConnection`
  (`:647-719`) takes `{provider, baseUrl, modelDiscoveryPath, apiKey?,
  clearApiKey, customHeaders?, clearCustomHeaders}`, drops stored credentials
  that are not sent again when the provider or base URL changes, and resets
  `modelId` and `enabled` when the connection changes (`:664-695`);
  `clearCredentials` (`:721-734`); `updateConfiguration` (`:744-794`) takes
  `{enabled, modelId?, webSearchEnabled}` and may store a resolved model id
  instead of the one sent (`:784-789`). Since 2.10.0 (#7282) `modelId` is
  optional: without it the call only switches `enabled`, and enabling with no
  stored model answers 400 (`:753-777`). Since 2.5.0 (#7135) the migration seed
  inserts an enabled `homarr`-provider row when none exists
  (`v2.17.1:packages/db/migrations/seed.ts:83-102`), so the singleton always
  exists. Upstream: `GET`/`PUT /api/settings/assistant` taking connection and
  configuration in one body, with a write-only `apiKey` and `customHeaders`, and
  returning the stored `modelId`. Provider: a `homarr_assistant_settings`
  singleton with a write-only `api_key`.
* **Custom widgets** (low, L). Admin only:
  `v2.17.1:packages/api/src/router/custom-widget/custom-widget-router.ts:38-131`
  (`update` 43-70, `toggleEnabled` 76-97, `delete` 99-106, `duplicate` 108-124),
  `custom-widget/management-queries.ts:63-89` (`list`) and `:118-148` (`get`,
  secrets only as `hasValue`), `custom-widget/creation-procedures.ts:24-43`
  (`create`), `custom-widget/transfer-procedures.ts:21-30` (`export`) and
  `:58-67` (`import`), `custom-widget/secret-procedures.ts:60-79` (`secretSet`)
  and `:215-225` (`secretClear`); tables `db/schema/sqlite.ts:660-701`. `export`
  strips integration bindings
  (`v2.17.1:packages/custom-widgets/src/core/import.ts:177-188`), so `get`, not
  `export`, is the faithful read. The definition JSON Schema is served at
  `GET /api/custom-widgets/schema`, but only to a signed-in admin session, not
  to API keys
  (`v2.17.1:apps/nextjs/src/app/api/custom-widgets/[resource]/route.ts:19-56`,
  `.../custom-widgets/admin.ts:14-25`). Upstream: REST CRUD with the `import`
  input (`customWidgetDefinitionSchema`,
  `v2.17.1:packages/custom-widgets/src/core/custom-jsx-schema.ts:357`) as the
  body and `get` as the read, plus write-only secrets. Provider:
  `homarr_custom_widget` (`definition_json`, `enabled`, write-only `secrets`).
* **Releases-widget tokens** (low, S once item endpoints exist).
  `v2.17.1:packages/api/src/router/widgets/widget-secrets.ts:21-97`: `setSecret`
  (`:22-55`, replaces), `deleteSecret` (`:57-72`), `getConfiguredKinds`
  (`:74-96`), for items of kind `releases` on a board the caller may modify
  (`:14-19`); the kinds are the release providers
  (`v2.17.1:packages/definitions/src/release-provider.ts:46`). Tokens are stored
  encrypted in `widget_secret`, keyed `(itemId, kind)` and deleted with the item
  (`db/schema/sqlite.ts:703-720`). Upstream:
  `PUT`/`DELETE /api/boards/{boardId}/items/{itemId}/secrets/{kind}` and
  `GET .../secrets` returning the configured kinds, next to the item endpoints
  proposed in [#7174](https://github.com/homarr-labs/homarr/pull/7174) (item 1),
  whose item `DELETE` already removes the tokens through that cascade. Provider:
  write-only `secrets` on `homarr_board_item`.
* **Onboarding and bootstrap** (medium, M). The first admin is created by
  `user.initUser` (`v2.17.1:packages/api/src/router/user.ts:79-138`) behind an
  onboarding claim cookie from `POST /api/onboarding/claim`
  (`v2.17.1:apps/nextjs/src/app/api/onboarding/claim/route.ts:13-53`, checked at
  `v2.17.1:packages/api/src/trpc.ts:148-157`). Claim-only access ends once a user
  exists (`v2.17.1:packages/api/src/onboarding-claim.ts:69-76`), so
  `group.createInitialExternalGroup`
  (`v2.17.1:packages/api/src/router/group.ts:178-223`, only with LDAP or OIDC),
  `onboard.completeSetup` (`onboard/onboard-router.ts:345`) and the first
  `apiKeys.create` (item 8) need a signed-in session. None of this is REST; the
  provider's `make homarr-up` drives it over tRPC. Since 2.5.0 (#7146)
  `initUser` moves the onboarding step only away from `user`, in the same
  transaction, and answers CONFLICT on a repeat (`user.ts:104-137`); since
  2.17.0 (#7900) `completeSetup` takes a lock and answers TOO_MANY_REQUESTS
  while another run holds it (`onboard-router.ts:348-376`). Since 2.11.0 the UI
  proposes read-only API keys; `apiKeys.create` without input still issues a
  writable one, which is what `make homarr-up` sends. Upstream: an env- or
  file-based bootstrap that seeds the admin and a writable API-key hash on
  first start — unauthenticated REST endpoints would be a security risk.
  Provider: start from a fresh instance with a known key.
* **Users, small items.** `POST /api/users` returns nothing (`user.ts:223`) and
  writes `groupIds` after the user, outside a transaction (`:230-232`).
  [#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes returning
  `{id}`, with the group ids validated first and the user and its memberships
  inserted in one transaction (item 5); that would let the provider drop its id
  recovery. Since 2.15.0 (#7420) `GET /api/users/{userId}/sign-in-information`
  (`user.ts:507-583`, self or admin) returns the user's groups, the first REST
  read of memberships; the provider reports them in the `homarr_user_sign_in`
  data source but keeps `homarr_user.group_ids` create-only, because no REST call
  changes memberships and reading them back into the resource would plan
  replacements. Disabling a user without deleting it exists only in the unmerged
  `origin/bot/issue-4455-disable-users` (4ff2c9a7f, 2026-07-06, not in
  `origin/dev` @ `52999a3ee`); merged, it would become a `disabled` attribute on
  `homarr_user`.

## 16. Board lifecycle details

**Terraform users want** board create, copy, rename, visibility and delete to
fail cleanly and leave no dangling references. The provider works around each
gap below today, at the cost of extra requests and some guesswork.

**Homarr has today:**

* **Create checks no name.** `createBoard`
  (`v2.17.1:packages/api/src/router/board.ts:686-771`) never calls
  `noBoardWithSimilarNameAsync` (`board.ts:2854-2872`), which `exists` (`:304`),
  `duplicateBoard` (`:795`) and `renameBoard` (`:1118`) do. The database
  constraint is case-sensitive (`v2.17.1:packages/db/schema/sqlite.ts:271`,
  `v2.17.1:packages/db/schema/postgresql.ts:286`), so an exact duplicate fails
  with a driver error that reaches REST as HTTP 500
  (`t2o:adapters/node-http/errors.mjs:70-89`, `t2o:adapters/node-http/core.mjs:152`),
  and a case variant is created although the board's URL then reaches only one
  of the two (`getBoardByName` matches on `UPPER(name)`, `board.ts:1263`).
* **A new board becomes the creator's home board only sometimes.** Since 2.17.0
  `createBoard` sets the creator's desktop home board only when
  `getHomeIdBoardAsync` finds none for that user, its groups, the `everyone`
  group or the server settings (`board.ts:720-721`, `:763-767`, resolver
  `:2813-2852`); before, it did whenever the user's own slot was empty. The
  seed and onboarding give the `everyone` group a home board
  (`v2.17.1:packages/db/migrations/seed.ts:492-496`,
  `v2.17.1:packages/api/src/router/onboard/onboard-router.ts:1177-1180`), so on
  a default instance a new board never becomes one; and a dangling server
  setting (below) also counts as a home board, since the resolver returns the
  stored id without checking it. The provider documents this and still clears
  an unwanted slot after create when `is_home = false`.
* **New boards follow the instance theme.** Since 2.13.0 (#7468)
  `primaryColor`, `secondaryColor` and `itemRadius` are nullable without a
  default (`sqlite.ts:287-293`), `createBoard` sets none of them, and `null`
  inherits the instance theme, which has no REST path. Provider 0.4.0 reads
  them as `null` and takes `""` on `homarr_board_settings` to return a board to
  the instance theme. A copy keeps its source's values (`board.ts:823`, `:1016-1017`).
* **"No full access" looks like "missing".** Rename, visibility and delete need
  full access (`board.ts:1116`, `:1142`, `:1180`), and
  `v2.17.1:packages/api/src/router/board/board-access.ts:63`, `:84-89` answer
  NOT_FOUND to prevent snooping — even to a caller who can list and view the
  board (`v2.17.1:packages/auth/permissions/board-permissions.ts:40-45`).
  Modify-level calls such as settings, layouts and content (`board.ts:1288`,
  `:1347`, `:1811`) answer a view-only caller the same way. The only 403 a board
  write gets is, since 2.11.0, the refusal of a read-only API key ("This
  credential only permits read-only operations",
  `v2.17.1:packages/api/src/trpc.ts:130-135`), which provider 0.4.0 names in its
  diagnostics.
* **Delete leaves the instance home boards dangling.** `deleteBoard`
  (`board.ts:1160-1183`) deletes only the board row (`:1182`). User and group
  home boards are foreign keys with `ON DELETE SET NULL` (`sqlite.ts:61-66`,
  `:158-163`), but the server setting `board` is a SuperJSON value
  (`sqlite.ts:504-507`) and keeps `homeBoardId` and `mobileHomeBoardId`;
  visitors who fall back to it (`board.ts:2813-2852`) get 404. Onboarding's
  `completeSetup` also writes its target board into both slots whatever its
  visibility, and a board it creates itself is private
  (`onboard-router.ts:390-394`, `:437`, `:1084-1088`). Since 2.5.0 (#7146),
  `PATCH /api/settings/board` and the UI's `saveSettings` validate the merged
  result and require both stored ids to name public boards
  (`v2.17.1:packages/api/src/router/serverSettings.ts:42-80`, `:140-142`,
  `:152-155`), so either case blocks every later settings change, even one to
  `enableStatusByDefault` alone, until the stale slots are replaced or cleared.
* **A copy forgets its source.** `duplicateBoard` returns `{boardId}` only
  (`board.ts:792`, `:1095`), and the `board` table has no column linking a copy
  to its source (`sqlite.ts:269-295`).

**Upstream must:** call `noBoardWithSimilarNameAsync` in `createBoard`, answering
409 CONFLICT like rename and duplicate; answer 403 FORBIDDEN when the caller can
view a board but lacks the access level an operation needs, keeping 404 for
boards it cannot see; clear `homeBoardId` and `mobileHomeBoardId` in the server
settings when `deleteBoard` removes the board they point at, let onboarding
pick a public board or none, and stop an id already stored from blocking
unrelated settings changes; return the layout ids from `duplicateBoard` (see
item 2) and store a `sourceBoardId`, returned by `GET /api/boards`.
[#7174](https://github.com/homarr-labs/homarr/pull/7174) proposes the 409, the
403, the layout ids and the narrower settings check; see existing upstream
work.

**The provider would drop** its pre-create name listing, the HTTP 500 mapping,
the re-list after every 404 on rename, visibility and delete, and the caveat
that a dangling home board blocks `homarr_server_board_settings`; and **add**
`base_layout_id` and `mobile_layout_id` on `homarr_board_copy`. With 403 for a
visible board, only a 404 would still remove a board from state; a 403 would
then be told from the read-only-key refusal by its message. The destroy
warning about dangling home boards stays until the delete clears them, and
`source_board_id` on the import of a copy or on the `homarr_boards` data
source needs a stored `sourceBoardId`, which #7174 no longer proposes. The
provider keeps serialising board names within a run, because the server check
is still check-then-insert. All of it is gated on a Homarr release that ships
the change.

**Priority and effort:** medium. S.

**Existing upstream work:** since 2.5.0, #7146 has made the dangling home boards
pressing. [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open, not
merged or released; it conflicts with `dev`, and on 2026-12-10 the maintainer
asked for it to be brought up to date and split into three smaller PRs)
proposes the points below; the maintainer removed the delete clean-up, the
onboarding change and `sourceBoardId` in 470f24583. Decisions that matter to a
REST client:

* `createBoard` runs `noBoardWithSimilarNameAsync` first and answers 409 "Board
  with similar name already exists".
* `throwIfActionForbiddenAsync` answers 403 "Permission denied" when the caller
  can see the board (view or change access) but lacks modify or full access; 404
  stays for missing or invisible boards, and view checks never answer 403. The
  change sits in the shared helper, so it applies to every modify and full
  check, tRPC-only widget procedures included; `isActionAllowedAsync`
  (`v2.17.1:packages/api/src/router/board/board-access.ts:66-78`), which the
  releases and RSS widget procedures use, treats the 403 as not allowed
  (70e8c7592).
* Board-settings saves validate only the home-board ids that change, so an
  instance already holding a deleted or private id can save again; a new
  private or missing id is still refused, and `null` always clears.
* `duplicateBoard` returns `{boardId, baseLayoutId, mobileLayoutId}`.

It leaves open the name race: like rename and duplicate, create checks and then
inserts without a transaction, so two concurrent creates can still both pass the
check (bug 17). `deleteBoard` still leaves the instance slots, onboarding still
writes its board into them and makes it the `everyone` group's home board (bug
18), and copies do not record their source.

## Upstream bugs found along the way

Worth filing independently of the provider. Rechecked against 2.17.1: all are
still present except 7 (partly fixed in 2.17.0) and 15 (fixed in 2.16.0).

1. **Clearing an email is impossible.** `editProfile` ignores `null` and `""`
   (`v2.17.1:packages/api/src/router/user.ts:635-643`). Fix proposed in
   [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open).
2. **Integration update weakens URL validation.** It accepts non-http(s) URLs
   (`v2.17.1:packages/validation/src/integration.ts:43`), while create forbids
   them (`:18-21`). Fix proposed in
   [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open).
3. **Integration create and update report failure as success.** They return
   `{error}` with HTTP 200
   (`v2.17.1:packages/api/src/router/integration/integration-router.ts:270-275`,
   `:353-358`). Fix proposed in
   [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open).
4. **Dead input.** `attemptSearchEngineCreation` is required but never read
   (`validation/integration.ts:30`);
   `v2.17.1:packages/api/src/router/test/integration/integration-router.spec.ts:507-544`
   asserts that no engine is created. Fix proposed in
   [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open).
5. **Unvalidated settings writes.** `serverSettings.saveSettings` persists
   arbitrary keys and types for `crawlingAndIndexing`, `user`, `appearance`,
   `culture`, `search` and, since 2.13.0 (#7538), `whatsNew`
   (`v2.17.1:packages/api/src/router/serverSettings.ts:143-150`, `:181-185`).
   Only `board` (validated since 2.5.0, #7146; `:152-155`), `branding` and
   `analytics` (`:156-180`) are parsed.
6. **Invalid cron expressions are stored.** The expression is persisted before
   it is validated, and the job is left stopped
   (`v2.17.1:packages/cron-jobs/src/job-manager.ts:34-48`).
7. **Group home-board fallback is dead code.** Up to 2.16.x
   `getHomeIdBoardAsync` required both `groups[settingKey]` and
   `groups.homeBoardId` to be non-null, so on a mobile device a group with only a
   mobile or only a desktop home board was skipped. 2.17.0 dropped the second
   condition (beb4c67c6, #7908), so a group with only a mobile home board now
   resolves, but the query still requires `groups[settingKey]`
   (`v2.17.1:packages/api/src/router/board.ts:2828-2838`): on a mobile device a
   group with only a desktop home board is still skipped, and the desktop
   fallback at `:2841` never runs.
8. **Partial position lists.** `group.savePositions` accepts a partial list and
   leaves duplicate positions
   (`v2.17.1:packages/api/src/router/group.ts:272-294`). Fix proposed in
   [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open).
9. **Search engine without integration.** A `fromIntegration` engine may be
   saved without `integrationId`
   (`v2.17.1:packages/validation/src/search-engine.ts:11-14`), yet `byId` asserts
   it exists
   (`v2.17.1:packages/api/src/router/search-engine/search-engine-router.ts:59-65`).
10. **Password confirmation is not checked by the server.**
    `convertIntersectionToZodObject` drops refinements
    (`v2.17.1:packages/api/src/schema-merger.ts:4-21`), so neither
    `POST /api/users` nor `PATCH /api/users/{userId}/changePassword` compares
    `confirmPassword` with `password` (`user.ts:222`, `:679`;
    `v2.17.1:packages/validation/src/user.ts:68-80`, `:89-91`, `:140-144`),
    although the REST description of `POST /api/users` says it must match
    (`user.ts:213`).
11. **SQLite-only log field.** `removeTrustedHostname` logs `dbResult.changes`
    (`v2.17.1:packages/api/src/router/certificates/certificate-router.ts:159-171`),
    which is undefined on PostgreSQL.
12. **REST board create returns 500 for a taken name and accepts case variants**
    (item 16; `board.ts:686-771`, `v2.17.1:packages/db/schema/sqlite.ts:271`).
    Fix proposed in [#7174](https://github.com/homarr-labs/homarr/pull/7174)
    (open). Concurrent requests can still race past the check (bug 17).
13. **User create is not atomic.** Group memberships are inserted after the user
    and outside a transaction, so a duplicate or unknown group id fails the
    request with a 500 while the user stays created
    (`v2.17.1:packages/api/src/router/user.ts:228-232`). Fix proposed in
    [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open).
14. **Deleting a board leaves the instance home boards dangling**, and since
    2.5.0 (#7146) every later save of the board settings that keeps the dangling
    id is refused with 400 (item 16; `board.ts:1160-1183`,
    `serverSettings.ts:42-69`). Partly fixed by
    [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open): saves
    validate only the home-board ids that change, so the dangling id no longer
    blocks them, but the delete still leaves it (its clean-up was dropped in
    470f24583).
15. **On SQLite, deleting an app linked to an integration failed.** Fixed in
    2.16.0 (ce4f42b32, #7763). Up to 2.15.x,
    `v2.9.1:packages/db/migrations/sqlite/0034_add_app_reference_to_integration.sql:1`
    added `integration.app_id REFERENCES app(id)` without the
    `ON DELETE set null` that the schema declares (`v2.9.1:packages/db/schema/sqlite.ts:203`)
    and PostgreSQL has
    (`v2.9.1:packages/db/migrations/postgresql/0002_add_app_reference_to_integration.sql:2`),
    because drizzle-kit leaves `ON DELETE` out of SQLite `ALTER TABLE … ADD`.
    With better-sqlite3's default of enforced foreign keys,
    `DELETE /api/apps/{id}` failed with `FOREIGN KEY constraint failed`, HTTP
    500, instead of unlinking.
    `v2.17.1:packages/db/migrations/sqlite/0056_fix_integration_app_on_delete.sql:1-4`
    re-creates the column with `ON DELETE set null` and copies the links over.
16. **Integration permission saves answer 500 for bad principals.**
    `saveUserIntegrationPermissions` and `saveGroupIntegrationPermissions`
    (`integration-router.ts:555-600`, `:601-646`) insert the list as given, so
    an unknown user or group id (foreign key) or a principal listed twice with
    the same permission (primary key, `db/schema/sqlite.ts:233-267`) rolls the
    replace back with a driver error, HTTP 500 (item 6; boards behave the same,
    item 3). Fix proposed in
    [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open). Repeated
    principal ids then answer 400 and unknown ones 404.
17. **Board names are checked, then written.** `noBoardWithSimilarNameAsync`
    (`board.ts:2854-2872`) reads all names outside any transaction before
    `duplicateBoard` (`:795`, insert `:1013-1093`) and `renameBoard`
    (`:1118-1120`) write, and the unique index is case-sensitive
    (`db/schema/sqlite.ts:271`, `v2.17.1:packages/db/schema/postgresql.ts:286`).
    Two concurrent requests for `Media` and `media` both succeed; for the exact
    same name the second fails with a driver error, HTTP 500. Not fixed by
    [#7174](https://github.com/homarr-labs/homarr/pull/7174), which puts the
    same check in front of `createBoard`.
18. **The `everyone` group's home board is private.** Onboarding sets both
    home boards of the `everyone` group to its target board
    (`v2.17.1:packages/api/src/router/onboard/onboard-router.ts:1177-1180`,
    `:1267-1270`), and the instance home boards too (item 16). On a fresh install
    that is the seeded `dashboard`, which the seed creates private and without a
    creator and already sets as that group's desktop home board
    (`v2.17.1:packages/db/migrations/seed.ts:460-465`, `:492-498`); a board that
    onboarding creates itself is private too (`onboard-router.ts:398-405`,
    `:432-437`, `:1130-1131`; `db/schema/sqlite.ts:272`). No board permission is
    granted, so a signed-in user without `board-view-all` and without an own or
    other group home board resolves to it (`board.ts:2843-2848`), and
    `getHomeBoard` answers NOT_FOUND (`:1230-1252`). Not fixed by
    [#7174](https://github.com/homarr-labs/homarr/pull/7174), which leaves
    onboarding unchanged.
19. **Integration router specs fail under `CI=true`.** `bun run test` sets it
    (`v2.17.1:package.json:316`), `createRedisConnection` then returns `null`,
    and since #6545 `requireRedisConnection` throws on that
    (`v2.17.1:packages/redis/src/lib/connection.ts:10-21`). `update` and `delete`
    call `invalidateIntegrationCacheAsync` (`integration-router.ts:439`, `:481`;
    `update` swallows its failure only for llama.cpp, `:440-447`), whose
    statistics-snapshot removal requires a connection
    (`v2.17.1:packages/redis/src/lib/channel.ts:703-709`, `connection.ts:56-57`),
    and the spec does not mock `@homarr/redis`, so both success tests fail
    (`integration-router.spec.ts:697`, `:824`). Fix proposed in
    [#7174](https://github.com/homarr-labs/homarr/pull/7174) (open), which mocks
    the call in the spec.

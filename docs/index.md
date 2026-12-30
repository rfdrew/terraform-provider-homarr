---
page_title: "Provider: Homarr"
description: |-
  Manage a Homarr dashboard instance through its OpenAPI-compatible REST API.
---

# Homarr Provider

Manages resources in a [Homarr](https://homarr.dev) dashboard instance through its
OpenAPI-compatible REST API.

## Compatibility

**Provider 0.4.0** is built and verified against **Homarr 2.17.1**. It works with
Homarr **2.3.0** and every newer 2.x release. Homarr 2.0–2.2 work too, and the
features below that need a newer Homarr are refused or degrade on older
releases; each one's page says so. The provider warns when Homarr reports a major
version other than 2.

**Homarr 2.13.0 and newer need provider 0.4.0.** 2.13.0 changed the format of the
user header layout, which 0.3.x cannot write, and made board colours nullable.

| Provider | Verified against | Supported Homarr | Terraform |
| --- | --- | --- | --- |
| 0.4.0 | Homarr 2.17.1 | 2.3.0 and newer 2.x; 2.0–2.2 with the exceptions below | 1.9+ |
| 0.3.1 | Homarr 2.5.2 | 2.3.0 to 2.12.x; 2.0–2.2 with the exceptions below | 1.9+ |
| 0.3.0 | Homarr 2.4.1 | 2.3.0 to 2.12.x; 2.0–2.2 with the exceptions below | 1.9+ |
| 0.2.0 | Homarr 1.76.2 | 1.x; not tested against 2.x | 1.9+ |
| 0.1.0 | Homarr 1.73.0 | 1.x; not tested against 2.x | 1.9+ |

| Feature | Needs |
| --- | --- |
| `homarr_integration_connection` | Homarr 2.1.0 |
| `homarr_root_certificate` | Homarr 2.2.0 |
| Drift detection in `homarr_board_settings`, and its data source | Homarr 2.3.0 |
| `is_home` or `is_mobile_home` set to `false` | Homarr 2.3.0 |
| Setting `homarr_user` preferences other than the home boards and search preferences; `homarr_user_preferences`; `homarr_current_user`; `header` | Homarr 2.3.0 |
| `boardTabs` and `tabs_display` in `header`; `""` to return `homarr_board_settings` colours and radius to the instance theme | Homarr 2.13.0 |
| `widget_id` items in `header` | Homarr 2.14.0 |
| `homarr_user_sign_in`; `docker_container` on `homarr_app` | Homarr 2.15.0 |
| `container_opacity` on `homarr_board_settings` | Homarr 2.17.0 |
| `password_wo` on `homarr_user` | Terraform 1.11 |
| Import by resource identity | Terraform 1.12 |
| The `homarr_board_add_item` action; list resources for `terraform query` | Terraform 1.14 |

## What it manages

* **Apps** — `homarr_app`, and the `homarr_app` and `homarr_apps` data sources.
* **Boards** — `homarr_board`, `homarr_board_copy` (a copy of a template board,
  tiles included), `homarr_board_settings`, the `homarr_board`, `homarr_boards`
  and `homarr_board_settings` data sources, and the `homarr_board_add_item`
  action, which places a tile.
* **Users** — `homarr_user` for credentials accounts, `homarr_user_preferences`
  for any account, and the `homarr_user`, `homarr_current_user`, `homarr_users`,
  `homarr_user_preferences` and `homarr_user_sign_in` data sources.
* **Invites** — `homarr_invite`, and the `homarr_invites` data source.
* **Instance** — `homarr_server_board_settings` and its data source,
  `homarr_root_certificate`, `homarr_integration_connection` and `homarr_info`.

## Scope and limitations

Homarr exposes two APIs: a stable, OpenAPI-documented REST surface under `/api/…`
and an internal tRPC surface under `/api/trpc/…`. This provider only uses the
former, because the tRPC layer is an implementation detail of the Homarr web UI
and changes without notice.

That boundary determines what can be managed. **Integrations cannot be listed
or managed over REST, and groups, search engines and API keys have no REST
surface at all, so none of them are available here.** Of the few integration
and certificate endpoints REST does offer, the provider reads two: the
connection test of a saved integration (`homarr_integration_connection`) and the
metadata of a trusted root certificate (`homarr_root_certificate`).

**Board layouts and tiles can be written over REST but never read.** Tiles can
be added, moved and resized, and a whole board rewritten in one call, but
nothing lists a board's tiles or deletes one, and layouts can only be rewritten
with the mobile layout's id, which no REST response contains. A resource built on
that could never converge on a desired state, so tiles are placed by the
`homarr_board_add_item` action instead, and `homarr_board_copy` reproduces a
board designed in the UI; see
[homarr-labs/homarr#6435](https://github.com/homarr-labs/homarr/issues/6435).

Within the REST surface, a few endpoints are write-only or create-only; each
affected attribute says so in its own documentation, and the most consequential
cases are:

| Limitation | Effect |
| --- | --- |
| Per-board settings readable only since Homarr 2.3.0 | On older Homarr, `homarr_board_settings` cannot detect drift; state reflects the last applied configuration |
| Column count absent from board responses | `homarr_board.column_count` forces replacement when changed and needs a composite import id |
| Board items cannot be read or deleted | Tiles are placed by the `homarr_board_add_item` action, not managed as a resource, and never removed by Terraform |
| Group membership not writable, and readable only from Homarr 2.15.0 | `homarr_user.group_ids` is create-only; adding or removing a group forces replacement; `homarr_user_sign_in` reports a user's groups |
| A user's email cannot be cleared | Removing `homarr_user.email` forces replacement; setting or changing it happens in place |
| LDAP and OIDC accounts refuse profile changes | `homarr_user` manages credentials accounts only; use `homarr_user_preferences` for the others |
| Passwords not readable | A password changed outside Terraform is not detected as drift |
| Invite tokens returned once | `homarr_invite.token` cannot be recovered after creation or by import |

What Homarr would need to add to lift these limits is listed item by item in the
repository's
[`UPSTREAM.md`](https://github.com/rfdrew/terraform-provider-homarr/blob/main/UPSTREAM.md).

## Authentication

Create an API key in the Homarr UI under **Management > Tools > API**. Keys are
`<id>.<token>` pairs, never expire, and carry the permissions of the user that
created them — managing users, invites and server settings requires an admin.
From Homarr 2.11.0 a key can be read-only, which the UI proposes by default. A
read-only key works for most data sources, but Homarr refuses it every change,
so resources need a key that is not read-only.

Prefer the environment over configuration so the key stays out of your state and
version control:

```shell
export HOMARR_URL="https://homarr.example.com"
export HOMARR_API_KEY="abc123def456.xyz789tokenvalue"
```

## Example Usage

```terraform
terraform {
  required_providers {
    homarr = {
      source  = "rfdrew/homarr"
      version = "~> 0.4"
    }
  }
}

# Credentials are best supplied through the environment so they stay out of the
# configuration: HOMARR_URL and HOMARR_API_KEY.
provider "homarr" {
  url     = "https://homarr.example.com"
  api_key = var.homarr_api_key
}

variable "homarr_api_key" {
  description = "Homarr API key in <id>.<token> form, from Management > Tools > API."
  type        = string
  sensitive   = true
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `api_key` (String, Sensitive) Homarr API key in `<id>.<token>` form, created under *Management > Tools > API*. The key inherits the permissions of the user that created it; managing users, invites and server settings requires an admin user. May also be set with the `HOMARR_API_KEY` environment variable.
- `insecure_skip_verify` (Boolean) Skip TLS certificate verification. Defaults to `false`. May also be set with the `HOMARR_INSECURE_SKIP_VERIFY` environment variable.
- `timeout_seconds` (Number) Per-request HTTP timeout in seconds. Defaults to `30`. May also be set with the `HOMARR_TIMEOUT_SECONDS` environment variable.
- `url` (String) Base URL of the Homarr instance, e.g. `https://homarr.example.com`. A trailing `/api` is accepted and trimmed. May also be set with the `HOMARR_URL` environment variable.

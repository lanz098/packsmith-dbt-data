# Project agent memory

## What this is

A D2C fulfillment company's analytics warehouse in BigQuery: fulfillment operations reporting,
shipping-label billing, and Orb revenue. It owns the transformation layer only — it
reads the production Postgres, PostHog, Orb, and carrier data and writes views and
tables back into BigQuery for reporting; it never writes to any source system.

Two engines build it, side by side:

- **dbt, in `dbt/application/`** — the primary engine. New models go here. Its
  layers, linting, CI, and production runs are in
  [`dbt/application/README.md`](dbt/application/README.md).
- **Dataform, in `definitions/` and `includes/`** — legacy, supported only until the
  dbt migration completes. It still produces the `reports.*` tables. Edit it only to
  keep those outputs working; don't add models to it.

`ingestion/` holds jobs that land in BigQuery what the managed syncs drop; each has
its own README. `scripts/` is standalone runbooks for humans, not part of either graph.

GitHub Actions in `.github/workflows/` cover `dbt/application/` and `ingestion/`,
each path-filtered to its own directory.

## Dataform (legacy)

### Layout

Project settings (BigQuery project, default and assertion schemas, and the
`pgConnection` var) live in `dataform.json`. `definitions/` holds every object
Dataform creates, in three tiers by directory:

- `definitions/sources/` — the entry points. `.sqlx` files here wrap external systems:
  BigQuery federated `EXTERNAL_QUERY(...)` against the production Postgres (the
  connection id comes from `dataform.projectConfig.vars.pgConnection`), or plain
  selects over Airbyte/carrier-landed datasets (`posthog.events`, `carriers.*`,
  `auspost.*`). `orb_declarations.js` is different in kind: it loops `declare()` over
  the Airbyte-landed Orb tables so models can `${ref()}` them, and creates nothing.
- `definitions/intermediate/` — reshaping and enrichment, in the default schema.
- `definitions/outputs/` — the reporting surface. These set `schema: "reports"`;
  everything else lands in the default schema from `dataform.json`.

`includes/` holds JavaScript available to every `.sqlx` under its filename as a global
(`includes/orb.js` → `${orb.toUsd(...)}`). It is the right place for a value or SQL
snippet that must be identical across models — the AUD→USD budget rate lives there for
exactly that reason. Change it there, not in a model.

Directory placement is a convention only: Dataform resolves `${ref("name")}` by the
declaration name — which defaults to the filename — so names must be unique across the
whole of `definitions/`, and moving a file between directories changes nothing about
how it is referenced.

### Two parallel lineages — read this before editing

Many models exist twice, once with a leading underscore and once without
(`_billing_records` / `billing_records`, `_detailed_fulfillments` /
`detailed_fulfillments`, `_fulfillment_timing` / `fulfillment_timing`, …). These are
not variants of one model: they are two separate chains that never `${ref()}` across
into each other. The underscore-prefixed chain is the maintained one — it carries the
`active` tag, `assertions`, and `description`s, and it is where recent commits land.
The unprefixed chain is the earlier generation, still compiled but no longer developed.

So: when changing behaviour, find which chain the downstream output belongs to and
follow `${ref()}` upward inside it. Editing the unprefixed twin of an active model is
the most likely way to make a change that has no effect on any report anyone reads.

The Orb models are their own chain, tagged `orb` plus a medallion level
(`bronze` → `silver` → `gold`), with the gold tables in `definitions/outputs/`. Their
`description` fields document grain, revenue semantics, and known lag; read the
description before assuming what a column means.

### Testing and validation

Dataform has no CI and no test runner. Correctness is enforced in two places instead:

- **Assertions in the `config` block** (`uniqueKey`, `nonNull`, `rowConditions`) are
  Dataform's tests. They run in BigQuery as part of a workflow execution and land
  in the assertion schema from `dataform.json`. A new or changed model in an active
  chain is expected to declare them; look at a neighbouring `_`-prefixed model for the
  house style.
- **Compilation and execution happen in the Dataform service** in Google Cloud, which
  is connected to this repository. Compile errors (a bad `${ref()}`, a duplicate
  declaration name, malformed `config`) surface there, not from any local command.

`tags` are how a subset gets executed, so they are functional rather than
decorative — an untagged model will be missed by any tag-scoped run. Match the tags of
the models around yours: domain (`billing`, `fulfillments`, `orb`) plus lifecycle
(`active`, or `bronze`/`silver`/`gold` for Orb).

### Sharp edges

- `EXTERNAL_QUERY` bodies are **Postgres** SQL inside a BigQuery query. Everything
  outside the triple-quoted string is BigQuery Standard SQL. The two dialects sit
  centimetres apart in the same file; `::text`, `->>`, and quoted lowercase identifiers
  belong only inside the string.
- Values crossing the federated boundary are typed loosely; active models `CAST(...)`
  every column explicitly on arrival. Keep doing that.
- PostHog sources are append-only event history, so schema changes are handled by
  unioning date-bounded branches rather than by rewriting the query — see
  `definitions/sources/posthog_pack_times.sqlx`. Adding a cutover means adding a
  branch, not editing the old one.
- Credentials are never in the repository: `.gitignore` excludes `.env`, and warehouse
  access comes from the Dataform service account, not from anything checked in.

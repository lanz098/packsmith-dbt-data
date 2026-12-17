# Analytics Warehouse — Portfolio Sample

> **Note:** This is a redacted sample of a production analytics warehouse I built and maintain as the sole BI Analyst / Analytics Engineer at a D2C fulfillment and logistics company operating in the US and AU markets. Company names, GCP project IDs, and connection strings have been replaced with placeholders. All SQL logic, data modeling patterns, and architecture decisions are real.

## Architecture

Two transformation engines, side by side:

- **dbt** (`dbt/application/`) — the primary engine. All new development goes here. Runs on [dbt Fusion](https://www.getdbt.com/) against BigQuery.
- **Dataform** (`definitions/`, `includes/`) — legacy engine, maintained only until the dbt migration completes. Still produces some reporting tables.

**Ingestion** (`ingestion/`) — Go services that fill gaps left by managed syncs. Each runs as a Cloud Run job on a schedule.

## Data Flow

```
Postgres (CDC) ──┐
PostHog ─────────┤
Orb (billing) ───┤──→ BigQuery ──→ dbt / Dataform ──→ Reporting tables ──→ Looker
Carrier data ────┘
```

## dbt Layer Structure

```
staging/        Views over source tables. Column selection, renaming, type casting.
intermediate/   Business logic. Joins, deduplication, SLA timestamp pivots, revenue allocation.
marts/          The data contract. Stable dimensions and facts for anything downstream.
reporting/      Derived tables shaped for specific consumers (dashboards, Slack reports).
```

### Key Domains

| Domain | What it covers |
|---|---|
| **Fulfillment ops** | Order lifecycle, SLA compliance, job timing, line item tracking |
| **Revenue & billing** | Orb invoice reconciliation, credit ledger, margin analysis, multi-currency FX |
| **Inventory** | Event-sourced stock levels (current + daily snapshots), receipt processing, putaway |
| **Returns** | Return lifecycle, grading, line item timing, inventory postings |
| **Shipping** | Label costs, carrier methods, weight bucketing, shipment tracking |
| **Warehouse labor** | Time capture, work sessions, operator baselines, flagging outliers |

## Tech Stack

| Layer | Tools |
|---|---|
| Warehouse | Google BigQuery |
| Transformation | dbt Fusion, Dataform (legacy) |
| Ingestion | Go, Cloud Run jobs |
| CI/CD | GitHub Actions — PR builds run `dbt build` in ephemeral datasets, merges to main build + push Docker images and update Cloud Run jobs |
| Reporting | Looker, automated Slack reports via Google Apps Script |
| Source systems | Postgres (CDC via BigQuery Data Transfer), PostHog, Orb, carrier APIs |

## Ingestion: orb-invoice-sync

A Go service that recovers invoice line item breakdowns the Orb data sync truncates past 500 groups. Asks BigQuery which lines arrived truncated, fetches the full invoices from the Orb API, and writes the groups back. See [`ingestion/orb-invoice-sync/README.md`](ingestion/orb-invoice-sync/README.md).

## Testing

- **dbt data tests** (`dbt/application/tests/`) — 25+ custom singular tests covering billing reconciliation, credit ledger integrity, SLA event freshness, and inventory consistency. Run in CI on every PR.
- **dbt schema tests** — `unique`, `not_null`, `accepted_values`, and `relationships` tests declared in YAML alongside every model.
- **Go unit tests** — `fetch_test.go` covers the invoice flattening logic with table-driven tests.
- **Dataform assertions** — `uniqueKey`, `nonNull`, and `rowConditions` on active-chain models.

## Project Structure

```
├── .github/workflows/       CI/CD pipelines
├── dataform.json             Dataform project config (legacy)
├── definitions/              Dataform models (legacy)
│   ├── sources/              External system wrappers
│   ├── intermediate/         Reshaping and enrichment
│   └── outputs/              Reporting surface
├── includes/                 Dataform JS helpers
├── dbt/application/          dbt project (primary)
│   ├── models/
│   │   ├── staging/          Source views
│   │   ├── intermediate/     Business logic
│   │   ├── marts/            Dimensions and facts
│   │   └── reporting/        Consumer-shaped tables
│   ├── macros/               Reusable SQL (FX, charge types, weight buckets)
│   ├── seeds/                Static reference data
│   ├── tests/                Custom data tests
│   ├── docker/               Production profile
│   └── Dockerfile            Cloud Run image
├── ingestion/
│   └── orb-invoice-sync/     Go service for Orb invoice recovery
└── scripts/                  Standalone runbooks
```

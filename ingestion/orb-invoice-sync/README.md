# orb-invoice-sync

Recovers the invoice breakdown that Orb's data sync drops.

## Why this exists

Orb's sync writes `sub_line_items` as null once a line carries more than 500
groups. The lines that trips are the highest-volume ones, so what goes missing
is the breakdown that matters: without it, the majority of billed revenue
cannot be attributed to the fulfillment that earned it.

Only the sync is capped. The API returns the groups in full, so this job asks
BigQuery which lines arrived truncated and fetches just those invoices. It is
not a second sync — everything the sync delivers correctly is left alone.

## How it decides what to fetch

Two kinds of invoice, for two different reasons.

**Drafts.** The sync writes no billing lines at all for a draft — confirmed
across every invoice in the warehouse: 142 drafts with zero lines, 280
non-drafts all with lines. The header syncs; the contents do not. So a draft's
line items exist only here, and they are refetched **every run**, because a
draft is mutable until it is issued and last run's numbers are not this run's.

**Truncated lines.** An issued invoice whose breakdown Orb withheld past its
group limit. Truncation is not flagged, so it is inferred: a line with no
`sub_line_items` but a positive quantity must have had groups, because a real
charge with volume cannot have none. That is the same rule
`stg_orb__billing_groups` uses, and the two have to agree.

Two details that are easy to get wrong:

- The null check covers both SQL `NULL` and a JSON `null`. Orb writes some of
  these as the latter, and a plain `IS NULL` silently misses them — precisely
  the lines this job exists to recover.
- An issued invoice is immutable, so it is fetched once and refetched only if
  the source has touched it in the last 30 days. Without that, the worklist
  would refetch every invoice ever truncated, every day, forever. Drafts are
  deliberately exempt from that rule.

## Writing

Rows are staged to a short-lived table, then swapped into
`orb_api.invoice_line_item_groups` by a delete-then-insert in one transaction,
keyed by the invoices **fetched** rather than the rows staged — those differ
whenever an invoice comes back with fewer groups than last time, or none,
which drafts can. An invoice can be amended, so a later fetch has to supersede
an earlier one rather than double it; the transaction means a failure between
the two statements cannot leave an invoice with no breakdown at all, which
would read downstream as a correctly-attributed invoice worth nothing.

## Running locally

Needs application default credentials with read on `orb_us`/`orb_au` and write
on `orb_api`, plus both API keys.

```sh
export ORB_SYNC_PROJECT=acme_fulfillment
export ORB_SYNC_DATASET=orb_api
export ORB_SYNC_LOCATION=US
export ORB_API_KEY_US=...   # gcloud secrets versions access latest --secret=ORB_API_KEY_US
export ORB_API_KEY_AU=...   # gcloud secrets versions access latest --secret=ORB_API_KEY_AU

go run .
```

Point `ORB_SYNC_DATASET` at a scratch dataset to try it without touching the
real one — the job creates the output table if it is missing.

## Deployment

The image is built and the Cloud Run job repointed by
`.github/workflows/orb-invoice-sync-image.yml` on every push to main. Terraform
owns the job's shape and ignores its image; CI owns which code it runs. See
`regional_orb_invoice_sync.tf` in `acme-fulfillment/terraform`.

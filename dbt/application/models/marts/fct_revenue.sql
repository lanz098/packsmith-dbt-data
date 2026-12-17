{{ config(cluster_by=['invoice_day', 'organization_id']) }}

{#
  Billed revenue: what was invoiced, and when. Grain is one row per invoice
  line item. Group by invoice_date.

  Converted at the rate in force on invoice_date -- the day the money was
  billed, which is the date the amount belongs to.
#}

select
    b.organization_id,
    b.market_id,
    date(b.invoice_date)         as invoice_day,

    b.invoice_line_item_id,
    b.charge_type,
    b.invoice_number,
    b.invoice_status,
    b.revenue_state,

    b.quantity,
    b.amount,
    b.tax_amount,
    b.currency,
    round(b.amount * fx.rate, 2) as amount_usd,
    fx.rate                      as fx_rate,
    fx.rate_type                 as fx_rate_type
from {{ ref('int_revenue') }} as b
{{ join_fx_to_usd('b.currency', 'b.invoice_date') }}
-- Countable revenue only: billed, and unissued work that was billed outside
-- Orb. Void is not revenue and accruing is not final, so neither belongs in a
-- fact table people will sum -- they stay visible in int_revenue for audit.
-- revenue_state distinguishes the two that are here.
where b.revenue_state in ('billed', 'unissued')

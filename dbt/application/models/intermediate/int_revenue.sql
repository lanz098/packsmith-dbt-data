{#
  Revenue at line-item grain, enriched with organization, market and invoice
  state. Every invoice state is here; revenue_state says which.

  This used to be int_revenue_billed and filtered draft and void invoices out.
  That was the wrong default and it cost four months of invisible revenue.
  Orb only moves an invoice out of draft when it is issued THROUGH Orb, which
  Acme Fulfillment has not been doing, so "draft" covered both a genuinely
  in-progress invoice and one whose period closed long ago and was simply
  never issued -- $1.07m of the latter. Filtering at ingestion protects
  against over-counting; carrying state protects against under-counting, and
  under-counting is what actually happened. Data that is filtered out cannot
  be unfiltered later.

  So consumers choose, and the marts built on this default to billed.

  Two sources of lines, because the sync only delivers some of them. An issued
  invoice has rows in stg_orb__billing with tax, credits and price ids. A
  draft has none at all -- the sync writes the header and withholds the
  contents -- so its lines are reconstructed from the groups the API job
  fetched, and the columns the sync would have carried are honestly null
  rather than zero.

  Amounts stay in their native currency. Conversion happens at the mart, from
  the dated fx_rates seed, so changing a rate cannot restate history.
#}

with sync_lines as (

    select
        b.orb_billing_id,
        b.orb_instance,
        b.invoice_line_item_id,
        b.invoice_id,
        b.orb_customer_id,
        b.orb_item_id,

        it.charge_type,
        it.charge_type_source,
        b.orb_price_id,
        b.orb_plan_id,

        b.quantity,
        b.amount,
        b.subtotal,
        b.credits_applied,
        b.tax_amount,
        b.currency
    from {{ ref('stg_orb__billing') }} as b
    left join {{ ref('stg_orb__items') }} as it
        on b.orb_item_id = it.orb_item_id
            and b.orb_instance = it.orb_instance

),

-- A draft's lines, rebuilt from its groups. line_name and line_amount are
-- carried on every group by the API job precisely so this is possible; the
-- charge type comes from the same macro the item catalogue uses, because a
-- draft has no item id to join on.
draft_lines as (

    select distinct
        cast(null as string)                       as orb_billing_id,
        g.orb_instance,
        g.invoice_line_item_id,
        g.invoice_id,
        g.orb_customer_id,
        cast(null as string)                       as orb_item_id,

        {{ charge_type_from_name('g.line_name') }} as charge_type,
        g.line_name                                as charge_type_source,
        cast(null as string)                       as orb_price_id,
        cast(null as string)                       as orb_plan_id,

        cast(null as numeric)                      as quantity,
        g.line_amount                              as amount,
        cast(null as numeric)                      as subtotal,
        cast(null as numeric)                      as credits_applied,
        cast(null as numeric)                      as tax_amount,
        g.currency
    from {{ ref('stg_orb__billing_groups') }} as g
    where g.line_name is not null
        and g.orb_billing_id is null

),

lines as (

    select * from sync_lines
    union all
    select * from draft_lines

)

select
    l.orb_billing_id,
    l.orb_instance,
    l.invoice_line_item_id,
    l.invoice_id as orb_invoice_id,

    cm.organization_id,
    cm.market_id,
    cm.market_code,
    cm.orb_customer_id,

    i.invoice_number,
    i.invoice_status,
    i.revenue_state,
    i.invoice_date,

    l.orb_item_id,
    l.charge_type,
    l.charge_type_source,
    l.orb_price_id,
    l.orb_plan_id,

    l.quantity,
    l.amount,
    l.subtotal,
    l.credits_applied,
    l.tax_amount,
    l.currency
from lines as l
inner join {{ ref('stg_orb__invoices') }} as i
    on l.invoice_id = i.orb_invoice_id
        and l.orb_instance = i.orb_instance
left join {{ ref('int_orb_customer_market') }} as cm
    on l.orb_customer_id = cm.orb_customer_id
        and l.orb_instance = cm.orb_instance
where not i.is_deleted

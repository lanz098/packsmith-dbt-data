{{ config(cluster_by=['fulfilled_date', 'organization_id']) }}

select
    f.fulfillment_id,
    f.order_name,

    f.organization_id,
    org.organization_name,

    f.market_id,
    f.market_code,
    f.market_name,

    f.fulfilled_at,
    date(f.fulfilled_at) as fulfilled_date,

    f.order_type,
    f.fulfillment_type,
    f.shipping_method,
    f.shipping_type,
    f.carrier_name,
    f.integration,

    f.parcel_count,
    f.chargeable_weight_grams,
    f.weight_bucket,
    f.quantity,

    f.origin_country,
    f.origin_zip,
    f.destination_country,
    f.destination_province,
    f.destination_zip,

    -- Economics, left-joined: an order with no revenue attributed to it is
    -- still an order and still counts toward volume. These are null for it
    -- rather than zero, so a chart that sums revenue ignores it while one
    -- that counts orders does not.
    --
    -- Revenue here is billed plus unissued -- work invoiced outside Orb that
    -- Orb never marked issued. revenue_unissued_usd is how much of it that
    -- is, so a billed-only view is revenue_usd minus that column.
    m.revenue,
    m.currency           as revenue_currency,
    m.revenue_usd,
    m.revenue_unissued_usd,
    m.carrier_cost,
    m.carrier_cost_usd,
    m.margin_usd,
    m.margin_rate,
    m.charge_count,
    m.label_count

from {{ ref('fct_fulfillment') }} as f
left join {{ ref('dim_organization') }} as org
    on f.organization_id = org.organization_id
left join {{ ref('fct_fulfillment_margin') }} as m
    on f.fulfillment_id = m.fulfillment_id

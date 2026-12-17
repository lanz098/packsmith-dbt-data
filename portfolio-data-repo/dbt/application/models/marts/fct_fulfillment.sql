{{ config(cluster_by=['fulfilled_at', 'organization_id']) }}

with

parcels as (

    select * from {{ ref('fct_shipping_label') }}

),

-- A small minority of fulfillments ship in more than one parcel. Where they
-- do, one
-- parcel represents the order for the categorical attributes, picked
-- deterministically by earliest label. That is safe because the attributes an
-- order is classified by barely disagree across its parcels: market,
-- organization and order type never do, and shipping method and carrier
-- differ on only a handful.
ranked as (

    select
        *,
        row_number() over (
            partition by fulfillment_id
            order by fulfilled_at, shipping_label_id
        ) as parcel_rank

    from parcels

),

-- Weight and quantity are summed rather than read off the representative
-- parcel: an order that shipped in three boxes weighed all three.
totals as (

    select
        fulfillment_id,
        count(*)                     as parcel_count,
        min(fulfilled_at)            as fulfilled_at,
        min(label_received_at)       as first_label_received_at,
        min(shipment_created_at)     as first_shipment_created_at,
        sum(chargeable_weight_grams) as chargeable_weight_grams,
        sum(quantity)                as quantity

    from parcels
    group by fulfillment_id

)

select
    p.fulfillment_id,
    p.order_name,

    p.organization_id,
    p.market_id,
    p.market_code,
    p.market_name,

    t.fulfilled_at,
    t.first_label_received_at,
    t.first_shipment_created_at,
    p.order_requested_at,

    p.fulfillment_type,
    p.order_type,
    p.shipping_method,
    p.shipping_type,
    p.carrier_name,
    p.integration,

    t.parcel_count,
    t.chargeable_weight_grams,
    {{ weight_bucket('p.market_name', 't.chargeable_weight_grams') }} as weight_bucket,
    t.quantity,

    p.origin_site_id,
    p.origin_country,
    p.origin_zip,
    p.destination_country,
    p.destination_province,
    p.destination_zip

from ranked as p
inner join totals as t
    on p.fulfillment_id = t.fulfillment_id
where p.parcel_rank = 1

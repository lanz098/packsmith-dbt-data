select
    id                     as shipping_label_id,
    entity_id              as shipment_id,
    entity_type,
    merchant_id            as organization_id,
    shipping_method_id,
    carrier_account_id,
    article_id,
    consignment_id,

    integration,
    carrier_slug,
    provider_carrier_name  as carrier_name,
    provider_service_name  as carrier_service_name,
    status,
    tracking_url,

    -- The carrier's charge for this label, in the market's currency. Stored
    -- in cents upstream; converted here so money is money everywhere in the
    -- warehouse. total_price rather than price: price was abandoned during
    -- 2026 and is null on almost everything since, while total_price is
    -- populated throughout and already includes the fuel, security and
    -- handling surcharges.
    cast(total_price as numeric)
    / 100                  as carrier_cost,

    chargeable_weight      as chargeable_weight_grams,
    physical_weight,
    dimensional_weight,

    test                   as is_test,
    created_at,
    expected_at,
    received_at,
    delivered_at,
    updated_at,
    deleted_at,
    deleted_at is not null as is_deleted

from {{ source('appdb', 'public_shipping_labels') }}

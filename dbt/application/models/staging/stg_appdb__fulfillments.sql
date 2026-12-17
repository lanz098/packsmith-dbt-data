select
    id                     as fulfillment_id,
    merchant_id            as organization_id,
    market_id,
    shopfront_id,
    provider_id,
    order_provider_id,

    name                   as order_name,

    -- The source uses both '' and null for "no type set". They mean the same
    -- thing, so they are collapsed here rather than downstream.
    nullif(type, '')       as fulfillment_type,
    status,
    source,
    service_level,
    shipping_code,
    rejection_reason,

    destination_country,
    destination_province,
    destination_zip,
    lat                    as destination_lat,
    lon                    as destination_lon,

    international          as is_international,
    is_priority,
    is_vip,
    is_test,

    requested_at,
    expected_at,
    created_at,
    updated_at,
    deleted_at,
    deleted_at is not null as is_deleted

from {{ source('appdb', 'public_fulfillments') }}

select
    fulfillment_id,

    max(if(event_type = 'ORDER_RECEIVED', event_ts_utc, null))        as order_received_at,
    max(if(event_type = 'ORDER_PROCESSED', event_ts_utc, null))       as order_processed_at,
    max(if(event_type = 'LABEL_RECEIVED', event_ts_utc, null))        as label_received_at,
    max(if(event_type = 'ORDER_ENTERED_NETWORK', event_ts_utc, null)) as carrier_entry_scanned_at,
    max(if(event_type = 'ORDER_DELIVERED', event_ts_utc, null))       as carrier_delivery_scanned_at

from {{ ref('stg_appdb__fulfillment_sla_events') }}
where not is_deleted
group by fulfillment_id

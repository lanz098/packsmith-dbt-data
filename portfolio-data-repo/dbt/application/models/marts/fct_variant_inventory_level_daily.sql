{{ config(cluster_by=['date_day', 'location_id', 'variant_id']) }}

select
    il.date_day,
    il.location_id,
    il.site_id,
    il.entity_id                                      as variant_id,
    v.sku,
    v.organization_id,

    -- See fct_variant_inventory_level_current for why these are columns rather
    -- than a state row, and why the default is 0.
    sum(if(il.state = 'AVAILABLE', il.quantity, 0))   as quantity_available,
    sum(if(il.state = 'UNAVAILABLE', il.quantity, 0)) as quantity_unavailable,

    max(il.inventory_level_set_at_utc)                as inventory_level_set_at_utc
from {{ ref('int_inventory_level_daily') }} as il
left join {{ ref('dim_variant') }} as v
    on il.entity_id = v.variant_id
where il.entity_type = 'variant'
group by
    il.date_day,
    il.location_id,
    il.site_id,
    il.entity_id,
    v.sku,
    v.organization_id

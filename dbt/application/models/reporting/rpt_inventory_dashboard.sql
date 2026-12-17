{{ config(cluster_by=['organization_id', 'site_id']) }}

select
    f.organization_id,
    o.organization_name,

    f.variant_id,
    v.product_id,
    p.product_name,
    f.sku,
    v.variant_name,

    f.site_id,
    s.site_name,

    -- Summed across the locations within each site. Safe because locations
    -- never overlap, so no unit is counted twice.
    sum(f.quantity_available)   as quantity_available,
    sum(f.quantity_unavailable) as quantity_unavailable
from {{ ref('fct_variant_inventory_level_current') }} as f
left join {{ ref('dim_organization') }} as o
    on f.organization_id = o.organization_id
left join {{ ref('dim_variant') }} as v
    on f.variant_id = v.variant_id
left join {{ ref('dim_product') }} as p
    on v.product_id = p.product_id
left join {{ ref('dim_site') }} as s
    on f.site_id = s.site_id
group by
    f.organization_id,
    o.organization_name,
    f.variant_id,
    v.product_id,
    p.product_name,
    f.sku,
    v.variant_name,
    f.site_id,
    s.site_name

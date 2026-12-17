with flagged as (
    select
        *,
        lag(qty_after) over (
            partition by location_id, entity_type, entity_id, state
            order by sequence_id
        ) as prev_qty_after
    from {{ ref('stg_appdb__inventory_events') }}
)

select
    * except (prev_qty_after),
    array_concat(
        if(qty_after < 0, ['NEGATIVE_QUANTITY'], []),
        if(
            prev_qty_after is not null and qty_before != prev_qty_after,
            ['CHAIN_BREAK'], []
        )
    ) as dq_flags
from flagged

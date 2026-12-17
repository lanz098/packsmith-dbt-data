{{ config(severity='error', error_if='>20', warn_if='>15') }}

-- Billed lines where Orb's sub-line-item breakdown does not sum to the line's
-- own amount.
--
-- This matters more than it looks. int_revenue_charges attributes revenue to a
-- fulfillment using those component amounts, so a widening gap means
-- per-fulfillment revenue drifting from what was actually billed, silently.
--
-- It does not reconcile perfectly and is not expected to. Most disagreements
-- are sub-dollar rounding in Orb's JSON; only a small tail is material.
--
-- So the test ignores anything under $50 and watches that tail. The warn and
-- error thresholds sit above the tail as it measured when they were last
-- calibrated; re-measure before changing them rather than trusting a figure
-- written here, which will have drifted. A test that fired on any discrepancy
-- at all would be permanently red and ignored.
--
-- Scoped by updated_at, the partition column, so this prunes rather than
-- scanning the full table every run.

with live as (

    select
        orb_instance,
        invoice_line_item_id,
        amount,
        sub_line_items
    from {{ ref('stg_orb__billing') }}
    where updated_at >= timestamp_sub(current_timestamp(), interval 90 day)
        and array_length(json_query_array(sub_line_items)) > 0

),

component_totals as (

    select
        live.orb_instance,
        live.invoice_line_item_id,
        live.amount,
        sum(cast(json_value(component, '$.amount') as numeric)) as component_sum
    from live
    cross join unnest(json_query_array(live.sub_line_items)) as component
    group by 1, 2, 3

)

select
    orb_instance,
    invoice_line_item_id,
    amount,
    component_sum,
    abs(amount - component_sum) as discrepancy
from component_totals
where abs(amount - component_sum) >= 50

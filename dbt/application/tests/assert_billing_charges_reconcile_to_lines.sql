{{ config(severity='error', error_if='>0', warn_if='>0') }}

-- The charge-grain model must account for every billed line.
--
-- stg_orb__billing_groups represents each line once, or once per group, so its
-- total should equal the line-grain total. It does not quite: grouped lines'
-- components do not always sum to their parent, which leaves the charge model
-- slightly light.
--
-- That gap is known and monitored by assert_orb_sub_line_items_reconcile. What
-- this test protects is different and structural: that no line goes MISSING.
-- A line dropped entirely -- by a join that stops matching, or a branch of the
-- union that stops firing -- is the failure that would quietly remove revenue
-- from every fulfillment aggregate built on this.
--
-- So it compares line COUNTS, not amounts. Tolerance is zero.

with lines as (

    select count(*) as n from {{ ref('stg_orb__billing') }}

),

charges as (

    select count(distinct orb_billing_id) as n from {{ ref('stg_orb__billing_groups') }}

)

select
    lines.n             as billing_lines,
    charges.n           as lines_represented_in_charges,
    lines.n - charges.n as missing_lines
from lines
cross join charges
where lines.n != charges.n

with

ledger as (

    select count(*) as row_count
    from {{ ref('stg_appdb__credit_transactions') }}
    where not is_deleted

),

fact as (

    select count(*) as row_count
    from {{ ref('fct_credit_transaction') }}

)

select
    ledger.row_count as ledger_rows,
    fact.row_count   as fact_rows
from ledger
cross join fact
where ledger.row_count != fact.row_count

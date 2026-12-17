{{ config(materialized='table') }}

select * from {{ ref('stg_appdb__organizations') }}

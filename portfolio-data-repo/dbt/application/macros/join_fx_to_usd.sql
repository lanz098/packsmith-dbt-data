{#
    Joins the fx_rates seed as `fx`, on the row that converts a currency to
    USD on a given day. Multiply an amount by `fx.rate` to get USD.

    Takes the currency column and the date the amount belongs to, which each
    model picks for itself: the invoice date for revenue, the fulfilled date
    for carrier cost. The date is cast with date(), so a timestamp works. Both
    ends of a rate's validity are inclusive, and a null valid_to is still in
    force.

    An inner join, so a currency with no row in the seed drops out of the
    model instead of converting to null. The seed's identity rows are what let
    USD and AUD through; a new currency needs its row before it shows up.

    Matches on currency and date only, not rate_type, because the seed holds
    one rate per currency per day. Adding market rates alongside the budget
    ones would join every amount twice and double every sum, so filter on
    rate_type here when that happens.

    Lives in a macro because three marts convert to USD and have to land on
    the same rate for the same day. Three copies of this predicate would
    drift, and one invoice line would convert at one rate in fct_revenue and
    another in fct_fulfillment_revenue. The rate itself stays in the seed; its
    description says why.

    Usage:  {{ join_fx_to_usd('b.currency', 'b.invoice_date') }}
#}

{% macro join_fx_to_usd(currency_column, date_column) -%}
inner join {{ ref('fx_rates') }} as fx
    on {{ currency_column }} = fx.currency_from
        and fx.currency_to = 'USD'
        and date({{ date_column }}) >= fx.valid_from
        and date({{ date_column }}) <= coalesce(fx.valid_to, date '9999-12-31')
{%- endmacro %}

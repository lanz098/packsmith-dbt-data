{#
    Buckets a chargeable weight in grams into the band the shipping-volume
    reporting uses. Bands differ by market: Australia is metric, the United
    States imperial, so the same weight lands in a differently-named bucket
    depending on where it shipped from.

    Where the boundaries come from, which differs by market:

    Australia's are the AusPost rate card tiers exactly. `auspost.rates_2024`
    carries grams_from/grams_to pairs of 0-500, 500-1000, 1000-3000 and
    3000-5000, and the four bands below mirror them one for one, with '5kg+'
    catching everything past the card's top tier. Each band is a carrier
    price step, which is the reason to bucket on them at all. Note the rate
    card in the warehouse stops at 2024, so it and these bands go stale
    together.

    The United States bands have no such source. They are gram conversions of
    4oz, 8oz, 1lb and then each pound to 10lb — the shape of USPS retail
    pricing — but the numbers appear nowhere else in this project or the
    warehouse, and no US rate card is landed to check them against. Treat
    them as an unverified carry-over from the Dataform model, not as
    something derived.

    A null weight buckets to null. A weight in a market with no bands defined
    buckets to 'Uncategorized', which is the signal that a market has been
    added without extending this macro.

    Usage:  {{ weight_bucket('market_name', 'chargeable_weight_grams') }} as weight_bucket
#}
{% macro weight_bucket(market_name_expr, weight_expr) -%}
case
    when {{ weight_expr }} is null then null

    when {{ market_name_expr }} = 'Australia' and {{ weight_expr }} < 500 then '< 500g'
    when {{ market_name_expr }} = 'Australia' and {{ weight_expr }} < 1000 then '500g - 1kg'
    when {{ market_name_expr }} = 'Australia' and {{ weight_expr }} < 3000 then '1 - 3kg'
    when {{ market_name_expr }} = 'Australia' and {{ weight_expr }} < 5000 then '3 - 5kg'
    when {{ market_name_expr }} = 'Australia' then '5kg+'

    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 113 then '4oz-'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 227 then '4oz - 8oz'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 454 then '8oz - 1lb'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 907 then '1 - 2lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 1361 then '2 - 3lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 1814 then '3 - 4lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 2268 then '4 - 5lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 2721 then '5 - 6lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 3175 then '6 - 7lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 3628 then '7 - 8lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 4082 then '8 - 9lbs'
    when {{ market_name_expr }} = 'United States' and {{ weight_expr }} < 4536 then '9 - 10lbs'
    when {{ market_name_expr }} = 'United States' then '10+lbs'

    else 'Uncategorized'
end
{%- endmacro %}

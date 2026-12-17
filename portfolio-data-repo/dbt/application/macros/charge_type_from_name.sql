{#
    Normalises an Orb item or line name into a charge type.

    Strips a trailing market suffix, so "Bulk Fulfillment (AU)" and "Bulk
    Fulfillment (US)" are one charge type and the market is carried by the
    fact's own market_id instead. Anchored, so it only touches a trailing
    " (AU)" or " (US)": names like "Shipping Cost (US) - Two Day & Next Day"
    and "International Tariffs (AU -> US)" are left alone.

    Lives in a macro because two sources need the identical rule. The item
    catalogue supplies the name for a line the sync delivered; for a draft
    invoice, whose lines exist only in the API table, the line's own name is
    the only name there is. Two copies of this regex would drift and the
    charge types would quietly stop matching across the seam.
#}

{% macro charge_type_from_name(column) %}
    trim(regexp_replace({{ column }}, r' \((AU|US)\)$', ''))
{% endmacro %}

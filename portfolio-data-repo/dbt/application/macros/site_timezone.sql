{% macro site_timezone(timezone) -%}
coalesce(nullif({{ timezone }}, ''), 'UTC')
{%- endmacro %}

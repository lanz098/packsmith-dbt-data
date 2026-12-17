// includes/orb.js
// Fixed budget FX rate: AUD → USD. See orb_revenue_handover.md §8.
// If finance updates the rate, change it here — every _converted column
// in every Orb model pulls from this constant.
const FX_AUD_TO_USD = 0.65;

/**
 * Returns a SQL expression converting an amount to USD.
 * AUD amounts are multiplied by the budget rate; everything else
 * passes through unchanged (assumed USD-native).
 *
 * Usage in .sqlx:  ${orb.toUsd("r.amount", "inv.currency")} AS amount_converted
 */
function toUsd(amountExpr, currencyExpr) {
  return `CASE WHEN ${currencyExpr} = 'AUD' THEN ${amountExpr} * ${FX_AUD_TO_USD} ELSE ${amountExpr} END`;
}

module.exports = { FX_AUD_TO_USD, toUsd };

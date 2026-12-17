// definitions/sources/orb_declarations.js
// Declarations for Airbyte-landed Orb tables. These create NOTHING in
// BigQuery — they just register the raw tables so models can ${ref()} them.

const ORB_PROJECT = "acme_fulfillment";
const ORB_SCHEMAS = ["orb_us", "orb_au"];
const ORB_TABLES = [
  "invoice_metadata",
  "invoice_line_item_billing",
  "daily_line_item_revenue",
  "customer",
  "plan",
  "price",
  "item",
];

for (const schema of ORB_SCHEMAS) {
  for (const name of ORB_TABLES) {
    declare({ database: ORB_PROJECT, schema, name });
  }
}

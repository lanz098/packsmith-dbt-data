package main

import (
	"strings"
	"testing"
	"time"

	"github.com/orbcorp/orb-go/shared"
)

func TestFlatten(t *testing.T) {
	at := time.Date(2026, 9, 29, 0, 0, 0, 0, time.UTC)

	invoice := &shared.Invoice{
		ID:       "inv_1",
		Currency: "AUD",
		LineItems: []shared.InvoiceLineItem{
			{
				ID:     "li_1",
				Name:   "Regular Domestic Fulfillments",
				Amount: "17.98",
				SubLineItems: []shared.InvoiceLineItemsSubLineItem{
					{
						Amount:   "16.49",
						Quantity: 1,
						Name:     "Regular Domestic Fulfillments",
						Grouping: shared.SubLineItemGrouping{Key: "order_reference", Value: "#7001"},
					},
					{
						Amount:   "1.49",
						Quantity: 2,
						Name:     "Collateral Charges",
						Grouping: shared.SubLineItemGrouping{Key: "order_reference", Value: "#7002"},
					},
				},
			},
			{
				ID: "li_2",
				// No sub line items: contributes nothing rather than a row
				// with an empty grouping, which would look like a real charge
				// attributed to nothing.
				SubLineItems: []shared.InvoiceLineItemsSubLineItem{},
			},
		},
	}

	rows := flatten("orb_au", invoice, at)

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}

	first := rows[0]
	if first.OrbInstance != "orb_au" {
		t.Errorf("orb_instance = %q, want orb_au", first.OrbInstance)
	}
	if first.OrbInvoiceID != "inv_1" {
		t.Errorf("orb_invoice_id = %q, want inv_1", first.OrbInvoiceID)
	}
	if first.InvoiceLineItemID != "li_1" {
		t.Errorf("invoice_line_item_id = %q, want li_1", first.InvoiceLineItemID)
	}
	if first.GroupingKey != "order_reference" || first.GroupingValue != "#7001" {
		t.Errorf("grouping = %q/%q, want order_reference/#7001", first.GroupingKey, first.GroupingValue)
	}
	// Amount stays a string all the way to BigQuery, which parses it into
	// NUMERIC. Passing it through a float would lose exactness on money.
	if first.Amount != "16.49" {
		t.Errorf("amount = %q, want 16.49", first.Amount)
	}
	if first.Currency != "AUD" {
		t.Errorf("currency = %q, want AUD", first.Currency)
	}
	if !first.FetchedAt.Equal(at) {
		t.Errorf("fetched_at = %v, want %v", first.FetchedAt, at)
	}
	// Carried from the parent line on every group. For a draft invoice this
	// is the only description of the charge that exists anywhere, because the
	// sync writes no billing line for it.
	if first.LineName != "Regular Domestic Fulfillments" {
		t.Errorf("line_name = %q, want Regular Domestic Fulfillments", first.LineName)
	}
	if first.LineAmount != "17.98" {
		t.Errorf("line_amount = %q, want 17.98", first.LineAmount)
	}

	if rows[1].GroupingValue != "#7002" {
		t.Errorf("second row grouping value = %q, want #7002", rows[1].GroupingValue)
	}
}

// A sub line item with no grouping is still revenue and still belongs to the
// line; it simply cannot be attributed to a fulfillment. Dropping it here would
// make the recovered breakdown fail to sum back to the billed line.
func TestFlattenKeepsUngroupedSubLineItems(t *testing.T) {
	invoice := &shared.Invoice{
		ID:       "inv_2",
		Currency: "USD",
		LineItems: []shared.InvoiceLineItem{{
			ID: "li_3",
			SubLineItems: []shared.InvoiceLineItemsSubLineItem{{
				Amount:   "500.00",
				Quantity: 1,
				Name:     "Platform Fee",
			}},
		}},
	}

	rows := flatten("orb_us", invoice, time.Now())

	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].GroupingKey != "" || rows[0].GroupingValue != "" {
		t.Errorf("grouping = %q/%q, want empty", rows[0].GroupingKey, rows[0].GroupingValue)
	}
	if rows[0].Amount != "500.00" {
		t.Errorf("amount = %q, want 500.00", rows[0].Amount)
	}
}

// The insert names columns rather than relying on `select *`, because schema
// evolution appends to the target while outputSchema decides staging's order.
// This asserts the two cannot drift apart: every column the table has is named.
func TestColumnListCoversSchema(t *testing.T) {
	list := columnList()

	for _, f := range outputSchema() {
		if !strings.Contains(list, f.Name) {
			t.Errorf("column %q is in the schema but not in the insert column list", f.Name)
		}
	}

	if got, want := strings.Count(list, ",")+1, len(outputSchema()); got != want {
		t.Errorf("column list has %d entries, schema has %d", got, want)
	}
}

package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/orbcorp/orb-go"
	"github.com/orbcorp/orb-go/option"
	"github.com/orbcorp/orb-go/shared"
)

// fetchAll pulls each invoice and flattens its sub line items.
//
// Sequential on purpose. The worklist is a few dozen invoices and the job runs
// daily, so there is nothing to gain from concurrency worth the risk of
// tripping a rate limit on a billing API.
func fetchAll(ctx context.Context, cfg config, invoices []invoiceRef) ([]groupRow, int, error) {
	clients := make(map[string]*orb.Client, len(cfg.keys))
	for instance, key := range cfg.keys {
		clients[instance] = orb.NewClient(option.WithAPIKey(key))
	}

	fetchedAt := time.Now().UTC()
	var rows []groupRow
	empty := 0

	for _, ref := range invoices {
		client, ok := clients[ref.Instance]
		if !ok {
			return nil, 0, fmt.Errorf("no API key configured for instance %q", ref.Instance)
		}

		invoice, err := client.Invoices.Fetch(ctx, ref.InvoiceID)
		if err != nil {
			return nil, 0, fmt.Errorf("fetching invoice %s from %s: %w", ref.InvoiceID, ref.Instance, err)
		}

		found := flatten(ref.Instance, invoice, fetchedAt)
		rows = append(rows, found...)

		// An invoice that comes back with nothing is worth saying out loud
		// rather than leaving to be inferred from a row count. It is how we
		// would find out that the API withholds line items for some class of
		// invoice the way the sync does for drafts.
		if len(found) == 0 {
			empty++
			slog.Warn("invoice returned no sub line items",
				"instance", ref.Instance,
				"invoice_id", ref.InvoiceID,
				"status", string(invoice.Status),
				"line_items", len(invoice.LineItems))
			continue
		}

		slog.Info("fetched invoice",
			"instance", ref.Instance,
			"invoice_id", ref.InvoiceID,
			"status", string(invoice.Status),
			"line_items", len(invoice.LineItems),
			"groups", len(found))
	}

	return rows, empty, nil
}

// flatten turns one invoice into one row per sub line item.
//
// Kept separate from the fetch so it can be tested without an API: this is
// where a wrong field or a dropped grouping would quietly change what revenue
// is attributed to, and the failure would look like data rather than a bug.
func flatten(instance string, invoice *shared.Invoice, fetchedAt time.Time) []groupRow {
	var rows []groupRow

	for _, line := range invoice.LineItems {
		for _, sub := range line.SubLineItems {
			rows = append(rows, groupRow{
				OrbInstance:       instance,
				OrbInvoiceID:      invoice.ID,
				InvoiceLineItemID: line.ID,
				// Grouping is nullable. A sub line item without one slices the
				// line by something that is not a grouping key, and arrives
				// with an empty key rather than being absent.
				GroupingKey:   sub.Grouping.Key,
				GroupingValue: sub.Grouping.Value,
				Name:          sub.Name,
				Quantity:      sub.Quantity,
				Amount:        sub.Amount,
				Currency:      invoice.Currency,
				LineName:      line.Name,
				LineAmount:    line.Amount,
				FetchedAt:     fetchedAt,
			})
		}
	}

	return rows
}

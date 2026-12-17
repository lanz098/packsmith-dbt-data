package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
)

const tableName = "invoice_line_item_groups"

// invoiceRef identifies one invoice in one Orb workspace.
type invoiceRef struct {
	Instance  string
	InvoiceID string
}

// groupRow is one recovered sub line item: what a slice of a billed line was
// for, and which grouping value it belongs to. Shaped to match what
// stg_orb__billing_groups already produces from the sync, so the two can be
// unioned without reshaping either.
type groupRow struct {
	OrbInstance       string    `json:"orb_instance"`
	OrbInvoiceID      string    `json:"orb_invoice_id"`
	InvoiceLineItemID string    `json:"invoice_line_item_id"`
	GroupingKey       string    `json:"grouping_key"`
	GroupingValue     string    `json:"grouping_value"`
	Name              string    `json:"name"`
	Quantity          float64   `json:"quantity"`
	Amount            string    `json:"amount"`
	Currency          string    `json:"currency"`
	FetchedAt         time.Time `json:"fetched_at"`

	// The parent line, carried on every group.
	//
	// For a truncated line the sync already has these and this is redundant.
	// For a draft invoice it is the only source: the sync writes no billing
	// lines at all for a draft, so without them a recovered draft has groups
	// belonging to a line nothing else describes -- no charge name, nothing to
	// reconcile the groups against.
	LineName   string `json:"line_name"`
	LineAmount string `json:"line_amount"`
}

type warehouse struct {
	client *bigquery.Client
	cfg    config
}

func newWarehouse(ctx context.Context, cfg config) (*warehouse, error) {
	client, err := bigquery.NewClient(ctx, cfg.project)
	if err != nil {
		return nil, err
	}
	client.Location = cfg.location
	return &warehouse{client: client, cfg: cfg}, nil
}

func (w *warehouse) Close() error { return w.client.Close() }

func (w *warehouse) table() *bigquery.Table {
	return w.client.Dataset(w.cfg.dataset).Table(tableName)
}

// Amount is NUMERIC because it is money and arrives from Orb as an exact
// decimal string. Quantity is FLOAT64 because the API gives a float, and
// widening it to NUMERIC would dress a float up as something exact.
func outputSchema() bigquery.Schema {
	return bigquery.Schema{
		{Name: "orb_instance", Type: bigquery.StringFieldType, Required: true},
		{Name: "orb_invoice_id", Type: bigquery.StringFieldType, Required: true},
		{Name: "invoice_line_item_id", Type: bigquery.StringFieldType, Required: true},
		{Name: "grouping_key", Type: bigquery.StringFieldType},
		{Name: "grouping_value", Type: bigquery.StringFieldType},
		{Name: "name", Type: bigquery.StringFieldType},
		{Name: "quantity", Type: bigquery.FloatFieldType},
		{Name: "amount", Type: bigquery.NumericFieldType},
		{Name: "currency", Type: bigquery.StringFieldType},
		{Name: "line_name", Type: bigquery.StringFieldType},
		{Name: "line_amount", Type: bigquery.NumericFieldType},
		{Name: "fetched_at", Type: bigquery.TimestampFieldType, Required: true},
	}
}

// ensureTable creates the output table, or adds any column it is missing.
//
// Creating-only was a bug: a column added to outputSchema never reached a
// table that already existed, so the first run after one was added failed on
// a table that could not hold it. Adding nullable columns is a permitted
// relaxation in BigQuery, and appending to the existing schema rather than
// replacing it means a column this code no longer knows about is left alone
// instead of being dropped.
// columnList names every column explicitly for the insert.
//
// `select *` matched staging to target by POSITION. A column appended to the
// target -- which is what schema evolution does -- lands at the end, while in
// staging it sits wherever outputSchema puts it. The two orders diverge on the
// first added column, and positional mapping then writes each value into the
// wrong field: a type error if you are lucky, silent corruption if the types
// happen to line up.
func columnList() string {
	names := make([]string, 0, len(outputSchema()))
	for _, f := range outputSchema() {
		names = append(names, f.Name)
	}
	return strings.Join(names, ", ")
}

func (w *warehouse) ensureTable(ctx context.Context) error {
	t := w.table()

	meta, err := t.Metadata(ctx)
	if err == nil {
		have := make(map[string]bool, len(meta.Schema))
		for _, f := range meta.Schema {
			have[f.Name] = true
		}

		schema := meta.Schema
		for _, f := range outputSchema() {
			if have[f.Name] {
				continue
			}
			added := *f
			// A column added to a populated table cannot be required: the
			// rows already there have no value for it.
			added.Required = false
			schema = append(schema, &added)
		}

		if len(schema) == len(meta.Schema) {
			return nil
		}

		slog.Info("adding columns to output table", "columns", len(schema)-len(meta.Schema))
		_, err = t.Update(ctx, bigquery.TableMetadataToUpdate{Schema: schema}, meta.ETag)
		return err
	}

	return t.Create(ctx, &bigquery.TableMetadata{
		Schema:      outputSchema(),
		Description: "Invoice line item groups fetched from the Orb API, for lines the sync truncated.",
		// Queried by invoice and by line item, never by date, so clustering
		// earns more here than partitioning would.
		Clustering: &bigquery.Clustering{Fields: []string{"orb_instance", "orb_invoice_id"}},
	})
}

// worklist finds the invoices this job needs to fetch.
//
// Two kinds, for two different reasons.
//
// DRAFTS. The sync writes no billing lines at all for a draft invoice --
// confirmed across every invoice in the warehouse: 142 drafts with zero lines,
// 280 non-drafts all with lines. The header syncs, the contents do not. So a
// draft's line items exist only here. They are refetched every run rather than
// once, because a draft is mutable until it is issued and last run's numbers
// are not this run's.
//
// TRUNCATED LINES. An issued invoice whose breakdown Orb withheld past its
// group limit. Truncation is not flagged, so it is inferred: a line with no
// usable breakdown but real volume must have had groups, because a charge
// billing thousands of orders cannot genuinely have none. That is the same
// rule stg_orb__billing_groups applies, and the two have to agree.
//
// "No usable breakdown" is three shapes, not one. Orb writes a withheld
// breakdown as a SQL NULL, as the JSON null value, and -- discovered when the
// backlog of drafts was issued -- as an EMPTY ARRAY. The third was the
// expensive one: 297 lines worth $552k arrived that way and were read as
// genuinely ungrouped, so their revenue was attributed to the organization
// instead of to the orders behind it. One of them billed 13,872 units.
//
// quantity > 1 is what separates the three shapes from a flat charge that
// honestly has no groups. Nearly 25,000 lines carry an empty array and a
// quantity of one; those are platform fees and are not truncated.
//
// Issued invoices are immutable, so those are fetched once and refetched only
// if the source has touched them lately. Without that the worklist would
// refetch every invoice ever truncated, every day, forever.
func (w *warehouse) worklist(ctx context.Context) ([]invoiceRef, error) {
	q := w.client.Query(fmt.Sprintf(`
        with drafts as (
            select 'orb_us' as orb_instance, id as invoice_id
            from `+"`%[1]s.orb_us.invoice_metadata`"+`
            where status = 'draft' and deleted_at is null
            union all
            select 'orb_au' as orb_instance, id
            from `+"`%[1]s.orb_au.invoice_metadata`"+`
            where status = 'draft' and deleted_at is null
        ),

        truncated as (
            select 'orb_us' as orb_instance, invoice_id, updated_at
            from `+"`%[1]s.orb_us.invoice_line_item_billing`"+`
            where (
                    sub_line_items is null
                    or to_json_string(sub_line_items) = 'null'
                    or coalesce(array_length(json_query_array(sub_line_items)), 0) = 0
                )
                and quantity > 1
            union all
            select 'orb_au' as orb_instance, invoice_id, updated_at
            from `+"`%[1]s.orb_au.invoice_line_item_billing`"+`
            where (
                    sub_line_items is null
                    or to_json_string(sub_line_items) = 'null'
                    or coalesce(array_length(json_query_array(sub_line_items)), 0) = 0
                )
                and quantity > 1
        ),

        recovered as (
            select distinct orb_instance, orb_invoice_id
            from `+"`%[1]s.%[2]s.%[3]s`"+`
        ),

        truncated_to_fetch as (
            select distinct t.orb_instance, t.invoice_id
            from truncated as t
            left join recovered as r
                on t.orb_instance = r.orb_instance
                    and t.invoice_id = r.orb_invoice_id
            where r.orb_invoice_id is null
                or t.updated_at >= timestamp_sub(current_timestamp(), interval 30 day)
        )

        select orb_instance, invoice_id from drafts
        union distinct
        select orb_instance, invoice_id from truncated_to_fetch
    `, w.cfg.project, w.cfg.dataset, tableName))

	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}

	var refs []invoiceRef
	for {
		var row struct {
			OrbInstance string `bigquery:"orb_instance"`
			InvoiceID   string `bigquery:"invoice_id"`
		}
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		refs = append(refs, invoiceRef{Instance: row.OrbInstance, InvoiceID: row.InvoiceID})
	}

	return refs, nil
}

// replace swaps in the fetched rows for the invoices they came from.
//
// Delete-then-insert rather than append: an invoice can be amended, and a
// second fetch has to supersede the first rather than double it. Both
// statements run in one transaction so a failure between them cannot leave an
// invoice with no breakdown at all -- which would read downstream as a
// correctly-attributed invoice worth nothing.
//
// The delete is keyed on the invoices FETCHED, not on the rows staged. Those
// differ whenever an invoice comes back with fewer groups than last time, or
// none -- which drafts can, being mutable. Keying on the staged rows would
// leave the previous run's groups behind for exactly the invoices most likely
// to have changed.
func (w *warehouse) replace(ctx context.Context, invoices []invoiceRef, rows []groupRow) error {
	staging, err := w.loadStaging(ctx, rows)
	if err != nil {
		return fmt.Errorf("staging rows: %w", err)
	}

	target := fmt.Sprintf("%s.%s.%s", w.cfg.project, w.cfg.dataset, tableName)
	stagingRef := fmt.Sprintf("%s.%s.%s", w.cfg.project, w.cfg.dataset, staging)

	type fetchedKey struct {
		Instance  string `bigquery:"instance"`
		InvoiceID string `bigquery:"invoice_id"`
	}
	keys := make([]fetchedKey, 0, len(invoices))
	for _, inv := range invoices {
		keys = append(keys, fetchedKey{Instance: inv.Instance, InvoiceID: inv.InvoiceID})
	}

	q := w.client.Query(fmt.Sprintf(`
        begin transaction;

        delete from `+"`%[1]s`"+` as t
        where exists (
            select 1 from unnest(@fetched) as f
            where f.instance = t.orb_instance
                and f.invoice_id = t.orb_invoice_id
        );

        insert into `+"`%[1]s`"+` (%[3]s)
        select %[3]s from `+"`%[2]s`"+`;

        commit transaction;
    `, target, stagingRef, columnList()))

	q.Parameters = []bigquery.QueryParameter{{Name: "fetched", Value: keys}}

	job, err := q.Run(ctx)
	if err != nil {
		return err
	}
	status, err := job.Wait(ctx)
	if err != nil {
		return err
	}
	return status.Err()
}

// loadStaging writes the rows to a short-lived table and returns its name. The
// expiry is what cleans it up: an explicit drop would be skipped by a crash
// between the load and the merge.
func (w *warehouse) loadStaging(ctx context.Context, rows []groupRow) (string, error) {
	name := fmt.Sprintf("_incoming_%d", time.Now().UTC().UnixNano())

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return "", err
		}
	}

	source := bigquery.NewReaderSource(&buf)
	source.SourceFormat = bigquery.JSON
	source.Schema = outputSchema()

	staging := w.client.Dataset(w.cfg.dataset).Table(name)
	if err := staging.Create(ctx, &bigquery.TableMetadata{
		Schema:         outputSchema(),
		ExpirationTime: time.Now().Add(6 * time.Hour),
	}); err != nil {
		return "", err
	}

	loader := staging.LoaderFrom(source)
	loader.WriteDisposition = bigquery.WriteTruncate

	job, err := loader.Run(ctx)
	if err != nil {
		return "", err
	}
	status, err := job.Wait(ctx)
	if err != nil {
		return "", err
	}
	return name, status.Err()
}

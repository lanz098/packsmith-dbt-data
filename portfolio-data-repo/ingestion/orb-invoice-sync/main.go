// Command orb-invoice-sync recovers the invoice breakdown that Orb's data sync
// drops.
//
// Orb's sync writes sub_line_items as null once a line carries more than 500
// groups. The lines that trips are the highest-volume ones, so the breakdown
// missing from BigQuery is the breakdown that matters: without it, the majority
// of billed revenue cannot be attributed to the fulfillment that earned it.
// Only the sync is capped -- the API returns the groups in full -- so this job
// asks BigQuery which lines arrived truncated and fetches just those invoices.
//
// It is deliberately not a second sync. Everything the sync delivers correctly
// is left alone.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type config struct {
	project  string
	dataset  string
	location string
	keys     map[string]string // orb_instance -> API key
}

func loadConfig() (config, error) {
	c := config{
		project:  os.Getenv("ORB_SYNC_PROJECT"),
		dataset:  os.Getenv("ORB_SYNC_DATASET"),
		location: os.Getenv("ORB_SYNC_LOCATION"),
		keys:     map[string]string{},
	}

	for _, v := range []struct{ name, value string }{
		{"ORB_SYNC_PROJECT", c.project},
		{"ORB_SYNC_DATASET", c.dataset},
		{"ORB_SYNC_LOCATION", c.location},
	} {
		if v.value == "" {
			return c, fmt.Errorf("%s is not set", v.name)
		}
	}

	// Keyed by the same orb_instance values the warehouse uses, because an
	// invoice can only be fetched from the workspace that issued it.
	for instance, env := range map[string]string{
		"orb_us": "ORB_API_KEY_US",
		"orb_au": "ORB_API_KEY_AU",
	} {
		key := os.Getenv(env)
		if key == "" {
			return c, fmt.Errorf("%s is not set", env)
		}
		c.keys[instance] = key
	}

	return c, nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(context.Background()); err != nil {
		slog.Error("orb-invoice-sync failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	started := time.Now()

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	wh, err := newWarehouse(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connecting to BigQuery: %w", err)
	}
	defer wh.Close()

	// Before the worklist query, which reads this table to decide what has
	// already been recovered.
	if err := wh.ensureTable(ctx); err != nil {
		return fmt.Errorf("ensuring output table: %w", err)
	}

	invoices, err := wh.worklist(ctx)
	if err != nil {
		return fmt.Errorf("building worklist: %w", err)
	}

	if len(invoices) == 0 {
		slog.Info("nothing to fetch", "duration", time.Since(started).String())
		return nil
	}

	slog.Info("fetching invoices", "count", len(invoices))

	rows, empty, err := fetchAll(ctx, cfg, invoices)
	if err != nil {
		return err
	}

	// A fetch that returned nothing is not success. The worklist named lines
	// that are truncated in the sync, so the API should have groups for them;
	// zero rows means the assumption this job rests on has stopped holding,
	// and silently writing nothing would hide that.
	if len(rows) == 0 {
		return fmt.Errorf("fetched %d invoices and found no sub line items", len(invoices))
	}

	if err := wh.replace(ctx, invoices, rows); err != nil {
		return fmt.Errorf("writing rows: %w", err)
	}

	slog.Info("done",
		"invoices", len(invoices),
		"invoices_without_sub_line_items", empty,
		"rows", len(rows),
		"duration", time.Since(started).String())

	return nil
}

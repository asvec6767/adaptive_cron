package main

import (
	"testing"

	"adaptive-cron/internal/app"
	"adaptive-cron/internal/config"
	"adaptive-cron/internal/features"
)

func TestApplyFeatureFlags(t *testing.T) {
	cfg, err := config.LoadConfig("lite", "")
	if err != nil {
		t.Fatal(err)
	}
	application, err := app.NewApp(cfg, func(_ *app.App) error {
		applyFeatureFlags(features.FlagTransportREST, features.FlagTransportInMemory)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	flags := application.GetFeatures()
	if flags[features.FlagTransportInMemory].Enabled || !flags[features.FlagTransportREST].Enabled {
		t.Fatal("transport feature overrides were not applied")
	}
}

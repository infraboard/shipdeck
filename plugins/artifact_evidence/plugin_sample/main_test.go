package main

import "testing"

func TestPluginMetricsJSON(t *testing.T) {
	got, err := pluginMetrics(`{"items":2,"ok":true}`)
	if err != nil || got["items"].(float64) != 2 {
		t.Fatalf("unexpected metrics: %+v err=%v", got, err)
	}
	if _, err := pluginMetrics(`not-json`); err == nil {
		t.Fatal("invalid metrics JSON must be rejected")
	}
}

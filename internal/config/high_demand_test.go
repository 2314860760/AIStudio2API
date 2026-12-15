package config

import "testing"

// TestHighDemandSettings 核对高负载重试设置的出厂值、.env 读写与无效值回退默认
func TestHighDemandSettings(t *testing.T) {
	cfg := Default()
	if cfg.HighDemandRetries != DefaultHighDemandRetries || cfg.HighDemandRetryDelay != DefaultHighDemandRetryDelay {
		t.Fatalf("默认值 = %d/%d", cfg.HighDemandRetries, cfg.HighDemandRetryDelay)
	}
	path := writeTestEnv(t, "HIGH_DEMAND_RETRIES=5\nHIGH_DEMAND_RETRY_DELAY=0\n")
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.HighDemandRetries != 5 || loaded.HighDemandRetryDelay != 0 {
		t.Fatalf("loaded = %d/%d", loaded.HighDemandRetries, loaded.HighDemandRetryDelay)
	}
	if err := loaded.Save(path); err != nil {
		t.Fatal(err)
	}
	if got := readTestEnv(t, path); got != "HIGH_DEMAND_RETRIES=5\nHIGH_DEMAND_RETRY_DELAY=0\n" {
		t.Fatalf(".env = %q", got)
	}
	bad := writeTestEnv(t, "HIGH_DEMAND_RETRIES=-1\nHIGH_DEMAND_RETRY_DELAY=abc\n")
	fallback, err := Load(bad)
	if err != nil {
		t.Fatal(err)
	}
	if fallback.HighDemandRetries != DefaultHighDemandRetries || fallback.HighDemandRetryDelay != DefaultHighDemandRetryDelay {
		t.Fatalf("无效值未回退默认: %d/%d", fallback.HighDemandRetries, fallback.HighDemandRetryDelay)
	}
}

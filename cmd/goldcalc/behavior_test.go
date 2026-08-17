package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"goldcalc/internal/config"
)

func TestReportsHonorSeedWhenCacheEnabled(t *testing.T) {
	cfg := config.Default()
	cfg.PricesFile = filepath.Join("..", "..", "examples", "sample_prices.csv")
	cfg.CacheDir = filepath.Join(t.TempDir(), "cache")
	cfg.UseCache = true
	cfg.SimPaths = 100
	cfg.SimDays = 25
	cfg.MAPeriod = 5

	cfg.SimSeed = 11
	cfg.OutputFile = filepath.Join(t.TempDir(), "first.txt")
	if err := run(&cfg); err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	first, err := os.ReadFile(cfg.OutputFile)
	if err != nil {
		t.Fatal(err)
	}

	cfg.SimSeed = 12
	cfg.OutputFile = filepath.Join(t.TempDir(), "second.txt")
	if err := run(&cfg); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	second, err := os.ReadFile(cfg.OutputFile)
	if err != nil {
		t.Fatal(err)
	}

	withoutTiming := func(report []byte) string {
		text := strings.TrimSuffix(string(report), "\n")
		lines := strings.Split(text, "\n")
		if len(lines) > 0 {
			lines = lines[:len(lines)-1]
		}
		return strings.Join(lines, "\n")
	}
	if withoutTiming(first) == withoutTiming(second) {
		t.Fatal("changing the simulation seed did not change the cached report")
	}
}

package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Listen            string   `json:"listen"`
	Child             []string `json:"child"`
	Delta             float64  `json:"delta"`
	DeltaFrozen       bool     `json:"delta_frozen"`
	GraceMS           int      `json:"grace_ms"`
	LedgerPath        string   `json:"ledger_path"`
	Class             string   `json:"class"`
	CalibrateClaim    float64  `json:"calibrate_claim"`
	CalibrateSleepMS  int      `json:"calibrate_sleep_ms"`
	CalibrateRepeats  int      `json:"calibrate_repeats"`
	CalibrateTool     string   `json:"calibrate_tool"`
	EmptyTool         string   `json:"empty_tool"`
	UnseenFreezeOnIsolation bool `json:"unseen_freeze_on_isolation"`
	MintOnIsolation         bool `json:"mint_on_isolation"`
	MintCostMS              int            `json:"mint_cost_ms"`
	RequirePeerSig          bool           `json:"require_peer_sig"`
	EmptyArgs               map[string]any `json:"empty_args,omitempty"`
	CalibrateArgs           map[string]any `json:"calibrate_args,omitempty"`
	PoolSize                int            `json:"pool_size"`
}

func Default() Config {
	return Config{
		Listen:           "127.0.0.1:8787",
		Child:            []string{"./demo-server"},
		GraceMS:          50,
		LedgerPath:       "ledger.json",
		Class:            "mcp",
		CalibrateClaim:   0.050,
		CalibrateSleepMS: 50,
		CalibrateRepeats: 200,
		CalibrateTool:    "work",
		EmptyTool:        "ping",
		MintCostMS:       200,
		PoolSize:         1,
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, err
	}
	if cfg.Listen == "" {
		cfg.Listen = "127.0.0.1:8787"
	}
	if cfg.GraceMS <= 0 {
		cfg.GraceMS = 50
	}
	if cfg.LedgerPath == "" {
		cfg.LedgerPath = "ledger.json"
	}
	if cfg.Class == "" {
		cfg.Class = "mcp"
	}
	if cfg.CalibrateClaim <= 0 {
		cfg.CalibrateClaim = 0.050
	}
	if cfg.CalibrateSleepMS <= 0 {
		cfg.CalibrateSleepMS = 50
	}
	if cfg.CalibrateRepeats <= 0 {
		cfg.CalibrateRepeats = 200
	}
	if cfg.CalibrateTool == "" {
		cfg.CalibrateTool = "work"
	}
	if cfg.EmptyTool == "" {
		cfg.EmptyTool = "ping"
	}
	if cfg.MintCostMS <= 0 {
		cfg.MintCostMS = 200
	}
	if cfg.PoolSize <= 0 {
		cfg.PoolSize = 1
	}
	if len(cfg.Child) == 0 {
		return cfg, fmt.Errorf("child command is empty")
	}
	return cfg, nil
}

func Save(path string, cfg Config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

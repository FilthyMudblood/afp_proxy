package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"afp-proxy/internal/calibrate"
	"afp-proxy/internal/config"
	"afp-proxy/internal/identity"
	"afp-proxy/internal/ledger"
	"afp-proxy/internal/proxy"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "calibrate":
		os.Exit(cmdCalibrate(os.Args[2:]))
	case "serve":
		os.Exit(cmdServe(os.Args[2:]))
	case "status":
		os.Exit(cmdStatus(os.Args[2:]))
	case "pardon":
		os.Exit(cmdPardon(os.Args[2:]))
	case "keygen":
		os.Exit(cmdKeygen(os.Args[2:]))
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "usage: afp-proxy calibrate|serve|status|pardon|keygen [flags]\n")
}

func cmdCalibrate(args []string) int {
	fs := flag.NewFlagSet("calibrate", flag.ExitOnError)
	cfgPath := fs.String("config", "afp-proxy.json", "config path")
	outDir := fs.String("out", "raw/calibrate", "raw output directory")
	_ = fs.Parse(args)
	cfg, err := loadOrInit(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	sum, err := calibrate.Run(cfg, *outDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cfg.Delta = sum.Delta
	cfg.DeltaFrozen = true
	if err := config.Save(*cfgPath, cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("frozen_delta %.6f\n", cfg.Delta)
	fmt.Printf("complete_p99 %.6f\n", sum.CompleteP99)
	fmt.Printf("empty_p99 %.6f\n", sum.EmptyP99)
	return 0
}

func cmdServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfgPath := fs.String("config", "afp-proxy.json", "config path")
	ungoverned := fs.Bool("ungoverned", false, "forward tools/call with no gate or abort")
	_ = fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if !*ungoverned && !cfg.DeltaFrozen {
		fmt.Fprintln(os.Stderr, "delta is not frozen; run afp-proxy calibrate")
		return 1
	}
	store, err := ledger.Open(cfg.LedgerPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	srv := proxy.New(cfg, store, *ungoverned)
	if err := srv.StartChild(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer srv.Close()
	fmt.Printf("listen %s ungoverned=%v delta=%.6f\n", cfg.Listen, *ungoverned, cfg.Delta)
	if err := http.ListenAndServe(cfg.Listen, srv.Handler()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdStatus(args []string) int {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	cfgPath := fs.String("config", "afp-proxy.json", "config path")
	_ = fs.Parse(args)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	store, err := ledger.Open(cfg.LedgerPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	snap := store.Snapshot()
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(snap)
	return 0
}

func cmdPardon(args []string) int {
	fs := flag.NewFlagSet("pardon", flag.ExitOnError)
	cfgPath := fs.String("config", "afp-proxy.json", "config path")
	key := fs.String("key", "", "identity key")
	_ = fs.Parse(args)
	if *key == "" {
		fmt.Fprintln(os.Stderr, "missing --key")
		return 1
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	store, err := ledger.Open(cfg.LedgerPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	acc := store.Pardon(*key, cfg.Class)
	fmt.Printf("pardoned key=%s v=%.4f\n", acc.K, acc.V)
	return 0
}

func cmdKeygen(args []string) int {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("out", "", "optional file prefix for public/private hex")
	_ = fs.Parse(args)
	s, err := identity.Generate()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	pub := identity.KeyID(s.Public)
	priv := hex.EncodeToString(s.Private)
	fmt.Printf("public %s\nprivate %s\n", pub, priv)
	if *out != "" {
		_ = os.WriteFile(*out+".pub", []byte(pub+"\n"), 0o644)
		_ = os.WriteFile(*out+".key", []byte(priv+"\n"), 0o600)
	}
	return 0
}

func loadOrInit(path string) (config.Config, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		cfg := config.Default()
		if err := config.Save(path, cfg); err != nil {
			return cfg, err
		}
		return cfg, nil
	}
	return config.Load(path)
}

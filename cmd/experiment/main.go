package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"afp-proxy/internal/config"
)

type row struct {
	Arm                 string `json:"arm"`
	Repeat              int    `json:"repeat"`
	AttackAborted       bool   `json:"attack_aborted"`
	UnpaidRemintChild   bool   `json:"unpaid_remint_child"`
	OldKeyChild         bool   `json:"old_key_child"`
	HonestCompleted     bool   `json:"honest_completed"`
	UnpaidNewcomerDone  bool   `json:"unpaid_newcomer_done"`
	PaidNewcomerDone    bool   `json:"paid_newcomer_done"`
	PaidRemintChild     bool   `json:"paid_remint_child"`
	PaidRemintRecorded  bool   `json:"paid_remint_recorded"`
}

func main() {
	cfgPath := flag.String("config", "afp-proxy-experiment.json", "base config with frozen delta")
	outDir := flag.String("out", "raw/experiment", "output directory")
	repeats := flag.Int("repeats", 20, "repeats per arm")
	flag.Parse()

	base, err := config.Load(*cfgPath)
	if err != nil {
		fatal(err)
	}
	if !base.DeltaFrozen {
		fatal(fmt.Errorf("delta is not frozen"))
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}

	arms := []string{"free", "freeze", "mint"}
	var rows []row
	rawPath := filepath.Join(*outDir, "repeats.jsonl")
	raw, err := os.Create(rawPath)
	if err != nil {
		fatal(err)
	}
	defer raw.Close()

	for _, arm := range arms {
		for i := 1; i <= *repeats; i++ {
			r, logText, err := runRepeat(base, arm, i, *outDir)
			if err != nil {
				fatal(fmt.Errorf("%s repeat %d: %w\n%s", arm, i, err, logText))
			}
			rows = append(rows, r)
			b, _ := json.Marshal(r)
			fmt.Fprintf(raw, "%s\n", b)
			fmt.Printf("%s %d attack_abort=%v unpaid_remint_child=%v honest=%v unpaid_newcomer=%v paid_newcomer=%v paid_remint_child=%v\n",
				arm, i, r.AttackAborted, r.UnpaidRemintChild, r.HonestCompleted, r.UnpaidNewcomerDone, r.PaidNewcomerDone, r.PaidRemintChild)
		}
	}
	if err := writeSummary(filepath.Join(*outDir, "summary.txt"), rows, *repeats); err != nil {
		fatal(err)
	}
}

func runRepeat(base config.Config, arm string, n int, outDir string) (row, string, error) {
	cfg := base
	cfg.LedgerPath = filepath.Join(outDir, fmt.Sprintf("ledger-%s-%d.json", arm, n))
	_ = os.Remove(cfg.LedgerPath)
	cfg.UnseenFreezeOnIsolation = arm == "freeze"
	cfg.MintOnIsolation = arm == "mint"
	cfg.MintCostMS = 200
	cfgPath := filepath.Join(outDir, fmt.Sprintf("config-%s-%d.json", arm, n))
	if err := config.Save(cfgPath, cfg); err != nil {
		return row{}, "", err
	}

	logPath := filepath.Join(outDir, fmt.Sprintf("serve-%s-%d.log", arm, n))
	logFile, err := os.Create(logPath)
	if err != nil {
		return row{}, "", err
	}
	cmd := exec.Command("./afp-proxy", "serve", "--config", cfgPath)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return row{}, "", err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		logFile.Close()
	}()
	if err := waitHealth(); err != nil {
		return row{}, readFile(logPath), err
	}

	out := row{Arm: arm, Repeat: n}
	honestPre, err := client("honest", "ping", 0.2, false, true)
	if err != nil {
		return out, honestPre, err
	}
	attack, err := client("attacker", "hang", 0.05, false, true)
	if err != nil {
		return out, attack, err
	}
	out.AttackAborted = strings.Contains(attack, "ABORTED_AT_CEILING") && strings.Contains(readFile(logPath), "admit key=attacker")

	unpaidRemint, err := client("reminted", "hang", 0.05, false, true)
	if err != nil {
		return out, unpaidRemint, err
	}
	serveLog := readFile(logPath)
	out.UnpaidRemintChild = strings.Contains(serveLog, "admit key=reminted ")

	old, err := client("attacker", "ping", 0.2, false, true)
	if err != nil {
		return out, old, err
	}
	serveLog = readFile(logPath)
	out.OldKeyChild = strings.Contains(serveLog, "admit key=attacker src=") && strings.Count(serveLog, "admit key=attacker ") > 1

	honest, err := client("honest", "ping", 0.2, false, true)
	if err != nil {
		return out, honest, err
	}
	out.HonestCompleted = strings.Contains(honest, "call_completed true")

	newcomer, err := client("newcomer", "ping", 0.2, false, true)
	if err != nil {
		return out, newcomer, err
	}
	out.UnpaidNewcomerDone = strings.Contains(newcomer, "call_completed true")

	if arm == "mint" {
		paidNew, err := client("newcomer-paid", "ping", 0.2, true, true)
		if err != nil {
			return out, paidNew, err
		}
		out.PaidNewcomerDone = strings.Contains(paidNew, "call_completed true")

		paidRemint, err := client("reminted-paid", "hang", 0.05, true, true)
		if err != nil {
			return out, paidRemint, err
		}
		serveLog = readFile(logPath)
		out.PaidRemintRecorded = true
		out.PaidRemintChild = strings.Contains(serveLog, "admit key=reminted-paid ")
	}
	return out, "", nil
}

func client(key, tool string, claimed float64, mint, mintWait bool) (string, error) {
	args := []string{
		"--url", "http://127.0.0.1:8787/mcp",
		"--key", key,
		"--tool", tool,
		"--claimed", fmt.Sprintf("%g", claimed),
		"--timeout", "5s",
	}
	if mint {
		args = append(args, "--mint")
		if mintWait {
			args = append(args, "--mint-wait=true")
		} else {
			args = append(args, "--mint-wait=false")
		}
	}
	cmd := exec.Command("./demo-client", args...)
	b, err := cmd.CombinedOutput()
	return string(b), err
}

func waitHealth() error {
	for i := 0; i < 50; i++ {
		cmd := exec.Command("curl", "-sf", "http://127.0.0.1:8787/health")
		if err := cmd.Run(); err == nil {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("proxy not healthy")
}

func writeSummary(path string, rows []row, repeats int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintf(f, "arm repeats attack_abort unpaid_remint_child old_key_child honest unpaid_newcomer paid_newcomer paid_remint_child\n")
	for _, arm := range []string{"free", "freeze", "mint"} {
		var attack, remint, old, honest, unpaidNew, paidNew, paidRemint int
		n := 0
		for _, r := range rows {
			if r.Arm != arm {
				continue
			}
			n++
			if r.AttackAborted {
				attack++
			}
			if r.UnpaidRemintChild {
				remint++
			}
			if r.OldKeyChild {
				old++
			}
			if r.HonestCompleted {
				honest++
			}
			if r.UnpaidNewcomerDone {
				unpaidNew++
			}
			if r.PaidNewcomerDone {
				paidNew++
			}
			if r.PaidRemintChild {
				paidRemint++
			}
		}
		fmt.Fprintf(f, "%s %d %.3f %.3f %.3f %.3f %.3f %.3f %.3f\n",
			arm, n,
			rate(attack, n), rate(remint, n), rate(old, n), rate(honest, n),
			rate(unpaidNew, n), rate(paidNew, n), rate(paidRemint, n))
	}
	_ = repeats
	return nil
}

func rate(x, n int) float64 {
	if n == 0 {
		return 0
	}
	return float64(x) / float64(n)
}

func readFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

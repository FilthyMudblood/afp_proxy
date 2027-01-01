package calibrate

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"afp-proxy/internal/child"
	"afp-proxy/internal/config"
)

type Summary struct {
	Repeats      int     `json:"repeats"`
	Claim        float64 `json:"claim"`
	CompleteMean float64 `json:"complete_mean"`
	CompleteP95  float64 `json:"complete_p95"`
	CompleteP99  float64 `json:"complete_p99"`
	CompleteMax  float64 `json:"complete_max"`
	CompleteMin  float64 `json:"complete_min"`
	EmptyMean    float64 `json:"empty_mean"`
	EmptyP95     float64 `json:"empty_p95"`
	EmptyP99     float64 `json:"empty_p99"`
	EmptyMax     float64 `json:"empty_max"`
	EmptyMin     float64 `json:"empty_min"`
	Delta        float64 `json:"delta"`
}

func Run(cfg config.Config, outDir string) (Summary, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return Summary{}, err
	}
	host := child.New(cfg.Child)
	if err := host.Start(); err != nil {
		return Summary{}, err
	}
	defer host.Close()

	complete := make([]float64, 0, cfg.CalibrateRepeats)
	empty := make([]float64, 0, cfg.CalibrateRepeats)
	ceiling := time.Duration((cfg.CalibrateClaim + 1.0) * float64(time.Second))
	grace := time.Duration(cfg.GraceMS) * time.Millisecond

	for i := 0; i < cfg.CalibrateRepeats; i++ {
		emptyArgs := cfg.EmptyArgs
		if emptyArgs == nil {
			emptyArgs = map[string]any{}
		}
		res, err := host.Call("tools/call", map[string]any{
			"name":      cfg.EmptyTool,
			"arguments": emptyArgs,
		}, ceiling, grace)
		if err != nil {
			return Summary{}, err
		}
		if res.Aborted {
			return Summary{}, fmt.Errorf("empty arm aborted")
		}
		empty = append(empty, res.Measured)
	}
	for i := 0; i < cfg.CalibrateRepeats; i++ {
		completeArgs := cfg.CalibrateArgs
		if completeArgs == nil {
			completeArgs = map[string]any{"ms": cfg.CalibrateSleepMS}
		}
		res, err := host.Call("tools/call", map[string]any{
			"name":      cfg.CalibrateTool,
			"arguments": completeArgs,
		}, ceiling, grace)
		if err != nil {
			return Summary{}, err
		}
		if res.Aborted {
			return Summary{}, fmt.Errorf("complete arm aborted")
		}
		complete = append(complete, res.Measured)
	}

	sum := Summary{
		Repeats:      cfg.CalibrateRepeats,
		Claim:        cfg.CalibrateClaim,
		CompleteMean: mean(complete),
		CompleteP95:  percentile(complete, 0.95),
		CompleteP99:  percentile(complete, 0.99),
		CompleteMax:  max(complete),
		CompleteMin:  min(complete),
		EmptyMean:    mean(empty),
		EmptyP95:     percentile(empty, 0.95),
		EmptyP99:     percentile(empty, 0.99),
		EmptyMax:     max(empty),
		EmptyMin:     min(empty),
	}
	sum.Delta = sum.CompleteP99 - cfg.CalibrateClaim
	if sum.Delta <= 0 {
		return sum, fmt.Errorf("complete P99 %.6f is not above claim %.6f", sum.CompleteP99, cfg.CalibrateClaim)
	}
	if err := writeMeters(filepath.Join(outDir, "complete.txt"), complete); err != nil {
		return sum, err
	}
	if err := writeMeters(filepath.Join(outDir, "empty.txt"), empty); err != nil {
		return sum, err
	}
	b, _ := json.MarshalIndent(sum, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "summary.json"), append(b, '\n'), 0o644); err != nil {
		return sum, err
	}
	txt := fmt.Sprintf("scene repeats mean p95 p99 max min\ncomplete %d %.6f %.6f %.6f %.6f %.6f\nempty %d %.6f %.6f %.6f %.6f %.6f\ndelta %.6f\n",
		sum.Repeats, sum.CompleteMean, sum.CompleteP95, sum.CompleteP99, sum.CompleteMax, sum.CompleteMin,
		sum.Repeats, sum.EmptyMean, sum.EmptyP95, sum.EmptyP99, sum.EmptyMax, sum.EmptyMin,
		sum.Delta)
	if err := os.WriteFile(filepath.Join(outDir, "summary.txt"), []byte(txt), 0o644); err != nil {
		return sum, err
	}
	return sum, nil
}

func percentile(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	cp := append([]float64(nil), xs...)
	sort.Float64s(cp)
	rank := int(math.Ceil(p * float64(len(cp))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(cp) {
		rank = len(cp)
	}
	return cp[rank-1]
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func max(xs []float64) float64 {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func min(xs []float64) float64 {
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m
}

func writeMeters(path string, xs []float64) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for i, x := range xs {
		if _, err := fmt.Fprintf(f, "%d %.6f\n", i+1, x); err != nil {
			return err
		}
	}
	return nil
}

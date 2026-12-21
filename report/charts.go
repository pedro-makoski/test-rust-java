package report

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"github.com/pedro-makoski/test-rust-java/compare"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

var (
	javaColor = color.RGBA{R: 224, G: 108, B: 43, A: 255} // Warm orange for Java
	rustColor = color.RGBA{R: 43, G: 124, B: 224, A: 255} // Steel blue for Rust
)

// GenerateAllCharts produces overall summary charts and per-route charts inside outDir.
func GenerateAllCharts(rep compare.BenchmarkReport, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create reports dir: %w", err)
	}

	if err := generateOverallLatencyChart(rep, filepath.Join(outDir, "overall_latency.png")); err != nil {
		return fmt.Errorf("overall latency chart: %w", err)
	}
	if err := generateOverallThroughputChart(rep, filepath.Join(outDir, "overall_throughput.png")); err != nil {
		return fmt.Errorf("overall throughput chart: %w", err)
	}
	if err := generateOverallRAMTimelineChart(rep, filepath.Join(outDir, "overall_ram_timeline.png")); err != nil {
		return fmt.Errorf("overall ram timeline chart: %w", err)
	}
	if err := generateOverallRAMSummaryChart(rep, filepath.Join(outDir, "overall_ram_summary.png")); err != nil {
		return fmt.Errorf("overall ram summary chart: %w", err)
	}

	rustBySlug := make(map[string]compare.RouteMetrics, len(rep.Rust.Routes))
	for _, r := range rep.Rust.Routes {
		rustBySlug[r.Slug] = r
	}

	for _, jr := range rep.Java.Routes {
		rr, ok := rustBySlug[jr.Slug]
		if !ok {
			continue
		}
		perfPath := filepath.Join(outDir, fmt.Sprintf("route_%s_performance.png", jr.Slug))
		if err := generateRoutePerformanceChart(jr, rr, perfPath); err != nil {
			return fmt.Errorf("route perf chart (%s): %w", jr.Name, err)
		}
		ramPath := filepath.Join(outDir, fmt.Sprintf("route_%s_ram.png", jr.Slug))
		if err := generateRouteRAMChart(jr, rr, ramPath); err != nil {
			return fmt.Errorf("route ram chart (%s): %w", jr.Name, err)
		}
	}

	return nil
}

func generateOverallLatencyChart(rep compare.BenchmarkReport, path string) error {
	p := plot.New()
	p.Title.Text = "Latência Média Geral - Java vs. Rust (ms)"
	p.Y.Label.Text = "Latência (ms)"
	p.Add(plotter.NewGrid())

	javaVals := plotter.Values{
		rep.Java.OverallAvgLatencyMs,
		rep.Java.OverallP50LatencyMs,
		rep.Java.OverallP95LatencyMs,
		rep.Java.OverallP99LatencyMs,
	}
	rustVals := plotter.Values{
		rep.Rust.OverallAvgLatencyMs,
		rep.Rust.OverallP50LatencyMs,
		rep.Rust.OverallP95LatencyMs,
		rep.Rust.OverallP99LatencyMs,
	}

	if err := addGroupedBars(p, javaVals, rustVals, []string{"Média", "P50", "P95", "P99"}, "Java (Spring Boot)", "Rust (Axum)"); err != nil {
		return err
	}
	return p.Save(8*vg.Inch, 4.8*vg.Inch, path)
}

func generateOverallThroughputChart(rep compare.BenchmarkReport, path string) error {
	p := plot.New()
	p.Title.Text = "Throughput Médio Geral - Java vs. Rust (req/s)"
	p.Y.Label.Text = "Requisições por Segundo (req/s)"
	p.Add(plotter.NewGrid())

	w := vg.Points(48)
	jBar, err := plotter.NewBarChart(plotter.Values{rep.Java.OverallAvgThroughputRPS}, w)
	if err != nil {
		return err
	}
	jBar.Color = javaColor
	jBar.LineStyle.Width = 0
	jBar.Offset = -w * 0.65

	rBar, err := plotter.NewBarChart(plotter.Values{rep.Rust.OverallAvgThroughputRPS}, w)
	if err != nil {
		return err
	}
	rBar.Color = rustColor
	rBar.LineStyle.Width = 0
	rBar.Offset = w * 0.65

	p.Add(jBar, rBar)
	p.Legend.Add(fmt.Sprintf("Java (%.1f req/s)", rep.Java.OverallAvgThroughputRPS), jBar)
	p.Legend.Add(fmt.Sprintf("Rust (%.1f req/s)", rep.Rust.OverallAvgThroughputRPS), rBar)
	p.Legend.Top = true
	p.NominalX("Throughput Médio (38 rotas)")
	p.Y.Min = 0
	p.Y.Max = maxFloat(rep.Java.OverallAvgThroughputRPS, rep.Rust.OverallAvgThroughputRPS) * 1.25

	return p.Save(7*vg.Inch, 4.5*vg.Inch, path)
}

func generateOverallRAMTimelineChart(rep compare.BenchmarkReport, path string) error {
	p := plot.New()
	p.Title.Text = "Consumo de RAM ao Longo do Tempo (Suíte Completa) - Java vs. Rust"
	p.X.Label.Text = "Tempo Decorrido (s)"
	p.Y.Label.Text = "Memória RAM (MB)"
	p.Add(plotter.NewGrid())

	jPts := ramSamplesToXYs(rep.Java.TimelineRAMSamples)
	rPts := ramSamplesToXYs(rep.Rust.TimelineRAMSamples)

	if len(jPts) > 0 {
		line, err := plotter.NewLine(jPts)
		if err != nil {
			return err
		}
		line.Color = javaColor
		line.Width = vg.Points(2)
		p.Add(line)
		p.Legend.Add(fmt.Sprintf("Java (Média: %.1f MB | Pico: %.1f MB)", rep.Java.OverallAvgRAMMB, rep.Java.OverallPeakRAMMB), line)
	}
	if len(rPts) > 0 {
		line, err := plotter.NewLine(rPts)
		if err != nil {
			return err
		}
		line.Color = rustColor
		line.Width = vg.Points(2)
		p.Add(line)
		p.Legend.Add(fmt.Sprintf("Rust (Média: %.1f MB | Pico: %.1f MB)", rep.Rust.OverallAvgRAMMB, rep.Rust.OverallPeakRAMMB), line)
	}

	p.Legend.Top = true
	p.Y.Min = 0
	p.Y.Max = maxFloat(rep.Java.OverallPeakRAMMB, rep.Rust.OverallPeakRAMMB) * 1.25
	return p.Save(9*vg.Inch, 4.8*vg.Inch, path)
}

func generateOverallRAMSummaryChart(rep compare.BenchmarkReport, path string) error {
	p := plot.New()
	p.Title.Text = "Consumo de RAM Médio e de Pico - Java vs. Rust (MB)"
	p.Y.Label.Text = "Memória RAM (MB)"
	p.Add(plotter.NewGrid())

	javaVals := plotter.Values{rep.Java.OverallAvgRAMMB, rep.Java.OverallPeakRAMMB}
	rustVals := plotter.Values{rep.Rust.OverallAvgRAMMB, rep.Rust.OverallPeakRAMMB}

	if err := addGroupedBars(p, javaVals, rustVals, []string{"RAM Média (MB)", "RAM Pico (MB)"},
		fmt.Sprintf("Java (Média %.1f MB / Pico %.1f MB)", rep.Java.OverallAvgRAMMB, rep.Java.OverallPeakRAMMB),
		fmt.Sprintf("Rust (Média %.1f MB / Pico %.1f MB)", rep.Rust.OverallAvgRAMMB, rep.Rust.OverallPeakRAMMB),
	); err != nil {
		return err
	}
	return p.Save(7.5*vg.Inch, 4.8*vg.Inch, path)
}

func generateRoutePerformanceChart(jr, rr compare.RouteMetrics, path string) error {
	p := plot.New()
	p.Title.Text = fmt.Sprintf("%s\nThroughput: Java %.1f req/s vs. Rust %.1f req/s", jr.Name, jr.ThroughputRPS, rr.ThroughputRPS)
	p.Y.Label.Text = "Latência (ms)"
	p.Add(plotter.NewGrid())

	javaVals := plotter.Values{jr.MinLatencyMs, jr.AvgLatencyMs, jr.P50LatencyMs, jr.P95LatencyMs, jr.P99LatencyMs}
	rustVals := plotter.Values{rr.MinLatencyMs, rr.AvgLatencyMs, rr.P50LatencyMs, rr.P95LatencyMs, rr.P99LatencyMs}

	if err := addGroupedBars(p, javaVals, rustVals, []string{"Min", "Média", "P50", "P95", "P99"},
		fmt.Sprintf("Java (%.1f req/s)", jr.ThroughputRPS),
		fmt.Sprintf("Rust (%.1f req/s)", rr.ThroughputRPS),
	); err != nil {
		return err
	}
	return p.Save(8*vg.Inch, 4.8*vg.Inch, path)
}

func generateRouteRAMChart(jr, rr compare.RouteMetrics, path string) error {
	p := plot.New()
	p.Title.Text = fmt.Sprintf("RAM ao Longo do Tempo - %s", jr.Name)
	p.X.Label.Text = "Tempo Decorrido (s)"
	p.Y.Label.Text = "Memória RAM (MB)"
	p.Add(plotter.NewGrid())

	jPts := ramSamplesToXYs(jr.RAMSamples)
	rPts := ramSamplesToXYs(rr.RAMSamples)

	if len(jPts) > 0 {
		line, pts, err := plotter.NewLinePoints(jPts)
		if err != nil {
			return err
		}
		line.Color = javaColor
		line.Width = vg.Points(1.8)
		pts.Color = javaColor
		pts.Radius = vg.Points(2.5)
		p.Add(line, pts)
		p.Legend.Add(fmt.Sprintf("Java (Média: %.1f MB | Pico: %.1f MB)", jr.AvgRAMMB, jr.PeakRAMMB), line, pts)
	}
	if len(rPts) > 0 {
		line, pts, err := plotter.NewLinePoints(rPts)
		if err != nil {
			return err
		}
		line.Color = rustColor
		line.Width = vg.Points(1.8)
		pts.Color = rustColor
		pts.Radius = vg.Points(2.5)
		p.Add(line, pts)
		p.Legend.Add(fmt.Sprintf("Rust (Média: %.1f MB | Pico: %.1f MB)", rr.AvgRAMMB, rr.PeakRAMMB), line, pts)
	}

	p.Legend.Top = true
	p.Y.Min = 0
	p.Y.Max = maxFloat(jr.PeakRAMMB, rr.PeakRAMMB) * 1.25
	return p.Save(8*vg.Inch, 4.5*vg.Inch, path)
}

func addGroupedBars(p *plot.Plot, javaVals, rustVals plotter.Values, labels []string, javaLabel, rustLabel string) error {
	w := vg.Points(24)

	jBar, err := plotter.NewBarChart(javaVals, w)
	if err != nil {
		return err
	}
	jBar.Color = javaColor
	jBar.LineStyle.Width = 0
	jBar.Offset = -w * 0.55

	rBar, err := plotter.NewBarChart(rustVals, w)
	if err != nil {
		return err
	}
	rBar.Color = rustColor
	rBar.LineStyle.Width = 0
	rBar.Offset = w * 0.55

	p.Add(jBar, rBar)
	p.Legend.Add(javaLabel, jBar)
	p.Legend.Add(rustLabel, rBar)
	p.Legend.Top = true
	p.NominalX(labels...)
	p.Y.Min = 0
	var maxVal float64
	for _, v := range javaVals {
		if v > maxVal {
			maxVal = v
		}
	}
	for _, v := range rustVals {
		if v > maxVal {
			maxVal = v
		}
	}
	if maxVal > 0 {
		p.Y.Max = maxVal * 1.25
	}
	return nil
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func ramSamplesToXYs(samples []compare.RAMSample) plotter.XYs {
	pts := make(plotter.XYs, 0, len(samples))
	for _, s := range samples {
		pts = append(pts, plotter.XY{
			X: float64(s.ElapsedMs) / 1000.0,
			Y: s.MemoryMB,
		})
	}
	return pts
}

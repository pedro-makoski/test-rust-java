package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/pedro-makoski/test-rust-java/compare"
	"github.com/pedro-makoski/test-rust-java/report"
)

const (
	javaRepoURL   = "https://github.com/pedro-makoski/java-alunos.git"
	rustRepoURL   = "https://github.com/pedro-makoski/rust-alunos.git"
	javaRepoDir   = "repos/java-alunos"
	rustRepoDir   = "repos/rust-alunos"
	javaCompose   = "docker/java.compose.yml"
	rustCompose   = "docker/rust.compose.yml"
	reportsDir    = "reports"
	resultsFile   = "reports/benchmark_results.json"
	readmeOutPath = "README.md"
)

func main() {
	concurrency := flag.Int("concurrency", 20, "Concurrent workers per standard route")
	requests := flag.Int("requests", 200, "Total requests per standard route")
	bcryptConc := flag.Int("bcrypt-concurrency", 10, "Concurrent workers for Bcrypt/heavy routes")
	bcryptReqs := flag.Int("bcrypt-requests", 40, "Total requests for Bcrypt/heavy routes")
	ramInterval := flag.Duration("ram-interval", 250*time.Millisecond, "RAM polling interval")
	reportOnly := flag.Bool("report-only", false, "Regenerate charts and README from existing reports/benchmark_results.json")
	flag.Parse()

	ctx := context.Background()

	if err := ensureRepo(javaRepoURL, javaRepoDir); err != nil {
		log.Fatalf("ensure java repo: %v", err)
	}
	if err := ensureRepo(rustRepoURL, rustRepoDir); err != nil {
		log.Fatalf("ensure rust repo: %v", err)
	}

	var rep compare.BenchmarkReport

	if *reportOnly {
		raw, err := os.ReadFile(resultsFile)
		if err != nil {
			log.Fatalf("read existing results %s: %v", resultsFile, err)
		}
		if err := json.Unmarshal(raw, &rep); err != nil {
			log.Fatalf("unmarshal results: %v", err)
		}
	} else {
		javaRes, err := runIsolatedBackend(ctx, "java", javaCompose, "bench-java", "bench-java-app", compare.RunConfig{
			BaseURL:           "http://localhost:18080",
			ContainerName:     "bench-java-app",
			Language:          "java",
			Concurrency:       *concurrency,
			RequestsPerRoute:  *requests,
			BcryptConcurrency: *bcryptConc,
			BcryptRequests:    *bcryptReqs,
			RAMSampleInterval: *ramInterval,
		})
		if err != nil {
			log.Fatalf("java benchmark failed: %v", err)
		}

		fmt.Println("\nCooling down for 3 seconds before starting Rust stack...")
		time.Sleep(3 * time.Second)

		rustRes, err := runIsolatedBackend(ctx, "rust", rustCompose, "bench-rust", "bench-rust-app", compare.RunConfig{
			BaseURL:           "http://localhost:18080",
			ContainerName:     "bench-rust-app",
			Language:          "rust",
			Concurrency:       *concurrency,
			RequestsPerRoute:  *requests,
			BcryptConcurrency: *bcryptConc,
			BcryptRequests:    *bcryptReqs,
			RAMSampleInterval: *ramInterval,
		})
		if err != nil {
			log.Fatalf("rust benchmark failed: %v", err)
		}

		javaLOC, err := compare.AnalyzeLOC("Java", filepath.Join(javaRepoDir, "src/main/java/com/alunos/scholl"), ".java")
		if err != nil {
			log.Fatalf("analyze Java LOC: %v", err)
		}
		rustLOC, err := compare.AnalyzeLOC("Rust", filepath.Join(rustRepoDir, "src"), ".rs")
		if err != nil {
			log.Fatalf("analyze Rust LOC: %v", err)
		}

		rep = compare.BenchmarkReport{
			GeneratedAt:       time.Now(),
			Concurrency:       *concurrency,
			RequestsPerRoute:  *requests,
			BcryptConcurrency: *bcryptConc,
			BcryptRequests:    *bcryptReqs,
			HostInfo: compare.HostInfo{
				OS:            runtime.GOOS,
				Arch:          runtime.GOARCH,
				NumCPU:        runtime.NumCPU(),
				GoVersion:     runtime.Version(),
				DockerVersion: compare.DockerVersion(),
			},
			Java:    javaRes,
			Rust:    rustRes,
			JavaLOC: javaLOC,
			RustLOC: rustLOC,
		}

		if err := os.MkdirAll(reportsDir, 0o755); err != nil {
			log.Fatalf("mkdir %s: %v", reportsDir, err)
		}
		raw, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			log.Fatalf("marshal benchmark report: %v", err)
		}
		if err := os.WriteFile(resultsFile, raw, 0o644); err != nil {
			log.Fatalf("write %s: %v", resultsFile, err)
		}
		fmt.Printf("\nSaved raw benchmark metrics to %s\n", resultsFile)
	}

	fmt.Println("Generating comparison charts in reports/...")
	if err := report.GenerateAllCharts(rep, reportsDir); err != nil {
		log.Fatalf("generate charts: %v", err)
	}

	fmt.Println("Generating Portuguese comparative README.md...")
	if err := report.GenerateREADME(rep, readmeOutPath); err != nil {
		log.Fatalf("generate README: %v", err)
	}

	fmt.Println("Done! All benchmarks, charts, and README.md generated successfully.")
}

func runIsolatedBackend(ctx context.Context, label, composeFile, projectName, _ string, cfg compare.RunConfig) (compare.LanguageResult, error) {
	fmt.Printf("\n========================================\n")
	fmt.Printf("Starting isolated benchmark for: %s\n", label)
	fmt.Printf("========================================\n")

	// Ensure clean state before starting.
	_ = compare.ComposeDown(ctx, composeFile, projectName)

	defer func() {
		fmt.Printf("[%s] Tearing down Docker stack...\n", label)
		if err := compare.ComposeDown(context.Background(), composeFile, projectName); err != nil {
			log.Printf("[%s] warning: compose down failed: %v", label, err)
		}
	}()

	fmt.Printf("[%s] Building and starting Docker Compose stack (%s)...\n", label, composeFile)
	if err := compare.ComposeUp(ctx, composeFile, projectName); err != nil {
		return compare.LanguageResult{}, err
	}

	fmt.Printf("[%s] Waiting for HTTP server at %s...\n", label, cfg.BaseURL)
	if err := compare.WaitForHTTPReady(ctx, cfg.BaseURL, 120*time.Second); err != nil {
		return compare.LanguageResult{}, err
	}
	fmt.Printf("[%s] Server is ready!\n", label)

	return compare.RunLanguageSuite(ctx, cfg)
}

func ensureRepo(repoURL, targetDir string) error {
	if _, err := os.Stat(targetDir); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(targetDir), 0o755); err != nil {
		return err
	}
	cmd := exec.Command("git", "clone", repoURL, targetDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

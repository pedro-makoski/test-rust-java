# Benchmark & Comparison Suite: Java vs. Rust (`java-alunos` vs. `rust-alunos`)

## Objective

Build a complete, automated benchmarking, metrics collection, and reporting suite in **Go** to compare two equivalent backend applications written in Java and Rust.

## Target Repositories

Clone and analyze both repositories before writing any code:

1. **Java:** `https://github.com/pedro-makoski/java-alunos.git`
2. **Rust:** `https://github.com/pedro-makoski/rust-alunos.git`

Both repositories include a `docker-compose` configuration and expose the exact same REST API routes.

---

## Step-by-Step Requirements

### 1. Codebase & Route Analysis

- Inspect both repositories thoroughly (`docker-compose` files, exposed ports, database setup, authentication mechanisms such as JWT/cookies, request payloads, and response schemas).
- Map every available HTTP endpoint across both services to ensure 100% route coverage and identical request payloads during testing.
- Identify any setup prerequisites (e.g., user registration, login/auth token acquisition, or seed entities required for `GET`, `PUT`, and `DELETE` routes).

### 2. Route Execution Layer (`routes/`)

- Using **Go**, implement a dedicated, modular set of functions inside the `routes/` directory to execute every route defined in both applications.
- Each function should accept a configurable base URL, HTTP client, and any required auth context/parameters, returning structured response metrics (status code, latency, error status).
- Keep functions short, well-typed, and strictly adherent to Single Responsibility Principle.

### 3. Benchmark & Resource Monitoring (`compare/`)

- Implement the benchmark runner inside the `compare/` directory.
- **Isolated Execution (Different Moments):** Run the test suite against each language at **separate times** (e.g., spin up the Java `docker-compose` stack, run all tests, tear it down; then spin up the Rust `docker-compose` stack, run the exact same tests, and tear it down) to prevent CPU/RAM contention between both stacks.
- **Concurrent Load per Route:** For each route, fire multiple **simultaneous/concurrent requests** to stress-test the endpoint under identical load parameters (same concurrency level and total request count for both Java and Rust).
- **Metrics to Collect:**
  - **Response Performance:** Latency per request (min, max, average, p50, p95, p99), throughput (requests/sec), and success/error rates.
  - **RAM Consumption Over Time:** Continuously sample container memory usage (e.g., via Docker API or `docker stats` polling at fixed intervals) throughout the duration of each route test, recording timestamped RAM usage (in MB) for the application container.
- Persist the raw benchmark results (e.g., JSON/CSV) so the reporting module can process them reproducibly.

### 4. Chart & Report Generation (`report/` and `reports/`)

- Place all data-processing and chart-generation logic inside the `report/` directory (using Go charting libraries such as `gonum/plot` or `go-echarts`, or a clean automated script invoked by the Go pipeline).
- Save all generated chart image files (e.g., `.png`) inside the `reports/` directory.
- **Required Charts:**
  - **Per-Route Charts:** For every tested route, generate charts comparing Java vs. Rust for:
    1. Response performance (latency/throughput).
    2. RAM consumption over time (time-series line chart).
  - **Overall Average Charts:** Generate consolidated summary charts comparing Java vs. Rust across the average of all tests for:
    1. Overall average response latency & throughput.
    2. Overall average and peak RAM consumption over time.

### 5. Code Volume Analysis & Documentation (`README.md`)

- Generate a comprehensive `README.md` at the root of the project written in **Portuguese (PT-BR)**.
- The `README.md` must include:
  - Project overview, test environment specifications, and instructions on how to run the benchmark suite.
  - Detailed comparative analysis of the benchmark results, **embedding the overall average charts** from `reports/` (using relative Markdown image links).
  - Structured Markdown tables summarizing response times, throughput, and RAM usage (average and peak) for Java vs. Rust.
  - **Codebase Size Comparison (Lines of Code & File Count):**
    - Count and compare all `.rs` files inside `src/` in `rust-alunos`.
    - Count and compare all `.java` files inside `src/main/java/com/alunos/scholl` in `java-alunos`.
    - Present the exact file count, total lines, and code lines side-by-side in a table with a brief technical analysis.

---

## Expected Project Structure

```text
.
├── routes/          # Go functions implementing requests for every API route
├── compare/         # Concurrent load tests & container RAM monitoring logic
├── report/          # Logic to parse metrics and generate charts
├── reports/         # Generated chart images (per-route and overall averages)
├── go.mod
├── go.sum
├── main.go          # Entrypoint to orchestrate comparison, reporting, and LOC analysis
└── README.md        # Final comparative report in Portuguese
```

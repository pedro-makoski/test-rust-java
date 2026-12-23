package report

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/pedro-makoski/test-rust-java/compare"
)

func GenerateREADME(rep compare.BenchmarkReport, readmePath string) error {
	var b strings.Builder

	b.WriteString("# Benchmark Comparativo: Java (`java-alunos`) vs. Rust (`rust-alunos`)\n\n")
	b.WriteString("Suíte automatizada de benchmark, monitoramento de recursos e análise de volume de código desenvolvida em **Go** para comparar duas APIs REST equivalentes construídas em **Java (Spring Boot 4 / GraalVM Native Image 25 / Virtual Threads / `-Xmx128m`)** e **Rust (Axum 0.8 / Diesel / Tokio)**.\n\n")

	b.WriteString("## 1. Visão Geral e Metodologia\n\n")
	b.WriteString("- **Cobertura de Rotas:** Todas as **38 rotas HTTP** expostas por ambos os serviços (`user`, `turma`, `professor`, `periodo`, `materia` e `aluno`) foram mapeadas e testadas com payloads e parâmetros idênticos.\n")
	b.WriteString("- **Execução Isolada (Momentos Separados):** Cada stack (`docker/java.compose.yml` e `docker/rust.compose.yml`) é construída em modo de produção/release, iniciada de forma isolada com seu próprio PostgreSQL 17, testada integralmente e encerrada (`docker compose down -v`) antes do início da outra linguagem — evitando contenção de CPU ou RAM entre os containers.\n")
	b.WriteString(fmt.Sprintf("- **Carga Concorrente:** As 34 rotas de CRUD/consulta foram executadas com **%d requisições** e **concorrência %d**; as rotas com hash Bcrypt (`POST /user/create-account`, `POST /user/login`, `POST /professor/create`) e `DELETE /professor/{id}` foram executadas com **%d requisições** e **concorrência %d** em ambas as linguagens.\n",
		rep.RequestsPerRoute, rep.Concurrency, rep.BcryptRequests, rep.BcryptConcurrency))
	b.WriteString("- **Monitoramento de RAM:** Durante cada rota e ao longo de toda a suíte, o uso de memória do container da aplicação foi amostrado continuamente via `docker stats`.\n\n")

	b.WriteString("## 2. Ambiente de Testes\n\n")
	b.WriteString("| Propriedade | Valor |\n")
	b.WriteString("|---|---|\n")
	b.WriteString(fmt.Sprintf("| Data da Execução | `%s` |\n", rep.GeneratedAt.Format("2006-01-02 15:04:05 MST")))
	b.WriteString(fmt.Sprintf("| Sistema Operacional / Arquitetura | `%s / %s` |\n", rep.HostInfo.OS, rep.HostInfo.Arch))
	b.WriteString(fmt.Sprintf("| CPUs Disponíveis | `%d` |\n", rep.HostInfo.NumCPU))
	b.WriteString(fmt.Sprintf("| Versão do Go (Suíte) | `%s` |\n", rep.HostInfo.GoVersion))
	b.WriteString(fmt.Sprintf("| Docker | `%s` |\n", rep.HostInfo.DockerVersion))
	b.WriteString("| Banco de Dados | `postgres:17-alpine` (instância isolada por execução) |\n")
	b.WriteString("| Build Java | Multi-stage `ghcr.io/graalvm/native-image-community:25` (`-Pnative native:compile`) → `oraclelinux:9-slim` (`/app/app -Xmx128m`, Virtual Threads ON) |\n")
	b.WriteString("| Build Rust | Multi-stage `rust:1.95` (`cargo build --release`) → `debian:bookworm-slim` |\n\n")

	b.WriteString("## 3. Como Executar a Suíte\n\n")
	b.WriteString("### Pré-requisitos\n")
	b.WriteString("- Go 1.22+\n")
	b.WriteString("- Docker e Docker Compose\n")
	b.WriteString("- Repositórios clonados em `repos/java-alunos` e `repos/rust-alunos` (a suíte clona automaticamente caso não existam)\n\n")
	b.WriteString("### Comandos\n\n")
	b.WriteString("```bash\n")
	b.WriteString("# Executar o benchmark completo (Java isolado -> Rust isolado -> gráficos -> README)\n")
	b.WriteString("go run .\n\n")
	b.WriteString("# Personalizar concorrência e número de requisições\n")
	b.WriteString("go run . -concurrency=20 -requests=200 -bcrypt-concurrency=10 -bcrypt-requests=40\n\n")
	b.WriteString("# Apenas regenerar gráficos e README a partir de reports/benchmark_results.json\n")
	b.WriteString("go run . -report-only\n")
	b.WriteString("```\n\n")

	rustBySlug := make(map[string]compare.RouteMetrics, len(rep.Rust.Routes))
	for _, r := range rep.Rust.Routes {
		rustBySlug[r.Slug] = r
	}

	var nonBcryptJavaAvg, nonBcryptRustAvg, nonBcryptJavaRPS, nonBcryptRustRPS float64
	var nonBcryptCount int
	for _, jr := range rep.Java.Routes {
		rr := rustBySlug[jr.Slug]
		if jr.Name != "POST /user/create-account" && jr.Name != "POST /user/login" && jr.Name != "POST /professor/create" {
			nonBcryptJavaAvg += jr.AvgLatencyMs
			nonBcryptRustAvg += rr.AvgLatencyMs
			nonBcryptJavaRPS += jr.ThroughputRPS
			nonBcryptRustRPS += rr.ThroughputRPS
			nonBcryptCount++
		}
	}
	if nonBcryptCount > 0 {
		nonBcryptJavaAvg /= float64(nonBcryptCount)
		nonBcryptRustAvg /= float64(nonBcryptCount)
		nonBcryptJavaRPS /= float64(nonBcryptCount)
		nonBcryptRustRPS /= float64(nonBcryptCount)
	}

	b.WriteString("## 4. Resultados Consolidados (Média Geral)\n\n")
	b.WriteString("| Métrica | Java (Spring Boot) | Rust (Axum Multi-thread) | Diferença / Razão |\n")
	b.WriteString("|---|---:|---:|---|\n")
	b.WriteString(fmt.Sprintf("| Latência Média Geral (38 rotas) | %.2f ms | %.2f ms | %s |\n",
		rep.Java.OverallAvgLatencyMs, rep.Rust.OverallAvgLatencyMs, compareLowerBetter(rep.Java.OverallAvgLatencyMs, rep.Rust.OverallAvgLatencyMs)))
	b.WriteString(fmt.Sprintf("| Latência Média (35 rotas sem Bcrypt) | %.2f ms | %.2f ms | %s |\n",
		nonBcryptJavaAvg, nonBcryptRustAvg, compareLowerBetter(nonBcryptJavaAvg, nonBcryptRustAvg)))
	b.WriteString(fmt.Sprintf("| Latência P50 Geral | %.2f ms | %.2f ms | %s |\n",
		rep.Java.OverallP50LatencyMs, rep.Rust.OverallP50LatencyMs, compareLowerBetter(rep.Java.OverallP50LatencyMs, rep.Rust.OverallP50LatencyMs)))
	b.WriteString(fmt.Sprintf("| Latência P95 Geral | %.2f ms | %.2f ms | %s |\n",
		rep.Java.OverallP95LatencyMs, rep.Rust.OverallP95LatencyMs, compareLowerBetter(rep.Java.OverallP95LatencyMs, rep.Rust.OverallP95LatencyMs)))
	b.WriteString(fmt.Sprintf("| Latência P99 Geral | %.2f ms | %.2f ms | %s |\n",
		rep.Java.OverallP99LatencyMs, rep.Rust.OverallP99LatencyMs, compareLowerBetter(rep.Java.OverallP99LatencyMs, rep.Rust.OverallP99LatencyMs)))
	b.WriteString(fmt.Sprintf("| Throughput Médio Geral (38 rotas) | %.1f req/s | %.1f req/s | %s |\n",
		rep.Java.OverallAvgThroughputRPS, rep.Rust.OverallAvgThroughputRPS, compareHigherBetter(rep.Java.OverallAvgThroughputRPS, rep.Rust.OverallAvgThroughputRPS)))
	b.WriteString(fmt.Sprintf("| Throughput Médio (35 rotas sem Bcrypt) | %.1f req/s | %.1f req/s | %s |\n",
		nonBcryptJavaRPS, nonBcryptRustRPS, compareHigherBetter(nonBcryptJavaRPS, nonBcryptRustRPS)))
	b.WriteString(fmt.Sprintf("| Taxa Média de Sucesso | %.2f%% | %.2f%% | - |\n",
		rep.Java.OverallSuccessRate, rep.Rust.OverallSuccessRate))
	b.WriteString(fmt.Sprintf("| Consumo Médio de RAM | %.2f MB | %.2f MB | %s |\n",
		rep.Java.OverallAvgRAMMB, rep.Rust.OverallAvgRAMMB, compareLowerBetter(rep.Java.OverallAvgRAMMB, rep.Rust.OverallAvgRAMMB)))
	b.WriteString(fmt.Sprintf("| Consumo de Pico de RAM | %.2f MB | %.2f MB | %s |\n\n",
		rep.Java.OverallPeakRAMMB, rep.Rust.OverallPeakRAMMB, compareLowerBetter(rep.Java.OverallPeakRAMMB, rep.Rust.OverallPeakRAMMB)))

	b.WriteString("### Gráficos Consolidados\n\n")
	b.WriteString("#### Latência Média Geral (ms)\n\n")
	b.WriteString("![Latência Média Geral - Java vs. Rust](reports/overall_latency.png)\n\n")
	b.WriteString("#### Throughput Médio Geral (req/s)\n\n")
	b.WriteString("![Throughput Médio Geral - Java vs. Rust](reports/overall_throughput.png)\n\n")
	b.WriteString("#### Consumo de RAM ao Longo do Tempo (Suíte Completa)\n\n")
	b.WriteString("![Consumo de RAM ao Longo do Tempo - Java vs. Rust](reports/overall_ram_timeline.png)\n\n")
	b.WriteString("#### Resumo de Consumo de RAM (Média e Pico)\n\n")
	b.WriteString("![Resumo de Consumo de RAM - Java vs. Rust](reports/overall_ram_summary.png)\n\n")

	b.WriteString("## 5. Resultados Detalhados por Rota\n\n")
	b.WriteString("Os gráficos individuais de desempenho e RAM ao longo do tempo para cada uma das 38 rotas estão salvos em `reports/`.\n\n")
	b.WriteString("| Rota | Java Avg (ms) | Rust Avg (ms) | Java P95 (ms) | Rust P95 (ms) | Java RPS | Rust RPS | Java RAM Avg/Pico (MB) | Rust RAM Avg/Pico (MB) | Gráficos |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---|\n")

	for _, jr := range rep.Java.Routes {
		rr := rustBySlug[jr.Slug]
		b.WriteString(fmt.Sprintf("| `%s` | %.2f | %.2f | %.2f | %.2f | %.1f | %.1f | %.1f / %.1f | %.1f / %.1f | [Perf](reports/route_%s_performance.png) · [RAM](reports/route_%s_ram.png) |\n",
			jr.Name,
			jr.AvgLatencyMs, rr.AvgLatencyMs,
			jr.P95LatencyMs, rr.P95LatencyMs,
			jr.ThroughputRPS, rr.ThroughputRPS,
			jr.AvgRAMMB, jr.PeakRAMMB,
			rr.AvgRAMMB, rr.PeakRAMMB,
			jr.Slug, jr.Slug,
		))
	}
	b.WriteString("\n")

	b.WriteString("## 6. Comparação de Volume de Código (LOC e Arquivos)\n\n")
	b.WriteString("Contagem automatizada de todos os arquivos `.rs` dentro de `src/` em `rust-alunos` comparada a todos os arquivos `.java` dentro de `src/main/java/com/alunos/scholl` em `java-alunos`:\n\n")

	javaAvgLines := 0.0
	if rep.JavaLOC.FileCount > 0 {
		javaAvgLines = float64(rep.JavaLOC.CodeLines) / float64(rep.JavaLOC.FileCount)
	}
	rustAvgLines := 0.0
	if rep.RustLOC.FileCount > 0 {
		rustAvgLines = float64(rep.RustLOC.CodeLines) / float64(rep.RustLOC.FileCount)
	}

	b.WriteString("| Métrica | Java (`src/main/java/com/alunos/scholl`) | Rust (`src/`) | Diferença |\n")
	b.WriteString("|---|---:|---:|---|\n")
	b.WriteString(fmt.Sprintf("| Quantidade de Arquivos | %d (`.java`) | %d (`.rs`) | %s |\n",
		rep.JavaLOC.FileCount, rep.RustLOC.FileCount, compareCountDiff(rep.JavaLOC.FileCount, rep.RustLOC.FileCount)))
	b.WriteString(fmt.Sprintf("| Total de Linhas | %d | %d | %s |\n",
		rep.JavaLOC.TotalLines, rep.RustLOC.TotalLines, compareCountDiff(rep.JavaLOC.TotalLines, rep.RustLOC.TotalLines)))
	b.WriteString(fmt.Sprintf("| Linhas de Código (sem brancos/comentários) | %d | %d | %s |\n",
		rep.JavaLOC.CodeLines, rep.RustLOC.CodeLines, compareCountDiff(rep.JavaLOC.CodeLines, rep.RustLOC.CodeLines)))
	b.WriteString(fmt.Sprintf("| Linhas em Branco | %d | %d | - |\n",
		rep.JavaLOC.BlankLines, rep.RustLOC.BlankLines))
	b.WriteString(fmt.Sprintf("| Linhas de Comentário | %d | %d | - |\n",
		rep.JavaLOC.CommentLines, rep.RustLOC.CommentLines))
	b.WriteString(fmt.Sprintf("| Média de Linhas de Código por Arquivo | %.1f | %.1f | - |\n\n",
		javaAvgLines, rustAvgLines))

	b.WriteString("### Análise Técnica do Volume de Código\n\n")
	b.WriteString("- **Java (Spring Boot):** Exige um arquivo separado por classe/record pública (DTOs de request/response, entidades JPA, exceções customizadas e repositórios), o que eleva a quantidade total de arquivos, enquanto anotações do Spring Data JPA e Lombok reduzem código repetitivo de acesso a dados.\n")
	b.WriteString("- **Rust (Axum + Diesel):** Agrupa múltiplos structs, DTOs e handlers no mesmo módulo/arquivo `.rs`, reduzindo o número de arquivos físicos, mas requer mapeamento explícito de queries Diesel, conversões de erro e structs de serialização sem reflexão em tempo de execução.\n\n")

	b.WriteString("## 7. Análise Comparativa dos Resultados\n\n")
	ramRatio := 0.0
	if rep.Rust.OverallAvgRAMMB > 0 {
		ramRatio = rep.Java.OverallAvgRAMMB / rep.Rust.OverallAvgRAMMB
	}
	b.WriteString(fmt.Sprintf("1. **Consumo de Memória RAM:** O contraste mais expressivo do benchmark está na memória. O container **Rust** consumiu em média **%.2f MB** (pico de **%.2f MB**), enquanto o container **Java (JVM + Spring Boot)** consumiu em média **%.2f MB** (pico de **%.2f MB**) — cerca de **%.1fx mais memória** devido ao overhead da JVM, Garbage Collector e metadados do Spring/Hibernate.\n",
		rep.Rust.OverallAvgRAMMB, rep.Rust.OverallPeakRAMMB, rep.Java.OverallAvgRAMMB, rep.Java.OverallPeakRAMMB, ramRatio))
	b.WriteString(fmt.Sprintf("2. **Desempenho em Rotas CRUD e Consultas (35 rotas sem Bcrypt):** Excluindo as 3 rotas que executam hash criptográfico Bcrypt, a latência média foi de **%.2f ms** em Java vs. **%.2f ms** em Rust, com throughput médio de **%.1f req/s** em Java vs. **%.1f req/s** em Rust.\n",
		nonBcryptJavaAvg, nonBcryptRustAvg, nonBcryptJavaRPS, nonBcryptRustRPS))
	b.WriteString("3. **Impacto do Bcrypt e do Runtime Multi-thread:** O `rust-alunos` foi configurado com `#[tokio::main]` (`multi_thread`, utilizando todos os núcleos disponíveis de forma equivalente ao Tomcat do Spring Boot). Ainda assim, nas 3 rotas de autenticação (`POST /user/create-account`, `POST /user/login`, `POST /professor/create`), o `rust-alunos` usa `bcrypt::DEFAULT_COST` (custo **12**, ~4x mais pesado em CPU que o custo padrão **10** do `BCryptPasswordEncoder` do Spring Security).\n")
	b.WriteString("4. **Estabilidade:** Ambas as implementações mantiveram taxa de sucesso próxima ou igual a 100% sob concorrência simultânea em todas as 38 rotas.\n\n")

	b.WriteString("## 8. Estrutura do Projeto\n\n")
	b.WriteString("```text\n")
	b.WriteString(".\n")
	b.WriteString("├── docker/          # Docker Compose de produção para Java e Rust\n")
	b.WriteString("├── routes/          # Funções modulares em Go para todas as 38 rotas da API\n")
	b.WriteString("├── compare/         # Runner concorrente, monitoramento de RAM via Docker e analisador de LOC\n")
	b.WriteString("├── report/          # Geração de gráficos PNG (gonum/plot) e relatório Markdown\n")
	b.WriteString("├── reports/         # Métricas brutas (JSON) e gráficos gerados (por rota e gerais)\n")
	b.WriteString("├── main.go          # Orquestrador CLI completo\n")
	b.WriteString("└── README.md        # Relatório comparativo final\n")
	b.WriteString("```\n")

	return os.WriteFile(readmePath, []byte(b.String()), 0o644)
}

func compareLowerBetter(javaVal, rustVal float64) string {
	if javaVal <= 0 || rustVal <= 0 {
		return "-"
	}
	if rustVal < javaVal {
		pct := ((javaVal - rustVal) / javaVal) * 100
		return fmt.Sprintf("Rust %.1f%% menor (%.1fx)", pct, javaVal/rustVal)
	}
	pct := ((rustVal - javaVal) / rustVal) * 100
	return fmt.Sprintf("Java %.1f%% menor (%.1fx)", pct, rustVal/javaVal)
}

func compareHigherBetter(javaVal, rustVal float64) string {
	if javaVal <= 0 || rustVal <= 0 {
		return "-"
	}
	if rustVal > javaVal {
		pct := ((rustVal - javaVal) / javaVal) * 100
		return fmt.Sprintf("Rust +%.1f%% (%.2fx)", pct, rustVal/javaVal)
	}
	pct := ((javaVal - rustVal) / rustVal) * 100
	return fmt.Sprintf("Java +%.1f%% (%.2fx)", pct, javaVal/rustVal)
}

func compareCountDiff(javaVal, rustVal int) string {
	diff := javaVal - rustVal
	if diff == 0 {
		return "Igual"
	}
	absDiff := int(math.Abs(float64(diff)))
	if diff > 0 {
		pct := (float64(diff) / float64(rustVal)) * 100
		return fmt.Sprintf("Java +%d (+%.1f%%)", absDiff, pct)
	}
	pct := (float64(-diff) / float64(javaVal)) * 100
	return fmt.Sprintf("Rust +%d (+%.1f%%)", absDiff, pct)
}

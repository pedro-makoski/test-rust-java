# Benchmark Comparativo: Java (`java-alunos`) vs. Rust (`rust-alunos`)

Suíte automatizada de benchmark, monitoramento de recursos e análise de volume de código desenvolvida em **Go** para comparar duas APIs REST equivalentes construídas em **Java (Spring Boot 4 / GraalVM Native Image 25 / Virtual Threads / `-Xmx128m`)** e **Rust (Axum 0.8 / Diesel / Tokio)**.

## 1. Visão Geral e Metodologia

- **Cobertura de Rotas:** Todas as **38 rotas HTTP** expostas por ambos os serviços (`user`, `turma`, `professor`, `periodo`, `materia` e `aluno`) foram mapeadas e testadas com payloads e parâmetros idênticos.
- **Execução Isolada (Momentos Separados):** Cada stack (`docker/java.compose.yml` e `docker/rust.compose.yml`) é construída em modo de produção/release, iniciada de forma isolada com seu próprio PostgreSQL 17, testada integralmente e encerrada (`docker compose down -v`) antes do início da outra linguagem — evitando contenção de CPU ou RAM entre os containers.
- **Carga Concorrente:** As 34 rotas de CRUD/consulta foram executadas com **200 requisições** e **concorrência 20**; as rotas com hash Bcrypt (`POST /user/create-account`, `POST /user/login`, `POST /professor/create`) e `DELETE /professor/{id}` foram executadas com **40 requisições** e **concorrência 10** em ambas as linguagens.
- **Monitoramento de RAM:** Durante cada rota e ao longo de toda a suíte, o uso de memória do container da aplicação foi amostrado continuamente via `docker stats`.

## 2. Ambiente de Testes

| Propriedade | Valor |
|---|---|
| Data da Execução | `2026-12-23 09:27:12 -03` |
| Sistema Operacional / Arquitetura | `linux / amd64` |
| CPUs Disponíveis | `8` |
| Versão do Go (Suíte) | `go1.26.8` |
| Docker | `Docker version 29.6.1, build 8900f1d` |
| Banco de Dados | `postgres:17-alpine` (instância isolada por execução) |
| Build Java | Multi-stage `ghcr.io/graalvm/native-image-community:25` (`-Pnative native:compile`) → `oraclelinux:9-slim` (`/app/app -Xmx128m`, Virtual Threads ON) |
| Build Rust | Multi-stage `rust:1.95` (`cargo build --release`) → `debian:bookworm-slim` |

## 3. Como Executar a Suíte

### Pré-requisitos
- Go 1.22+
- Docker e Docker Compose
- Repositórios clonados em `repos/java-alunos` e `repos/rust-alunos` (a suíte clona automaticamente caso não existam)

### Comandos

```bash
# Executar o benchmark completo (Java isolado -> Rust isolado -> gráficos -> README)
go run .

# Personalizar concorrência e número de requisições
go run . -concurrency=20 -requests=200 -bcrypt-concurrency=10 -bcrypt-requests=40

# Apenas regenerar gráficos e README a partir de reports/benchmark_results.json
go run . -report-only
```

## 4. Resultados Consolidados (Média Geral)

| Métrica | Java (Spring Boot) | Rust (Axum Multi-thread) | Diferença / Razão |
|---|---:|---:|---|
| Latência Média Geral (38 rotas) | 25.39 ms | 35.73 ms | Java 28.9% menor (1.4x) |
| Latência Média (35 rotas sem Bcrypt) | 16.26 ms | 7.61 ms | Rust 53.2% menor (2.1x) |
| Latência P50 Geral | 20.61 ms | 29.75 ms | Java 30.7% menor (1.4x) |
| Latência P95 Geral | 49.81 ms | 59.94 ms | Java 16.9% menor (1.2x) |
| Latência P99 Geral | 56.97 ms | 69.62 ms | Java 18.2% menor (1.2x) |
| Throughput Médio Geral (38 rotas) | 1436.6 req/s | 3288.1 req/s | Rust +128.9% (2.29x) |
| Throughput Médio (35 rotas sem Bcrypt) | 1553.6 req/s | 3567.7 req/s | Rust +129.6% (2.30x) |
| Taxa Média de Sucesso | 100.00% | 100.00% | - |
| Consumo Médio de RAM | 75.30 MB | 22.39 MB | Rust 70.3% menor (3.4x) |
| Consumo de Pico de RAM | 93.82 MB | 22.88 MB | Rust 75.6% menor (4.1x) |

### Gráficos Consolidados

#### Latência Média Geral (ms)

![Latência Média Geral - Java vs. Rust](reports/overall_latency.png)

#### Throughput Médio Geral (req/s)

![Throughput Médio Geral - Java vs. Rust](reports/overall_throughput.png)

#### Consumo de RAM ao Longo do Tempo (Suíte Completa)

![Consumo de RAM ao Longo do Tempo - Java vs. Rust](reports/overall_ram_timeline.png)

#### Resumo de Consumo de RAM (Média e Pico)

![Resumo de Consumo de RAM - Java vs. Rust](reports/overall_ram_summary.png)

## 5. Resultados Detalhados por Rota

Os gráficos individuais de desempenho e RAM ao longo do tempo para cada uma das 38 rotas estão salvos em `reports/`.

| Rota | Java Avg (ms) | Rust Avg (ms) | Java P95 (ms) | Rust P95 (ms) | Java RPS | Rust RPS | Java RAM Avg/Pico (MB) | Rust RAM Avg/Pico (MB) | Gráficos |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `POST /user/create-account` | 125.54 | 406.39 | 197.37 | 623.91 | 76.3 | 23.2 | 72.0 / 73.0 | 21.3 / 21.8 | [Perf](reports/route_post_user_create_account_performance.png) · [RAM](reports/route_post_user_create_account_ram.png) |
| `POST /user/login` | 147.60 | 337.03 | 239.95 | 538.86 | 62.9 | 27.9 | 74.3 / 74.6 | 21.7 / 22.9 | [Perf](reports/route_post_user_login_performance.png) · [RAM](reports/route_post_user_login_ram.png) |
| `GET /user/me` | 8.29 | 3.13 | 34.26 | 13.80 | 2343.7 | 6179.8 | 72.4 / 74.6 | 21.8 / 22.1 | [Perf](reports/route_get_user_me_performance.png) · [RAM](reports/route_get_user_me_ram.png) |
| `DELETE /user/deslogin` | 4.92 | 2.35 | 9.85 | 4.14 | 3887.2 | 8216.3 | 71.5 / 72.9 | 22.1 / 22.1 | [Perf](reports/route_delete_user_deslogin_performance.png) · [RAM](reports/route_delete_user_deslogin_ram.png) |
| `POST /turma/create` | 13.91 | 6.67 | 34.46 | 22.98 | 1398.8 | 2879.2 | 73.3 / 73.7 | 22.2 / 22.2 | [Perf](reports/route_post_turma_create_performance.png) · [RAM](reports/route_post_turma_create_ram.png) |
| `GET /turma` | 12.26 | 3.25 | 38.94 | 5.70 | 1577.0 | 5838.9 | 76.2 / 78.6 | 22.2 / 22.3 | [Perf](reports/route_get_turma_performance.png) · [RAM](reports/route_get_turma_ram.png) |
| `GET /turma/{id}` | 8.75 | 2.31 | 17.47 | 3.67 | 2228.3 | 8189.7 | 79.1 / 79.5 | 22.3 / 22.3 | [Perf](reports/route_get_turma_id_performance.png) · [RAM](reports/route_get_turma_id_ram.png) |
| `PUT /turma/{id}` | 30.81 | 15.90 | 58.56 | 29.11 | 630.1 | 1202.8 | 76.8 / 79.5 | 22.3 / 22.3 | [Perf](reports/route_put_turma_id_performance.png) · [RAM](reports/route_put_turma_id_ram.png) |
| `POST /professor/create` | 122.75 | 347.73 | 198.92 | 577.24 | 77.5 | 26.9 | 75.8 / 75.8 | 22.3 / 22.3 | [Perf](reports/route_post_professor_create_performance.png) · [RAM](reports/route_post_professor_create_ram.png) |
| `GET /professor` | 29.89 | 4.91 | 44.48 | 9.99 | 642.4 | 3896.1 | 77.9 / 78.5 | 22.4 / 22.5 | [Perf](reports/route_get_professor_performance.png) · [RAM](reports/route_get_professor_ram.png) |
| `GET /professor/{id}` | 8.03 | 3.05 | 15.65 | 6.47 | 2400.0 | 6292.4 | 76.9 / 78.4 | 22.5 / 22.5 | [Perf](reports/route_get_professor_id_performance.png) · [RAM](reports/route_get_professor_id_ram.png) |
| `PUT /professor/{id}` | 27.52 | 14.79 | 52.90 | 26.25 | 702.1 | 1293.2 | 76.6 / 77.2 | 22.5 / 22.5 | [Perf](reports/route_put_professor_id_performance.png) · [RAM](reports/route_put_professor_id_ram.png) |
| `DELETE /professor/{id}` | 69.54 | 11.33 | 248.78 | 18.79 | 142.4 | 838.1 | 89.6 / 93.8 | 22.5 / 22.5 | [Perf](reports/route_delete_professor_id_performance.png) · [RAM](reports/route_delete_professor_id_ram.png) |
| `POST /periodo/create` | 16.44 | 7.07 | 57.40 | 15.52 | 1185.8 | 2732.2 | 82.3 / 93.8 | 22.5 / 22.5 | [Perf](reports/route_post_periodo_create_performance.png) · [RAM](reports/route_post_periodo_create_ram.png) |
| `GET /periodo` | 13.01 | 3.69 | 21.87 | 6.50 | 1485.3 | 5142.1 | 71.3 / 72.1 | 22.5 / 22.5 | [Perf](reports/route_get_periodo_performance.png) · [RAM](reports/route_get_periodo_ram.png) |
| `GET /periodo/{id}` | 7.25 | 2.62 | 12.54 | 5.23 | 2676.6 | 7358.6 | 72.3 / 72.5 | 22.5 / 22.5 | [Perf](reports/route_get_periodo_id_performance.png) · [RAM](reports/route_get_periodo_id_ram.png) |
| `PUT /periodo/{id}` | 8.59 | 14.77 | 19.45 | 24.43 | 2279.5 | 1293.5 | 73.2 / 73.7 | 22.5 / 22.5 | [Perf](reports/route_put_periodo_id_performance.png) · [RAM](reports/route_put_periodo_id_ram.png) |
| `PATCH /periodo/add-turma-in-periodo/{periodoId}` | 16.67 | 7.70 | 29.83 | 21.79 | 1171.0 | 2473.9 | 74.0 / 74.4 | 22.5 / 22.5 | [Perf](reports/route_patch_periodo_add_turma_in_periodo_periodoid_performance.png) · [RAM](reports/route_patch_periodo_add_turma_in_periodo_periodoid_ram.png) |
| `DELETE /periodo/{id}` | 14.73 | 7.18 | 34.87 | 14.78 | 1330.5 | 2656.1 | 74.9 / 75.5 | 22.5 / 22.5 | [Perf](reports/route_delete_periodo_id_performance.png) · [RAM](reports/route_delete_periodo_id_ram.png) |
| `POST /materia/create` | 16.36 | 7.58 | 43.76 | 20.13 | 1178.7 | 2538.6 | 74.1 / 75.5 | 22.5 / 22.5 | [Perf](reports/route_post_materia_create_performance.png) · [RAM](reports/route_post_materia_create_ram.png) |
| `GET /materia` | 14.07 | 14.58 | 23.19 | 22.51 | 1361.9 | 1277.8 | 73.6 / 74.6 | 22.6 / 22.7 | [Perf](reports/route_get_materia_performance.png) · [RAM](reports/route_get_materia_ram.png) |
| `GET /materia/{id}` | 9.74 | 3.91 | 16.23 | 8.18 | 1979.9 | 4900.7 | 75.0 / 75.3 | 22.7 / 22.7 | [Perf](reports/route_get_materia_id_performance.png) · [RAM](reports/route_get_materia_id_ram.png) |
| `PUT /materia/{id}` | 30.24 | 15.26 | 46.01 | 26.20 | 641.2 | 1255.1 | 77.0 / 77.4 | 22.7 / 22.7 | [Perf](reports/route_put_materia_id_performance.png) · [RAM](reports/route_put_materia_id_ram.png) |
| `PATCH /materia/change-turma-materia/{materiaId}` | 10.97 | 15.03 | 31.22 | 26.45 | 1765.1 | 1269.0 | 72.7 / 77.4 | 22.7 / 22.7 | [Perf](reports/route_patch_materia_change_turma_materia_materiaid_performance.png) · [RAM](reports/route_patch_materia_change_turma_materia_materiaid_ram.png) |
| `PATCH /materia/add-periodo-in-materia/{materiaId}` | 14.43 | 6.73 | 26.72 | 12.59 | 1352.4 | 2859.9 | 69.8 / 71.6 | 22.7 / 22.7 | [Perf](reports/route_patch_materia_add_periodo_in_materia_materiaid_performance.png) · [RAM](reports/route_patch_materia_add_periodo_in_materia_materiaid_ram.png) |
| `GET /materia/grid-materias/get` | 10.03 | 4.69 | 17.67 | 10.74 | 1932.4 | 4086.5 | 72.3 / 72.9 | 22.7 / 22.7 | [Perf](reports/route_get_materia_grid_materias_get_performance.png) · [RAM](reports/route_get_materia_grid_materias_get_ram.png) |
| `GET /materia/grid-materia/get-periodos` | 16.21 | 5.32 | 29.59 | 12.02 | 1194.9 | 3545.6 | 74.5 / 76.2 | 22.7 / 22.7 | [Perf](reports/route_get_materia_grid_materia_get_periodos_performance.png) · [RAM](reports/route_get_materia_grid_materia_get_periodos_ram.png) |
| `GET /materia/materias-of-aluno/{alunoId}` | 17.93 | 15.02 | 27.77 | 24.60 | 1065.7 | 1256.0 | 76.7 / 77.2 | 22.8 / 22.8 | [Perf](reports/route_get_materia_materias_of_aluno_alunoid_performance.png) · [RAM](reports/route_get_materia_materias_of_aluno_alunoid_ram.png) |
| `DELETE /materia/{id}` | 17.39 | 7.04 | 39.05 | 13.86 | 1126.2 | 2718.5 | 74.5 / 77.2 | 22.8 / 22.8 | [Perf](reports/route_delete_materia_id_performance.png) · [RAM](reports/route_delete_materia_id_ram.png) |
| `POST /aluno/create` | 13.53 | 6.56 | 28.33 | 11.76 | 1413.7 | 2924.9 | 72.4 / 72.9 | 22.8 / 22.8 | [Perf](reports/route_post_aluno_create_performance.png) · [RAM](reports/route_post_aluno_create_ram.png) |
| `GET /aluno` | 12.11 | 4.98 | 19.55 | 8.79 | 1612.0 | 3867.2 | 73.5 / 74.0 | 22.8 / 22.9 | [Perf](reports/route_get_aluno_performance.png) · [RAM](reports/route_get_aluno_ram.png) |
| `GET /aluno/{id}` | 6.61 | 2.91 | 10.78 | 5.35 | 2954.9 | 6619.6 | 74.0 / 74.1 | 22.9 / 22.9 | [Perf](reports/route_get_aluno_id_performance.png) · [RAM](reports/route_get_aluno_id_ram.png) |
| `PUT /aluno/{id}` | 25.01 | 14.41 | 43.70 | 26.56 | 769.1 | 1326.1 | 75.5 / 75.8 | 22.9 / 22.9 | [Perf](reports/route_put_aluno_id_performance.png) · [RAM](reports/route_put_aluno_id_ram.png) |
| `PATCH /aluno/turma/change` | 10.70 | 7.61 | 21.67 | 19.97 | 1821.9 | 2526.4 | 76.1 / 76.5 | 22.9 / 22.9 | [Perf](reports/route_patch_aluno_turma_change_performance.png) · [RAM](reports/route_patch_aluno_turma_change_ram.png) |
| `GET /aluno/overview/{id}` | 11.49 | 3.45 | 32.77 | 6.42 | 1695.1 | 5597.6 | 72.4 / 76.5 | 22.9 / 22.9 | [Perf](reports/route_get_aluno_overview_id_performance.png) · [RAM](reports/route_get_aluno_overview_id_ram.png) |
| `POST /aluno/nota-aluno/create` | 18.75 | 9.83 | 30.72 | 22.37 | 1041.0 | 1954.2 | 70.7 / 73.3 | 22.9 / 22.9 | [Perf](reports/route_post_aluno_nota_aluno_create_performance.png) · [RAM](reports/route_post_aluno_nota_aluno_create_ram.png) |
| `GET /aluno/nota-aluno/details` | 10.95 | 3.71 | 18.06 | 7.83 | 1771.1 | 5154.2 | 73.4 / 73.5 | 22.9 / 22.9 | [Perf](reports/route_get_aluno_nota_aluno_details_performance.png) · [RAM](reports/route_get_aluno_nota_aluno_details_ram.png) |
| `DELETE /aluno/{id}` | 11.99 | 7.11 | 18.63 | 22.02 | 1617.4 | 2709.6 | 74.3 / 75.1 | 22.9 / 22.9 | [Perf](reports/route_delete_aluno_id_performance.png) · [RAM](reports/route_delete_aluno_id_ram.png) |

## 6. Comparação de Volume de Código (LOC e Arquivos)

Contagem automatizada de todos os arquivos `.rs` dentro de `src/` em `rust-alunos` comparada a todos os arquivos `.java` dentro de `src/main/java/com/alunos/scholl` em `java-alunos`:

| Métrica | Java (`src/main/java/com/alunos/scholl`) | Rust (`src/`) | Diferença |
|---|---:|---:|---|
| Quantidade de Arquivos | 102 (`.java`) | 91 (`.rs`) | Java +11 (+12.1%) |
| Total de Linhas | 3737 | 4280 | Rust +543 (+14.5%) |
| Linhas de Código (sem brancos/comentários) | 3029 | 3770 | Rust +741 (+24.5%) |
| Linhas em Branco | 708 | 509 | - |
| Linhas de Comentário | 0 | 1 | - |
| Média de Linhas de Código por Arquivo | 29.7 | 41.4 | - |

### Análise Técnica do Volume de Código

- **Java (Spring Boot):** Exige um arquivo separado por classe/record pública (DTOs de request/response, entidades JPA, exceções customizadas e repositórios), o que eleva a quantidade total de arquivos, enquanto anotações do Spring Data JPA e Lombok reduzem código repetitivo de acesso a dados.
- **Rust (Axum + Diesel):** Agrupa múltiplos structs, DTOs e handlers no mesmo módulo/arquivo `.rs`, reduzindo o número de arquivos físicos, mas requer mapeamento explícito de queries Diesel, conversões de erro e structs de serialização sem reflexão em tempo de execução.

## 7. Análise Comparativa dos Resultados

1. **Consumo de Memória RAM:** O contraste mais expressivo do benchmark está na memória. O container **Rust** consumiu em média **22.39 MB** (pico de **22.88 MB**), enquanto o container **Java (JVM + Spring Boot)** consumiu em média **75.30 MB** (pico de **93.82 MB**) — cerca de **3.4x mais memória** devido ao overhead da JVM, Garbage Collector e metadados do Spring/Hibernate.
2. **Desempenho em Rotas CRUD e Consultas (35 rotas sem Bcrypt):** Excluindo as 3 rotas que executam hash criptográfico Bcrypt, a latência média foi de **16.26 ms** em Java vs. **7.61 ms** em Rust, com throughput médio de **1553.6 req/s** em Java vs. **3567.7 req/s** em Rust.
3. **Impacto do Bcrypt e do Runtime Multi-thread:** O `rust-alunos` foi configurado com `#[tokio::main]` (`multi_thread`, utilizando todos os núcleos disponíveis de forma equivalente ao Tomcat do Spring Boot). Ainda assim, nas 3 rotas de autenticação (`POST /user/create-account`, `POST /user/login`, `POST /professor/create`), o `rust-alunos` usa `bcrypt::DEFAULT_COST` (custo **12**, ~4x mais pesado em CPU que o custo padrão **10** do `BCryptPasswordEncoder` do Spring Security).
4. **Estabilidade:** Ambas as implementações mantiveram taxa de sucesso próxima ou igual a 100% sob concorrência simultânea em todas as 38 rotas.

## 8. Estrutura do Projeto

```text
.
├── docker/          # Docker Compose de produção para Java e Rust
├── routes/          # Funções modulares em Go para todas as 38 rotas da API
├── compare/         # Runner concorrente, monitoramento de RAM via Docker e analisador de LOC
├── report/          # Geração de gráficos PNG (gonum/plot) e relatório Markdown
├── reports/         # Métricas brutas (JSON) e gráficos gerados (por rota e gerais)
├── main.go          # Orquestrador CLI completo
└── README.md        # Relatório comparativo final
```

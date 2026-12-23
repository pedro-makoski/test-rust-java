_Conteúdo gerado pelo Antigravity com o Gemini 4 Neon Medium_

# Benchmark Comparativo: Java (`java-alunos`) vs. Rust (`rust-alunos`)

Suíte automatizada de benchmark, monitoramento de recursos e análise de volume de código desenvolvida em **Go** para comparar duas APIs REST equivalentes construídas em **Java (Spring Boot 3 / JVM 21)** e **Rust (Axum 0.8 / Diesel / Tokio)**.

## 1. Visão Geral e Metodologia

- **Cobertura de Rotas:** Todas as **38 rotas HTTP** expostas por ambos os serviços (`user`, `turma`, `professor`, `periodo`, `materia` e `aluno`) foram mapeadas e testadas com payloads e parâmetros idênticos.
- **Execução Isolada (Momentos Separados):** Cada stack (`docker/java.compose.yml` e `docker/rust.compose.yml`) é construída em modo de produção/release, iniciada de forma isolada com seu próprio PostgreSQL 17, testada integralmente e encerrada (`docker compose down -v`) antes do início da outra linguagem — evitando contenção de CPU ou RAM entre os containers.
- **Carga Concorrente:** As 34 rotas de CRUD/consulta foram executadas com **200 requisições** e **concorrência 20**; as rotas com hash Bcrypt (`POST /user/create-account`, `POST /user/login`, `POST /professor/create`) e `DELETE /professor/{id}` foram executadas com **40 requisições** e **concorrência 10** em ambas as linguagens.
- **Monitoramento de RAM:** Durante cada rota e ao longo de toda a suíte, o uso de memória do container da aplicação foi amostrado continuamente via `docker stats`.

**Observação:** _Por fins de comparação justa, o repositório original do rust-alunos foi alterado para que faça requisições multi-thread_

## 2. Ambiente de Testes

| Propriedade                       | Valor                                                                      |
| --------------------------------- | -------------------------------------------------------------------------- |
| Data da Execução                  | `2026-12-21 12:38:29 -03`                                                  |
| Sistema Operacional / Arquitetura | `linux / amd64`                                                            |
| CPUs Disponíveis                  | `8`                                                                        |
| Versão do Go (Suíte)              | `go1.26.8`                                                                 |
| Docker                            | `Docker version 29.6.1, build 8900f1d`                                     |
| Banco de Dados                    | `postgres:17-alpine` (instância isolada por execução)                      |
| Build Java                        | Multi-stage Maven → `eclipse-temurin:21-jre` (`java -jar app.jar`)         |
| Build Rust                        | Multi-stage `rust:1.95` (`cargo build --release`) → `debian:bookworm-slim` |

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

| Métrica                                | Java (Spring Boot) | Rust (Axum Multi-thread) | Diferença / Razão        |
| -------------------------------------- | -----------------: | -----------------------: | ------------------------ |
| Latência Média Geral (38 rotas)        |           32.84 ms |                 35.94 ms | Java 8.6% menor (1.1x)   |
| Latência Média (35 rotas sem Bcrypt)   |           23.61 ms |                  7.84 ms | Rust 66.8% menor (3.0x)  |
| Latência P50 Geral                     |           29.02 ms |                 30.10 ms | Java 3.6% menor (1.0x)   |
| Latência P95 Geral                     |           59.29 ms |                 57.55 ms | Rust 2.9% menor (1.0x)   |
| Latência P99 Geral                     |           70.54 ms |                 65.82 ms | Rust 6.7% menor (1.1x)   |
| Throughput Médio Geral (38 rotas)      |        912.1 req/s |             3126.7 req/s | Rust +242.8% (3.43x)     |
| Throughput Médio (35 rotas sem Bcrypt) |        984.5 req/s |             3392.5 req/s | Rust +244.6% (3.45x)     |
| Taxa Média de Sucesso                  |            100.00% |                  100.00% | -                        |
| Consumo Médio de RAM                   |          485.50 MB |                 18.09 MB | Rust 96.3% menor (26.8x) |
| Consumo de Pico de RAM                 |          506.00 MB |                 18.48 MB | Rust 96.3% menor (27.4x) |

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

| Rota                                                | Java Avg (ms) | Rust Avg (ms) | Java P95 (ms) | Rust P95 (ms) | Java RPS | Rust RPS | Java RAM Avg/Pico (MB) | Rust RAM Avg/Pico (MB) | Gráficos                                                                                                                                                           |
| --------------------------------------------------- | ------------: | ------------: | ------------: | ------------: | -------: | -------: | ---------------------: | ---------------------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST /user/create-account`                         |        131.06 |        399.46 |        214.04 |        565.37 |     70.7 |     23.8 |          438.6 / 438.9 |            16.8 / 17.7 | [Perf](reports/route_post_user_create_account_performance.png) · [RAM](reports/route_post_user_create_account_ram.png)                                             |
| `POST /user/login`                                  |        152.12 |        342.24 |        304.63 |        523.68 |     62.3 |     27.0 |          439.5 / 439.7 |            16.9 / 17.0 | [Perf](reports/route_post_user_login_performance.png) · [RAM](reports/route_post_user_login_ram.png)                                                               |
| `GET /user/me`                                      |         14.00 |          2.10 |         25.96 |          3.83 |   1385.2 |   9185.1 |          443.4 / 447.1 |            17.3 / 17.7 | [Perf](reports/route_get_user_me_performance.png) · [RAM](reports/route_get_user_me_ram.png)                                                                       |
| `DELETE /user/deslogin`                             |         11.65 |          2.43 |         19.60 |          3.81 |   1632.6 |   7755.3 |          447.5 / 447.9 |            17.8 / 17.8 | [Perf](reports/route_delete_user_deslogin_performance.png) · [RAM](reports/route_delete_user_deslogin_ram.png)                                                     |
| `POST /turma/create`                                |         25.45 |          6.66 |         43.59 |         11.37 |    759.9 |   2857.7 |          451.5 / 453.3 |            17.8 / 17.8 | [Perf](reports/route_post_turma_create_performance.png) · [RAM](reports/route_post_turma_create_ram.png)                                                           |
| `GET /turma`                                        |         36.28 |          4.71 |        115.81 |         11.99 |    537.7 |   3993.9 |          461.4 / 463.9 |            17.9 / 17.9 | [Perf](reports/route_get_turma_performance.png) · [RAM](reports/route_get_turma_ram.png)                                                                           |
| `GET /turma/{id}`                                   |         15.88 |          3.18 |         25.06 |          7.05 |   1203.1 |   6047.6 |          468.5 / 473.8 |            17.9 / 17.9 | [Perf](reports/route_get_turma_id_performance.png) · [RAM](reports/route_get_turma_id_ram.png)                                                                     |
| `PUT /turma/{id}`                                   |         52.79 |         15.41 |         93.41 |         25.75 |    369.3 |   1232.0 |          469.9 / 470.7 |            17.9 / 17.9 | [Perf](reports/route_put_turma_id_performance.png) · [RAM](reports/route_put_turma_id_ram.png)                                                                     |
| `POST /professor/create`                            |        138.35 |        349.58 |        212.44 |        565.01 |     67.7 |     26.9 |          473.4 / 474.6 |            17.9 / 17.9 | [Perf](reports/route_post_professor_create_performance.png) · [RAM](reports/route_post_professor_create_ram.png)                                                   |
| `GET /professor`                                    |         47.97 |          7.51 |         80.71 |         12.66 |    403.2 |   2532.5 |          476.1 / 476.8 |            18.0 / 18.1 | [Perf](reports/route_get_professor_performance.png) · [RAM](reports/route_get_professor_ram.png)                                                                   |
| `GET /professor/{id}`                               |         14.41 |          3.03 |         24.20 |          5.38 |   1353.0 |   6308.9 |          476.6 / 476.7 |            18.1 / 18.1 | [Perf](reports/route_get_professor_id_performance.png) · [RAM](reports/route_get_professor_id_ram.png)                                                             |
| `PUT /professor/{id}`                               |         41.94 |         16.73 |         67.88 |         30.05 |    461.5 |   1148.5 |          483.3 / 485.0 |            18.1 / 18.1 | [Perf](reports/route_put_professor_id_performance.png) · [RAM](reports/route_put_professor_id_ram.png)                                                             |
| `DELETE /professor/{id}`                            |         27.50 |          9.58 |         50.91 |         18.47 |    358.4 |    980.1 |          486.0 / 487.1 |            18.1 / 18.1 | [Perf](reports/route_delete_professor_id_performance.png) · [RAM](reports/route_delete_professor_id_ram.png)                                                       |
| `POST /periodo/create`                              |         20.40 |          7.38 |         30.47 |         18.65 |    933.3 |   2605.3 |          490.0 / 492.9 |            18.1 / 18.1 | [Perf](reports/route_post_periodo_create_performance.png) · [RAM](reports/route_post_periodo_create_ram.png)                                                       |
| `GET /periodo`                                      |         22.08 |          4.41 |         42.74 |         10.48 |    866.4 |   4341.3 |          486.8 / 487.1 |            18.1 / 18.2 | [Perf](reports/route_get_periodo_performance.png) · [RAM](reports/route_get_periodo_ram.png)                                                                       |
| `GET /periodo/{id}`                                 |          9.80 |          3.37 |         16.61 |          7.42 |   1956.4 |   5793.1 |          492.5 / 497.8 |            18.2 / 18.2 | [Perf](reports/route_get_periodo_id_performance.png) · [RAM](reports/route_get_periodo_id_ram.png)                                                                 |
| `PUT /periodo/{id}`                                 |         18.88 |         15.29 |         49.41 |         25.56 |   1037.5 |   1249.5 |          498.0 / 498.2 |            18.2 / 18.2 | [Perf](reports/route_put_periodo_id_performance.png) · [RAM](reports/route_put_periodo_id_ram.png)                                                                 |
| `PATCH /periodo/add-turma-in-periodo/{periodoId}`   |         25.83 |          7.32 |         41.92 |         19.27 |    754.4 |   2603.4 |          498.5 / 499.0 |            18.2 / 18.2 | [Perf](reports/route_patch_periodo_add_turma_in_periodo_periodoid_performance.png) · [RAM](reports/route_patch_periodo_add_turma_in_periodo_periodoid_ram.png)     |
| `DELETE /periodo/{id}`                              |         24.61 |          7.85 |         50.28 |         14.58 |    789.0 |   2456.2 |          498.5 / 498.6 |            18.2 / 18.2 | [Perf](reports/route_delete_periodo_id_performance.png) · [RAM](reports/route_delete_periodo_id_ram.png)                                                           |
| `POST /materia/create`                              |         20.70 |          8.14 |         31.23 |         17.42 |    927.2 |   2366.2 |          498.9 / 499.0 |            18.2 / 18.2 | [Perf](reports/route_post_materia_create_performance.png) · [RAM](reports/route_post_materia_create_ram.png)                                                       |
| `GET /materia`                                      |         26.59 |         14.08 |         47.09 |         23.24 |    709.3 |   1341.9 |          499.3 / 499.4 |            18.3 / 18.3 | [Perf](reports/route_get_materia_performance.png) · [RAM](reports/route_get_materia_ram.png)                                                                       |
| `GET /materia/{id}`                                 |         14.00 |          3.65 |         23.46 |          6.24 |   1371.7 |   5164.9 |          499.4 / 499.5 |            18.3 / 18.3 | [Perf](reports/route_get_materia_id_performance.png) · [RAM](reports/route_get_materia_id_ram.png)                                                                 |
| `PUT /materia/{id}`                                 |         45.76 |         15.72 |         83.22 |         25.30 |    426.4 |   1219.5 |          499.8 / 499.9 |            18.3 / 18.3 | [Perf](reports/route_put_materia_id_performance.png) · [RAM](reports/route_put_materia_id_ram.png)                                                                 |
| `PATCH /materia/change-turma-materia/{materiaId}`   |         10.00 |         15.08 |         18.43 |         25.62 |   1923.8 |   1267.9 |          500.1 / 500.2 |            18.3 / 18.3 | [Perf](reports/route_patch_materia_change_turma_materia_materiaid_performance.png) · [RAM](reports/route_patch_materia_change_turma_materia_materiaid_ram.png)     |
| `PATCH /materia/add-periodo-in-materia/{materiaId}` |         25.39 |          8.41 |         37.38 |         23.33 |    756.9 |   2281.1 |          499.9 / 500.0 |            18.3 / 18.3 | [Perf](reports/route_patch_materia_add_periodo_in_materia_materiaid_performance.png) · [RAM](reports/route_patch_materia_add_periodo_in_materia_materiaid_ram.png) |
| `GET /materia/grid-materias/get`                    |         18.92 |          3.82 |         41.66 |          7.08 |   1022.2 |   5060.9 |          500.1 / 500.3 |            18.3 / 18.3 | [Perf](reports/route_get_materia_grid_materias_get_performance.png) · [RAM](reports/route_get_materia_grid_materias_get_ram.png)                                   |
| `GET /materia/grid-materia/get-periodos`            |         24.83 |          5.65 |         50.65 |         10.65 |    772.8 |   3377.1 |          500.7 / 500.9 |            18.3 / 18.3 | [Perf](reports/route_get_materia_grid_materia_get_periodos_performance.png) · [RAM](reports/route_get_materia_grid_materia_get_periodos_ram.png)                   |
| `GET /materia/materias-of-aluno/{alunoId}`          |         28.27 |         13.94 |         47.06 |         21.95 |    669.9 |   1360.3 |          501.1 / 501.2 |            18.4 / 18.4 | [Perf](reports/route_get_materia_materias_of_aluno_alunoid_performance.png) · [RAM](reports/route_get_materia_materias_of_aluno_alunoid_ram.png)                   |
| `DELETE /materia/{id}`                              |         29.96 |          7.24 |         64.52 |         16.30 |    653.8 |   2665.8 |          501.6 / 501.9 |            18.4 / 18.4 | [Perf](reports/route_delete_materia_id_performance.png) · [RAM](reports/route_delete_materia_id_ram.png)                                                           |
| `POST /aluno/create`                                |         20.40 |          8.34 |         30.18 |         17.58 |    943.9 |   2344.1 |          502.1 / 502.3 |            18.4 / 18.4 | [Perf](reports/route_post_aluno_create_performance.png) · [RAM](reports/route_post_aluno_create_ram.png)                                                           |
| `GET /aluno`                                        |         19.48 |          4.00 |         34.90 |          8.24 |    989.1 |   4771.7 |          503.2 / 503.4 |            18.5 / 18.5 | [Perf](reports/route_get_aluno_performance.png) · [RAM](reports/route_get_aluno_ram.png)                                                                           |
| `GET /aluno/{id}`                                   |          8.73 |          3.00 |         16.14 |          6.30 |   2178.4 |   6443.1 |          503.4 / 503.4 |            18.5 / 18.5 | [Perf](reports/route_get_aluno_id_performance.png) · [RAM](reports/route_get_aluno_id_ram.png)                                                                     |
| `PUT /aluno/{id}`                                   |         32.94 |         15.42 |         55.03 |         26.00 |    583.6 |   1242.9 |          503.5 / 503.5 |            18.5 / 18.5 | [Perf](reports/route_put_aluno_id_performance.png) · [RAM](reports/route_put_aluno_id_ram.png)                                                                     |
| `PATCH /aluno/turma/change`                         |         16.26 |          7.02 |         28.81 |         10.22 |   1196.5 |   2676.6 |          503.7 / 503.7 |            18.5 / 18.5 | [Perf](reports/route_patch_aluno_turma_change_performance.png) · [RAM](reports/route_patch_aluno_turma_change_ram.png)                                             |
| `GET /aluno/overview/{id}`                          |         15.38 |          4.56 |         34.63 |          9.66 |   1264.1 |   4201.5 |          503.9 / 504.1 |            18.5 / 18.5 | [Perf](reports/route_get_aluno_overview_id_performance.png) · [RAM](reports/route_get_aluno_overview_id_ram.png)                                                   |
| `POST /aluno/nota-aluno/create`                     |         28.12 |          8.46 |         48.01 |         21.52 |    695.4 |   2267.1 |          504.2 / 504.3 |            18.5 / 18.5 | [Perf](reports/route_post_aluno_nota_aluno_create_performance.png) · [RAM](reports/route_post_aluno_nota_aluno_create_ram.png)                                     |
| `GET /aluno/nota-aluno/details`                     |         12.98 |          3.89 |         21.86 |          7.38 |   1498.6 |   4899.3 |          504.3 / 504.5 |            18.5 / 18.5 | [Perf](reports/route_get_aluno_nota_aluno_details_performance.png) · [RAM](reports/route_get_aluno_nota_aluno_details_ram.png)                                     |
| `DELETE /aluno/{id}`                                |         18.06 |          7.17 |         29.25 |         22.46 |   1073.2 |   2696.5 |          505.2 / 506.0 |            18.5 / 18.5 | [Perf](reports/route_delete_aluno_id_performance.png) · [RAM](reports/route_delete_aluno_id_ram.png)                                                               |

## 6. Comparação de Volume de Código (LOC e Arquivos)

Contagem automatizada de todos os arquivos `.rs` dentro de `src/` em `rust-alunos` comparada a todos os arquivos `.java` dentro de `src/main/java/com/alunos/scholl` em `java-alunos`:

| Métrica                                    | Java (`src/main/java/com/alunos/scholl`) | Rust (`src/`) | Diferença          |
| ------------------------------------------ | ---------------------------------------: | ------------: | ------------------ |
| Quantidade de Arquivos                     |                            101 (`.java`) |    91 (`.rs`) | Java +10 (+11.0%)  |
| Total de Linhas                            |                                     3708 |          4280 | Rust +572 (+15.4%) |
| Linhas de Código (sem brancos/comentários) |                                     3003 |          3770 | Rust +767 (+25.5%) |
| Linhas em Branco                           |                                      705 |           509 | -                  |
| Linhas de Comentário                       |                                        0 |             1 | -                  |
| Média de Linhas de Código por Arquivo      |                                     29.7 |          41.4 | -                  |

### Análise Técnica do Volume de Código

- **Java (Spring Boot):** Exige um arquivo separado por classe/record pública (DTOs de request/response, entidades JPA, exceções customizadas e repositórios), o que eleva a quantidade total de arquivos, enquanto anotações do Spring Data JPA e Lombok reduzem código repetitivo de acesso a dados.
- **Rust (Axum + Diesel):** Agrupa múltiplos structs, DTOs e handlers no mesmo módulo/arquivo `.rs`, reduzindo o número de arquivos físicos, mas requer mapeamento explícito de queries Diesel, conversões de erro e structs de serialização sem reflexão em tempo de execução.

## 7. Análise Comparativa dos Resultados

1. **Consumo de Memória RAM:** O contraste mais expressivo do benchmark está na memória. O container **Rust** consumiu em média **18.09 MB** (pico de **18.48 MB**), enquanto o container **Java (JVM + Spring Boot)** consumiu em média **485.50 MB** (pico de **506.00 MB**) — cerca de **26.8x mais memória** devido ao overhead da JVM, Garbage Collector e metadados do Spring/Hibernate.
2. **Desempenho em Rotas CRUD e Consultas (35 rotas sem Bcrypt):** Excluindo as 3 rotas que executam hash criptográfico Bcrypt, a latência média foi de **23.61 ms** em Java vs. **7.84 ms** em Rust, com throughput médio de **984.5 req/s** em Java vs. **3392.5 req/s** em Rust.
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

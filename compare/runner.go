package compare

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pedro-makoski/test-rust-java/routes"
)

// RunConfig defines identical load parameters applied to both Java and Rust backends.
type RunConfig struct {
	BaseURL           string
	ContainerName     string
	Language          string
	Concurrency       int
	RequestsPerRoute  int
	BcryptConcurrency int
	BcryptRequests    int
	RAMSampleInterval time.Duration
}

type seedData struct {
	OwnerEmail       string
	OwnerPassword    string
	Auth             routes.AuthContext
	Turma1ID         string
	Turma2ID         string
	ProfessorID      string
	PeriodoID        string
	MateriaID        string
	AlunoID          string
	ExtraTurmaIDs    []string
	ExtraPeriodoIDs  []string
	ExtraAlunoIDs    []string
	DeleteAlunoIDs   []string
	DeleteMateriaIDs []string
	DeletePeriodoIDs []string
	DeleteProfIDs    []string
}

type routeCase struct {
	Name        string
	Method      string
	Path        string
	Requests    int
	Concurrency int
	Exec        func(ctx context.Context, idx int) routes.RouteResult
}

// RunLanguageSuite executes the full 38-route benchmark suite against a running backend.
func RunLanguageSuite(ctx context.Context, cfg RunConfig) (LanguageResult, error) {
	startedAt := time.Now()
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        cfg.Concurrency * 2,
			MaxIdleConnsPerHost: cfg.Concurrency * 2,
			IdleConnTimeout:     60 * time.Second,
		},
	}

	fmt.Printf("[%s] Seeding prerequisite entities...\n", cfg.Language)
	seed, err := seedEntities(ctx, cfg, client)
	if err != nil {
		return LanguageResult{}, fmt.Errorf("seed %s: %w", cfg.Language, err)
	}

	// Start a continuous suite-wide RAM monitor to capture overall RAM timeline.
	suiteMonitor := StartRAMMonitor(cfg.ContainerName, cfg.RAMSampleInterval)

	cases := buildRouteCases(cfg, seed)
	results := make([]RouteMetrics, 0, len(cases))

	for i, rc := range cases {
		fmt.Printf("[%s] (%02d/%02d) %-48s (n=%d, c=%d)... ",
			cfg.Language, i+1, len(cases), rc.Name, rc.Requests, rc.Concurrency)
		m := executeRouteCase(ctx, cfg.ContainerName, cfg.RAMSampleInterval, rc)
		fmt.Printf("ok=%d/%d avg=%.2fms p95=%.2fms rps=%.1f ram=%.1fMB\n",
			m.SuccessCount, m.TotalRequests, m.AvgLatencyMs, m.P95LatencyMs, m.ThroughputRPS, m.AvgRAMMB)
		results = append(results, m)
	}

	timelineRAM := suiteMonitor.Stop()
	finishedAt := time.Now()

	return aggregateLanguageResult(cfg, startedAt, finishedAt, results, timelineRAM), nil
}

func seedEntities(ctx context.Context, cfg RunConfig, client *http.Client) (*seedData, error) {
	baseAuth := routes.AuthContext{
		BaseURL: cfg.BaseURL,
		Client:  client,
	}

	ownerEmail := "owner.bench@school.test"
	ownerPass := "BenchPass123!"

	res := routes.CreateAccount(ctx, baseAuth, routes.CreateAccountRequest{
		Email:          ownerEmail,
		Senha:          ownerPass,
		DataNascimento: "1990-05-15",
		Nome:           "Owner",
		Sobrenome:      "Benchmark",
	})
	if !res.Success() || res.SetJWTCookie == "" {
		return nil, fmt.Errorf("create owner account failed: status=%d err=%v body=%s", res.StatusCode, res.Err, string(res.Body))
	}

	auth := routes.AuthContext{
		BaseURL:   cfg.BaseURL,
		Client:    client,
		JWTCookie: res.SetJWTCookie,
	}

	createTurma := func(name string) (string, error) {
		r := routes.CreateTurma(ctx, auth, routes.CreateTurmaRequest{
			Nome:          name,
			TipoTurma:     "SUPERIOR",
			TamanhoMaximo: 50,
		})
		if !r.Success() {
			return "", fmt.Errorf("create turma %s: status=%d err=%v body=%s", name, r.StatusCode, r.Err, string(r.Body))
		}
		var out routes.CreateTurmaResponse
		if err := json.Unmarshal(r.Body, &out); err != nil {
			return "", err
		}
		return out.IDTurma, nil
	}

	createProf := func(idx int) (string, error) {
		r := routes.CreateProfessor(ctx, auth, routes.CreateProfessorRequest{
			Email:          fmt.Sprintf("seed.prof.%d@school.test", idx),
			Senha:          "ProfPass123!",
			Nome:           fmt.Sprintf("Professor %d", idx),
			Sobrenome:      "Seed",
			DataNascimento: "1985-03-10",
		})
		if !r.Success() {
			return "", fmt.Errorf("create professor %d: status=%d err=%v body=%s", idx, r.StatusCode, r.Err, string(r.Body))
		}
		var out routes.CreateProfessorResponse
		if err := json.Unmarshal(r.Body, &out); err != nil {
			return "", err
		}
		return out.ProfessorID, nil
	}

	createPeriodo := func(idx int) (string, error) {
		r := routes.CreatePeriodo(ctx, auth, routes.CreatePeriodoRequest{
			TipoPeriodo: "SEMESTRAL",
			Inicio:      "2026-01-01",
			Fim:         "2026-06-30",
		})
		if !r.Success() {
			return "", fmt.Errorf("create periodo %d: status=%d err=%v body=%s", idx, r.StatusCode, r.Err, string(r.Body))
		}
		var out routes.CreatePeriodoResponse
		if err := json.Unmarshal(r.Body, &out); err != nil {
			return "", err
		}
		return out.IDPeriodo, nil
	}

	createMateria := func(name, profID, turmaID string) (string, error) {
		r := routes.CreateMateria(ctx, auth, routes.CreateMateriaRequest{
			Nome:        name,
			ProfessorID: profID,
			TurmaID:     turmaID,
		})
		if !r.Success() {
			return "", fmt.Errorf("create materia %s: status=%d err=%v body=%s", name, r.StatusCode, r.Err, string(r.Body))
		}
		var out routes.CreateMateriaResponse
		if err := json.Unmarshal(r.Body, &out); err != nil {
			return "", err
		}
		return out.MateriaID, nil
	}

	createAluno := func(name, turmaID string) (string, error) {
		r := routes.CreateAluno(ctx, auth, routes.CreateAlunoRequest{
			IDTurma:        turmaID,
			Nome:           name,
			DataNascimento: "2005-08-20",
			NomePai:        "Carlos Silva",
			NomeMae:        "Maria Silva",
		})
		if !r.Success() {
			return "", fmt.Errorf("create aluno %s: status=%d err=%v body=%s", name, r.StatusCode, r.Err, string(r.Body))
		}
		var out routes.CreateAlunoResponse
		if err := json.Unmarshal(r.Body, &out); err != nil {
			return "", err
		}
		return out.IDAluno, nil
	}

	turma1, err := createTurma("Turma Principal A")
	if err != nil {
		return nil, err
	}
	turma2, err := createTurma("Turma Secundaria B")
	if err != nil {
		return nil, err
	}
	prof1, err := createProf(0)
	if err != nil {
		return nil, err
	}
	periodo1, err := createPeriodo(0)
	if err != nil {
		return nil, err
	}
	materia1, err := createMateria("Matematica Aplicada", prof1, turma1)
	if err != nil {
		return nil, err
	}
	aluno1, err := createAluno("Joao Pedro", turma1)
	if err != nil {
		return nil, err
	}

	// Link primary entities so grid/overview/details endpoints return populated data.
	if r := routes.AddTurmaInPeriodo(ctx, auth, periodo1, turma1); !r.Success() {
		return nil, fmt.Errorf("link turma1-periodo1: status=%d body=%s", r.StatusCode, string(r.Body))
	}
	if r := routes.AddPeriodoInMateria(ctx, auth, materia1, periodo1); !r.Success() {
		return nil, fmt.Errorf("link materia1-periodo1: status=%d body=%s", r.StatusCode, string(r.Body))
	}
	if r := routes.AddNotaToAluno(ctx, auth, routes.AddNotaRequest{
		Nota: 92.5,
		DetailsNota: []routes.DetailsNota{
			{Description: "Prova 1", Nota: 90.0},
			{Description: "Trabalho 1", Nota: 95.0},
		},
		IDAluno:   aluno1,
		IDPeriodo: periodo1,
		MateriaID: materia1,
	}); !r.Success() {
		return nil, fmt.Errorf("seed nota aluno1: status=%d body=%s", r.StatusCode, string(r.Body))
	}

	seed := &seedData{
		OwnerEmail:       ownerEmail,
		OwnerPassword:    ownerPass,
		Auth:             auth,
		Turma1ID:         turma1,
		Turma2ID:         turma2,
		ProfessorID:      prof1,
		PeriodoID:        periodo1,
		MateriaID:        materia1,
		AlunoID:          aluno1,
		ExtraTurmaIDs:    make([]string, cfg.RequestsPerRoute),
		ExtraPeriodoIDs:  make([]string, cfg.RequestsPerRoute),
		ExtraAlunoIDs:    make([]string, cfg.RequestsPerRoute),
		DeleteAlunoIDs:   make([]string, cfg.RequestsPerRoute),
		DeleteMateriaIDs: make([]string, cfg.RequestsPerRoute),
		DeletePeriodoIDs: make([]string, cfg.RequestsPerRoute),
		DeleteProfIDs:    make([]string, cfg.BcryptRequests),
	}

	// Pre-seed unique entities for PATCH link routes and DELETE routes.
	for i := 0; i < cfg.RequestsPerRoute; i++ {
		id, err := createTurma(fmt.Sprintf("Turma Link %d", i))
		if err != nil {
			return nil, err
		}
		seed.ExtraTurmaIDs[i] = id

		pid, err := createPeriodo(i + 1)
		if err != nil {
			return nil, err
		}
		seed.ExtraPeriodoIDs[i] = pid

		aid, err := createAluno(fmt.Sprintf("Aluno Nota %d", i), turma1)
		if err != nil {
			return nil, err
		}
		seed.ExtraAlunoIDs[i] = aid

		daid, err := createAluno(fmt.Sprintf("Aluno Del %d", i), turma1)
		if err != nil {
			return nil, err
		}
		seed.DeleteAlunoIDs[i] = daid

		dmid, err := createMateria(fmt.Sprintf("Materia Del %d", i), prof1, turma1)
		if err != nil {
			return nil, err
		}
		seed.DeleteMateriaIDs[i] = dmid

		dpid, err := createPeriodo(cfg.RequestsPerRoute + i + 10)
		if err != nil {
			return nil, err
		}
		seed.DeletePeriodoIDs[i] = dpid
	}

	for i := 0; i < cfg.BcryptRequests; i++ {
		prid, err := createProf(i + 1)
		if err != nil {
			return nil, err
		}
		seed.DeleteProfIDs[i] = prid
	}

	return seed, nil
}

func buildRouteCases(cfg RunConfig, s *seedData) []routeCase {
	n := cfg.RequestsPerRoute
	c := cfg.Concurrency
	bn := cfg.BcryptRequests
	bc := cfg.BcryptConcurrency

	return []routeCase{
		// User (4 routes)
		{
			Name: "POST /user/create-account", Method: "POST", Path: "/user/create-account",
			Requests: bn, Concurrency: bc,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.CreateAccount(ctx, routes.AuthContext{BaseURL: s.Auth.BaseURL, Client: s.Auth.Client}, routes.CreateAccountRequest{
					Email:          fmt.Sprintf("bench.user.%d@school.test", idx),
					Senha:          "BenchPass123!",
					DataNascimento: "1995-04-12",
					Nome:           "Usuario",
					Sobrenome:      fmt.Sprintf("Teste %d", idx),
				})
			},
		},
		{
			Name: "POST /user/login", Method: "POST", Path: "/user/login",
			Requests: bn, Concurrency: bc,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.Login(ctx, routes.AuthContext{BaseURL: s.Auth.BaseURL, Client: s.Auth.Client}, routes.LoginRequest{
					Email: s.OwnerEmail,
					Senha: s.OwnerPassword,
				})
			},
		},
		{
			Name: "GET /user/me", Method: "GET", Path: "/user/me",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetMe(ctx, s.Auth)
			},
		},
		{
			Name: "DELETE /user/deslogin", Method: "DELETE", Path: "/user/deslogin",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.Deslogin(ctx, s.Auth)
			},
		},

		// Turma (4 routes)
		{
			Name: "POST /turma/create", Method: "POST", Path: "/turma/create",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.CreateTurma(ctx, s.Auth, routes.CreateTurmaRequest{
					Nome:          fmt.Sprintf("Turma Bench %d", idx),
					TipoTurma:     "MEDIO",
					TamanhoMaximo: 40,
				})
			},
		},
		{
			Name: "GET /turma", Method: "GET", Path: "/turma",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetTurmas(ctx, s.Auth, "", 0)
			},
		},
		{
			Name: "GET /turma/{id}", Method: "GET", Path: "/turma/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetTurmaByID(ctx, s.Auth, s.Turma1ID)
			},
		},
		{
			Name: "PUT /turma/{id}", Method: "PUT", Path: "/turma/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.PutTurma(ctx, s.Auth, s.Turma1ID, routes.PutTurmaRequest{
					Nome:          fmt.Sprintf("Turma Principal Atualizada %d", idx),
					TipoTurma:     "SUPERIOR",
					TamanhoMaximo: 60,
				})
			},
		},

		// Professor (5 routes)
		{
			Name: "POST /professor/create", Method: "POST", Path: "/professor/create",
			Requests: bn, Concurrency: bc,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.CreateProfessor(ctx, s.Auth, routes.CreateProfessorRequest{
					Email:          fmt.Sprintf("bench.prof.%d@school.test", idx),
					Senha:          "ProfPass123!",
					Nome:           "Professor",
					Sobrenome:      fmt.Sprintf("Bench %d", idx),
					DataNascimento: "1982-11-20",
				})
			},
		},
		{
			Name: "GET /professor", Method: "GET", Path: "/professor",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetProfessores(ctx, s.Auth, "", 0)
			},
		},
		{
			Name: "GET /professor/{id}", Method: "GET", Path: "/professor/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetProfessorByID(ctx, s.Auth, s.ProfessorID)
			},
		},
		{
			Name: "PUT /professor/{id}", Method: "PUT", Path: "/professor/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.PutProfessor(ctx, s.Auth, s.ProfessorID, routes.PutProfessorRequest{
					Nome:           "Professor",
					Sobrenome:      fmt.Sprintf("Atualizado %d", idx),
					DataNascimento: "1985-03-10",
				})
			},
		},
		{
			Name: "DELETE /professor/{id}", Method: "DELETE", Path: "/professor/{id}",
			Requests: bn, Concurrency: bc,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.DeleteProfessor(ctx, s.Auth, s.DeleteProfIDs[idx])
			},
		},

		// Periodo (6 routes)
		{
			Name: "POST /periodo/create", Method: "POST", Path: "/periodo/create",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.CreatePeriodo(ctx, s.Auth, routes.CreatePeriodoRequest{
					TipoPeriodo: "TRIMESTRAL",
					Inicio:      "2026-02-01",
					Fim:         "2026-05-01",
				})
			},
		},
		{
			Name: "GET /periodo", Method: "GET", Path: "/periodo",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetPeriodos(ctx, s.Auth, 0)
			},
		},
		{
			Name: "GET /periodo/{id}", Method: "GET", Path: "/periodo/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetPeriodoByID(ctx, s.Auth, s.PeriodoID)
			},
		},
		{
			Name: "PUT /periodo/{id}", Method: "PUT", Path: "/periodo/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.PutPeriodo(ctx, s.Auth, s.PeriodoID, routes.PutPeriodoRequest{
					TipoPeriodo: "SEMESTRAL",
					Inicio:      "2026-01-01",
					Fim:         "2026-07-01",
				})
			},
		},
		{
			Name: "PATCH /periodo/add-turma-in-periodo/{periodoId}", Method: "PATCH", Path: "/periodo/add-turma-in-periodo/{periodoId}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.AddTurmaInPeriodo(ctx, s.Auth, s.PeriodoID, s.ExtraTurmaIDs[idx])
			},
		},
		{
			Name: "DELETE /periodo/{id}", Method: "DELETE", Path: "/periodo/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.DeletePeriodo(ctx, s.Auth, s.DeletePeriodoIDs[idx])
			},
		},

		// Materia (10 routes)
		{
			Name: "POST /materia/create", Method: "POST", Path: "/materia/create",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.CreateMateria(ctx, s.Auth, routes.CreateMateriaRequest{
					Nome:        fmt.Sprintf("Materia Bench %d", idx),
					ProfessorID: s.ProfessorID,
					TurmaID:     s.Turma1ID,
				})
			},
		},
		{
			Name: "GET /materia", Method: "GET", Path: "/materia",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetMaterias(ctx, s.Auth, "", 0)
			},
		},
		{
			Name: "GET /materia/{id}", Method: "GET", Path: "/materia/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetMateriaByID(ctx, s.Auth, s.MateriaID)
			},
		},
		{
			Name: "PUT /materia/{id}", Method: "PUT", Path: "/materia/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.PutMateria(ctx, s.Auth, s.MateriaID, routes.PutMateriaRequest{
					Nome:        fmt.Sprintf("Matematica Atualizada %d", idx),
					ProfessorID: s.ProfessorID,
					TurmaID:     s.Turma1ID,
				})
			},
		},
		{
			Name: "PATCH /materia/change-turma-materia/{materiaId}", Method: "PATCH", Path: "/materia/change-turma-materia/{materiaId}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.ChangeTurmaMateria(ctx, s.Auth, s.MateriaID, s.Turma1ID)
			},
		},
		{
			Name: "PATCH /materia/add-periodo-in-materia/{materiaId}", Method: "PATCH", Path: "/materia/add-periodo-in-materia/{materiaId}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.AddPeriodoInMateria(ctx, s.Auth, s.MateriaID, s.ExtraPeriodoIDs[idx])
			},
		},
		{
			Name: "GET /materia/grid-materias/get", Method: "GET", Path: "/materia/grid-materias/get",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetGridMaterias(ctx, s.Auth, s.PeriodoID, s.MateriaID)
			},
		},
		{
			Name: "GET /materia/grid-materia/get-periodos", Method: "GET", Path: "/materia/grid-materia/get-periodos",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetPeriodosOfMateria(ctx, s.Auth, s.MateriaID, 0)
			},
		},
		{
			Name: "GET /materia/materias-of-aluno/{alunoId}", Method: "GET", Path: "/materia/materias-of-aluno/{alunoId}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetMateriasOfAluno(ctx, s.Auth, s.AlunoID, 0)
			},
		},
		{
			Name: "DELETE /materia/{id}", Method: "DELETE", Path: "/materia/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.DeleteMateria(ctx, s.Auth, s.DeleteMateriaIDs[idx])
			},
		},

		// Aluno (9 routes)
		{
			Name: "POST /aluno/create", Method: "POST", Path: "/aluno/create",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.CreateAluno(ctx, s.Auth, routes.CreateAlunoRequest{
					IDTurma:        s.Turma1ID,
					Nome:           fmt.Sprintf("Aluno Bench %d", idx),
					DataNascimento: "2006-05-10",
					NomePai:        "Jose Souza",
					NomeMae:        "Ana Souza",
				})
			},
		},
		{
			Name: "GET /aluno", Method: "GET", Path: "/aluno",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetAlunos(ctx, s.Auth, "", 0)
			},
		},
		{
			Name: "GET /aluno/{id}", Method: "GET", Path: "/aluno/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetAlunoByID(ctx, s.Auth, s.AlunoID)
			},
		},
		{
			Name: "PUT /aluno/{id}", Method: "PUT", Path: "/aluno/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.PutAluno(ctx, s.Auth, s.AlunoID, routes.PutAlunoRequest{
					Nome:           fmt.Sprintf("Joao Pedro Atualizado %d", idx),
					DataNascimento: "2005-08-20",
					NomePai:        "Carlos Silva",
					NomeMae:        "Maria Silva",
				})
			},
		},
		{
			Name: "PATCH /aluno/turma/change", Method: "PATCH", Path: "/aluno/turma/change",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				targetTurma := s.Turma1ID
				if idx%2 == 1 {
					targetTurma = s.Turma2ID
				}
				return routes.ChangeAlunoTurma(ctx, s.Auth, s.ExtraAlunoIDs[idx], targetTurma)
			},
		},
		{
			Name: "GET /aluno/overview/{id}", Method: "GET", Path: "/aluno/overview/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetAlunoOverview(ctx, s.Auth, s.AlunoID)
			},
		},
		{
			Name: "POST /aluno/nota-aluno/create", Method: "POST", Path: "/aluno/nota-aluno/create",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.AddNotaToAluno(ctx, s.Auth, routes.AddNotaRequest{
					Nota: 85.0,
					DetailsNota: []routes.DetailsNota{
						{Description: "Avaliacao Parcial", Nota: 85.0},
					},
					IDAluno:   s.ExtraAlunoIDs[idx],
					IDPeriodo: s.PeriodoID,
					MateriaID: s.MateriaID,
				})
			},
		},
		{
			Name: "GET /aluno/nota-aluno/details", Method: "GET", Path: "/aluno/nota-aluno/details",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, _ int) routes.RouteResult {
				return routes.GetNotaAlunoDetails(ctx, s.Auth, s.AlunoID, s.MateriaID, s.PeriodoID)
			},
		},
		{
			Name: "DELETE /aluno/{id}", Method: "DELETE", Path: "/aluno/{id}",
			Requests: n, Concurrency: c,
			Exec: func(ctx context.Context, idx int) routes.RouteResult {
				return routes.DeleteAluno(ctx, s.Auth, s.DeleteAlunoIDs[idx])
			},
		},
	}
}

func executeRouteCase(ctx context.Context, containerName string, ramInterval time.Duration, rc routeCase) RouteMetrics {
	ramMon := StartRAMMonitor(containerName, ramInterval)

	latenciesMs := make([]float64, rc.Requests)
	var successCount int64
	var errorCount int64

	jobs := make(chan int, rc.Requests)
	for i := 0; i < rc.Requests; i++ {
		jobs <- i
	}
	close(jobs)

	start := time.Now()
	var wg sync.WaitGroup
	workers := rc.Concurrency
	if workers > rc.Requests {
		workers = rc.Requests
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				res := rc.Exec(ctx, idx)
				latenciesMs[idx] = float64(res.Latency.Microseconds()) / 1000.0
				if res.Success() {
					atomic.AddInt64(&successCount, 1)
				} else {
					atomic.AddInt64(&errorCount, 1)
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	ramSamples := ramMon.Stop()

	durationSec := elapsed.Seconds()
	if durationSec <= 0 {
		durationSec = 0.001
	}

	sort.Float64s(latenciesMs)
	var sumLat float64
	for _, v := range latenciesMs {
		sumLat += v
	}

	avgRAM, peakRAM := summarizeRAM(ramSamples)

	return RouteMetrics{
		Name:          rc.Name,
		Slug:          slugify(rc.Name),
		Method:        rc.Method,
		Path:          rc.Path,
		TotalRequests: rc.Requests,
		Concurrency:   rc.Concurrency,
		SuccessCount:  int(successCount),
		ErrorCount:    int(errorCount),
		SuccessRate:   (float64(successCount) / float64(rc.Requests)) * 100.0,
		DurationMs:    float64(elapsed.Microseconds()) / 1000.0,
		ThroughputRPS: float64(rc.Requests) / durationSec,
		MinLatencyMs:  latenciesMs[0],
		MaxLatencyMs:  latenciesMs[len(latenciesMs)-1],
		AvgLatencyMs:  sumLat / float64(len(latenciesMs)),
		P50LatencyMs:  percentile(latenciesMs, 50),
		P95LatencyMs:  percentile(latenciesMs, 95),
		P99LatencyMs:  percentile(latenciesMs, 99),
		AvgRAMMB:      avgRAM,
		PeakRAMMB:     peakRAM,
		RAMSamples:    ramSamples,
	}
}

func aggregateLanguageResult(cfg RunConfig, startedAt, finishedAt time.Time, routes []RouteMetrics, timelineRAM []RAMSample) LanguageResult {
	var sumAvg, sumP50, sumP95, sumP99, sumRPS, sumSuccess float64
	for _, r := range routes {
		sumAvg += r.AvgLatencyMs
		sumP50 += r.P50LatencyMs
		sumP95 += r.P95LatencyMs
		sumP99 += r.P99LatencyMs
		sumRPS += r.ThroughputRPS
		sumSuccess += r.SuccessRate
	}
	count := float64(len(routes))
	avgRAM, peakRAM := summarizeRAM(timelineRAM)

	// Ensure peak RAM reflects the maximum observed across both route monitors and suite monitor.
	for _, r := range routes {
		if r.PeakRAMMB > peakRAM {
			peakRAM = r.PeakRAMMB
		}
	}

	return LanguageResult{
		Language:                cfg.Language,
		ContainerName:           cfg.ContainerName,
		StartedAt:               startedAt,
		FinishedAt:              finishedAt,
		Routes:                  routes,
		OverallAvgLatencyMs:     sumAvg / count,
		OverallP50LatencyMs:     sumP50 / count,
		OverallP95LatencyMs:     sumP95 / count,
		OverallP99LatencyMs:     sumP99 / count,
		OverallAvgThroughputRPS: sumRPS / count,
		OverallAvgRAMMB:         avgRAM,
		OverallPeakRAMMB:        peakRAM,
		OverallSuccessRate:      sumSuccess / count,
		TimelineRAMSamples:      timelineRAM,
	}
}

func summarizeRAM(samples []RAMSample) (avg, peak float64) {
	if len(samples) == 0 {
		return 0, 0
	}
	var sum float64
	for _, s := range samples {
		sum += s.MemoryMB
		if s.MemoryMB > peak {
			peak = s.MemoryMB
		}
	}
	return sum / float64(len(samples)), peak
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := (p / 100.0) * float64(len(sorted)-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))
	if lower == upper {
		return sorted[lower]
	}
	weight := rank - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(s)
	s = nonAlnum.ReplaceAllString(s, "_")
	return strings.Trim(s, "_")
}

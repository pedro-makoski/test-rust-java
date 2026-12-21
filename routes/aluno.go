package routes

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type CreateAlunoRequest struct {
	IDTurma        string `json:"idTurma"`
	Nome           string `json:"nome"`
	DataNascimento string `json:"dataNascimento"`
	NomePai        string `json:"nomePai"`
	NomeMae        string `json:"nomeMae"`
}

type PutAlunoRequest struct {
	Nome           string `json:"nome"`
	DataNascimento string `json:"dataNascimento"`
	NomePai        string `json:"nomePai"`
	NomeMae        string `json:"nomeMae"`
}

type CreateAlunoResponse struct {
	IDAluno string `json:"idAluno"`
}

type DetailsNota struct {
	Description string  `json:"description"`
	Nota        float64 `json:"nota"`
}

type AddNotaRequest struct {
	Nota        float64       `json:"nota"`
	DetailsNota []DetailsNota `json:"detailsNota"`
	IDAluno     string        `json:"idAluno"`
	IDPeriodo   string        `json:"idPeriodo"`
	MateriaID   string        `json:"materiaId"`
}

func CreateAluno(ctx context.Context, auth AuthContext, req CreateAlunoRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/aluno/create", req)
}

func GetAlunos(ctx context.Context, auth AuthContext, searchTerm string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("searchTerm", searchTerm)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/aluno?"+q.Encode(), nil)
}

func GetAlunoByID(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/aluno/"+url.PathEscape(id), nil)
}

func PutAluno(ctx context.Context, auth AuthContext, id string, req PutAlunoRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPut, "/aluno/"+url.PathEscape(id), req)
}

func DeleteAluno(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/aluno/"+url.PathEscape(id), nil)
}

func ChangeAlunoTurma(ctx context.Context, auth AuthContext, alunoID, turmaID string) RouteResult {
	q := url.Values{}
	q.Set("alunoId", alunoID)
	q.Set("turmaId", turmaID)
	return doJSONRequest(ctx, auth, http.MethodPatch, "/aluno/turma/change?"+q.Encode(), nil)
}

func GetAlunoOverview(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/aluno/overview/"+url.PathEscape(id), nil)
}

func AddNotaToAluno(ctx context.Context, auth AuthContext, req AddNotaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/aluno/nota-aluno/create", req)
}

func GetNotaAlunoDetails(ctx context.Context, auth AuthContext, alunoID, materiaID, periodoID string) RouteResult {
	q := url.Values{}
	q.Set("idAluno", alunoID)
	q.Set("idMateria", materiaID)
	q.Set("idPeriodo", periodoID)
	return doJSONRequest(ctx, auth, http.MethodGet, "/aluno/nota-aluno/details?"+q.Encode(), nil)
}

package routes

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type CreateMateriaRequest struct {
	Nome        string `json:"nome"`
	ProfessorID string `json:"professorId"`
	TurmaID     string `json:"turmaId"`
}

type PutMateriaRequest struct {
	Nome        string `json:"nome"`
	ProfessorID string `json:"professorId"`
	TurmaID     string `json:"turmaId"`
}

type CreateMateriaResponse struct {
	MateriaID string `json:"materiaId"`
}

// CreateMateria executes POST /materia/create.
func CreateMateria(ctx context.Context, auth AuthContext, req CreateMateriaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/materia/create", req)
}

// GetMaterias executes GET /materia.
func GetMaterias(ctx context.Context, auth AuthContext, term string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("term", term)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia?"+q.Encode(), nil)
}

// GetMateriaByID executes GET /materia/{id}.
func GetMateriaByID(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia/"+url.PathEscape(id), nil)
}

// PutMateria executes PUT /materia/{id}.
func PutMateria(ctx context.Context, auth AuthContext, id string, req PutMateriaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPut, "/materia/"+url.PathEscape(id), req)
}

// DeleteMateria executes DELETE /materia/{id}.
func DeleteMateria(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/materia/"+url.PathEscape(id), nil)
}

// ChangeTurmaMateria executes PATCH /materia/change-turma-materia/{materiaId}?turmaId=...
func ChangeTurmaMateria(ctx context.Context, auth AuthContext, materiaID, turmaID string) RouteResult {
	q := url.Values{}
	q.Set("turmaId", turmaID)
	path := "/materia/change-turma-materia/" + url.PathEscape(materiaID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodPatch, path, nil)
}

// AddPeriodoInMateria executes PATCH /materia/add-periodo-in-materia/{materiaId}?periodoId=...
func AddPeriodoInMateria(ctx context.Context, auth AuthContext, materiaID, periodoID string) RouteResult {
	q := url.Values{}
	q.Set("periodoId", periodoID)
	path := "/materia/add-periodo-in-materia/" + url.PathEscape(materiaID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodPatch, path, nil)
}

// GetGridMaterias executes GET /materia/grid-materias/get?periodoId=...&materiaId=...
func GetGridMaterias(ctx context.Context, auth AuthContext, periodoID, materiaID string) RouteResult {
	q := url.Values{}
	q.Set("periodoId", periodoID)
	q.Set("materiaId", materiaID)
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia/grid-materias/get?"+q.Encode(), nil)
}

// GetPeriodosOfMateria executes GET /materia/grid-materia/get-periodos?idMateria=...&pageNumber=...
func GetPeriodosOfMateria(ctx context.Context, auth AuthContext, materiaID string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("idMateria", materiaID)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia/grid-materia/get-periodos?"+q.Encode(), nil)
}

// GetMateriasOfAluno executes GET /materia/materias-of-aluno/{alunoId}?pageNumber=...
func GetMateriasOfAluno(ctx context.Context, auth AuthContext, alunoID string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	path := "/materia/materias-of-aluno/" + url.PathEscape(alunoID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodGet, path, nil)
}

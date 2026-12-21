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

func CreateMateria(ctx context.Context, auth AuthContext, req CreateMateriaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/materia/create", req)
}

func GetMaterias(ctx context.Context, auth AuthContext, term string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("term", term)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia?"+q.Encode(), nil)
}

func GetMateriaByID(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia/"+url.PathEscape(id), nil)
}

func PutMateria(ctx context.Context, auth AuthContext, id string, req PutMateriaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPut, "/materia/"+url.PathEscape(id), req)
}

func DeleteMateria(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/materia/"+url.PathEscape(id), nil)
}

func ChangeTurmaMateria(ctx context.Context, auth AuthContext, materiaID, turmaID string) RouteResult {
	q := url.Values{}
	q.Set("turmaId", turmaID)
	path := "/materia/change-turma-materia/" + url.PathEscape(materiaID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodPatch, path, nil)
}

func AddPeriodoInMateria(ctx context.Context, auth AuthContext, materiaID, periodoID string) RouteResult {
	q := url.Values{}
	q.Set("periodoId", periodoID)
	path := "/materia/add-periodo-in-materia/" + url.PathEscape(materiaID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodPatch, path, nil)
}

func GetGridMaterias(ctx context.Context, auth AuthContext, periodoID, materiaID string) RouteResult {
	q := url.Values{}
	q.Set("periodoId", periodoID)
	q.Set("materiaId", materiaID)
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia/grid-materias/get?"+q.Encode(), nil)
}

func GetPeriodosOfMateria(ctx context.Context, auth AuthContext, materiaID string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("idMateria", materiaID)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/materia/grid-materia/get-periodos?"+q.Encode(), nil)
}

func GetMateriasOfAluno(ctx context.Context, auth AuthContext, alunoID string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	path := "/materia/materias-of-aluno/" + url.PathEscape(alunoID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodGet, path, nil)
}

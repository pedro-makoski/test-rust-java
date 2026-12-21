package routes

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type CreateProfessorRequest struct {
	Email          string `json:"email"`
	Senha          string `json:"senha"`
	Nome           string `json:"nome"`
	Sobrenome      string `json:"sobrenome"`
	DataNascimento string `json:"dataNascimento"`
}

type PutProfessorRequest struct {
	Nome           string `json:"nome"`
	Sobrenome      string `json:"sobrenome"`
	DataNascimento string `json:"dataNascimento"`
}

type CreateProfessorResponse struct {
	ProfessorID string `json:"professorId"`
}

// CreateProfessor executes POST /professor/create.
func CreateProfessor(ctx context.Context, auth AuthContext, req CreateProfessorRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/professor/create", req)
}

// GetProfessores executes GET /professor.
func GetProfessores(ctx context.Context, auth AuthContext, term string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("term", term)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/professor?"+q.Encode(), nil)
}

// GetProfessorByID executes GET /professor/{id}.
func GetProfessorByID(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/professor/"+url.PathEscape(id), nil)
}

// PutProfessor executes PUT /professor/{id}.
func PutProfessor(ctx context.Context, auth AuthContext, id string, req PutProfessorRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPut, "/professor/"+url.PathEscape(id), req)
}

// DeleteProfessor executes DELETE /professor/{id}.
func DeleteProfessor(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/professor/"+url.PathEscape(id), nil)
}

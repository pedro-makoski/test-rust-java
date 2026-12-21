package routes

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type CreateTurmaRequest struct {
	Nome          string `json:"nome"`
	TipoTurma     string `json:"tipoTurma"`
	TamanhoMaximo int64  `json:"tamanhoMaximo"`
}

type PutTurmaRequest struct {
	Nome          string `json:"nome"`
	TipoTurma     string `json:"tipoTurma"`
	TamanhoMaximo int64  `json:"tamanhoMaximo"`
}

type CreateTurmaResponse struct {
	IDTurma string `json:"idTurma"`
}

// CreateTurma executes POST /turma/create.
func CreateTurma(ctx context.Context, auth AuthContext, req CreateTurmaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/turma/create", req)
}

// GetTurmas executes GET /turma.
func GetTurmas(ctx context.Context, auth AuthContext, nome string, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("nome", nome)
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/turma?"+q.Encode(), nil)
}

// GetTurmaByID executes GET /turma/{id}.
func GetTurmaByID(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/turma/"+url.PathEscape(id), nil)
}

// PutTurma executes PUT /turma/{id}.
func PutTurma(ctx context.Context, auth AuthContext, id string, req PutTurmaRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPut, "/turma/"+url.PathEscape(id), req)
}

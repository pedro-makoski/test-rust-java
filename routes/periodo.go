package routes

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type CreatePeriodoRequest struct {
	TipoPeriodo string `json:"tipoPeriodo"`
	Inicio      string `json:"inicio"`
	Fim         string `json:"fim"`
}

type PutPeriodoRequest struct {
	TipoPeriodo string `json:"tipoPeriodo"`
	Inicio      string `json:"inicio"`
	Fim         string `json:"fim"`
}

type CreatePeriodoResponse struct {
	IDPeriodo string `json:"idPeriodo"`
}

func CreatePeriodo(ctx context.Context, auth AuthContext, req CreatePeriodoRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/periodo/create", req)
}

func GetPeriodos(ctx context.Context, auth AuthContext, pageNumber int) RouteResult {
	q := url.Values{}
	q.Set("pageNumber", fmt.Sprintf("%d", pageNumber))
	return doJSONRequest(ctx, auth, http.MethodGet, "/periodo?"+q.Encode(), nil)
}

func GetPeriodoByID(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/periodo/"+url.PathEscape(id), nil)
}

func PutPeriodo(ctx context.Context, auth AuthContext, id string, req PutPeriodoRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPut, "/periodo/"+url.PathEscape(id), req)
}

func DeletePeriodo(ctx context.Context, auth AuthContext, id string) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/periodo/"+url.PathEscape(id), nil)
}

func AddTurmaInPeriodo(ctx context.Context, auth AuthContext, periodoID, turmaID string) RouteResult {
	q := url.Values{}
	q.Set("turmaId", turmaID)
	path := "/periodo/add-turma-in-periodo/" + url.PathEscape(periodoID) + "?" + q.Encode()
	return doJSONRequest(ctx, auth, http.MethodPatch, path, nil)
}

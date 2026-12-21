package routes

import (
	"context"
	"net/http"
)

type CreateAccountRequest struct {
	Email          string `json:"email"`
	Senha          string `json:"senha"`
	DataNascimento string `json:"dataNascimento"`
	Nome           string `json:"nome"`
	Sobrenome      string `json:"sobrenome"`
}

type LoginRequest struct {
	Email string `json:"email"`
	Senha string `json:"senha"`
}

type LoginResponse struct {
	StatusMsg string `json:"statusMsg"`
	IDUser    string `json:"idUser"`
}

type MeResponse struct {
	Nome      string `json:"nome"`
	Sobrenome string `json:"sobrenome"`
	IsTeacher bool   `json:"isTeacher"`
}

func CreateAccount(ctx context.Context, auth AuthContext, req CreateAccountRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/user/create-account", req)
}

func Login(ctx context.Context, auth AuthContext, req LoginRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/user/login", req)
}

func GetMe(ctx context.Context, auth AuthContext) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/user/me", nil)
}

func Deslogin(ctx context.Context, auth AuthContext) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/user/deslogin", nil)
}

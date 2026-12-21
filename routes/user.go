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

// CreateAccount executes POST /user/create-account.
func CreateAccount(ctx context.Context, auth AuthContext, req CreateAccountRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/user/create-account", req)
}

// Login executes POST /user/login.
func Login(ctx context.Context, auth AuthContext, req LoginRequest) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodPost, "/user/login", req)
}

// GetMe executes GET /user/me.
func GetMe(ctx context.Context, auth AuthContext) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodGet, "/user/me", nil)
}

// Deslogin executes DELETE /user/deslogin.
func Deslogin(ctx context.Context, auth AuthContext) RouteResult {
	return doJSONRequest(ctx, auth, http.MethodDelete, "/user/deslogin", nil)
}

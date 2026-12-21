package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const JWTCookieName = "jwt-login"

// AuthContext carries the shared request parameters for executing an API route.
type AuthContext struct {
	BaseURL   string
	Client    *http.Client
	JWTCookie string
}

// RouteResult holds structured execution metrics and response payload from a single HTTP call.
type RouteResult struct {
	StatusCode   int
	Latency      time.Duration
	Body         []byte
	Err          error
	SetJWTCookie string
}

// Success reports whether the request completed without transport errors and returned a 2xx status.
func (r RouteResult) Success() bool {
	return r.Err == nil && r.StatusCode >= 200 && r.StatusCode < 300
}

func doJSONRequest(ctx context.Context, auth AuthContext, method, path string, payload any) RouteResult {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return RouteResult{Err: fmt.Errorf("marshal payload: %w", err)}
		}
		bodyReader = bytes.NewReader(raw)
	}

	fullURL := strings.TrimRight(auth.BaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return RouteResult{Err: fmt.Errorf("build request: %w", err)}
	}

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth.JWTCookie != "" {
		req.AddCookie(&http.Cookie{
			Name:  JWTCookieName,
			Value: auth.JWTCookie,
		})
	}

	client := auth.Client
	if client == nil {
		client = http.DefaultClient
	}

	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return RouteResult{Latency: latency, Err: err}
	}
	defer resp.Body.Close()

	respBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return RouteResult{
			StatusCode: resp.StatusCode,
			Latency:    latency,
			Err:        fmt.Errorf("read response body: %w", readErr),
		}
	}

	var jwtCookie string
	for _, c := range resp.Cookies() {
		if c.Name == JWTCookieName && c.Value != "" {
			jwtCookie = c.Value
			break
		}
	}

	return RouteResult{
		StatusCode:   resp.StatusCode,
		Latency:      latency,
		Body:         respBody,
		SetJWTCookie: jwtCookie,
	}
}

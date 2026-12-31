package httpapi

import (
	"embed"
	"net/http"
)

//go:embed static/*
var swaggerFiles embed.FS

func (h *Handler) swaggerUI(w http.ResponseWriter, _ *http.Request) {
	content, err := swaggerFiles.ReadFile("static/swagger.html")
	if err != nil {
		http.Error(w, "Swagger UI unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func (h *Handler) openapi(w http.ResponseWriter, _ *http.Request) {
	content, err := swaggerFiles.ReadFile("static/openapi.json")
	if err != nil {
		http.Error(w, "OpenAPI document unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

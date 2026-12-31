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
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", swaggerContentSecurityPolicy)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func (h *Handler) swaggerAsset(w http.ResponseWriter, r *http.Request) {
	asset := r.PathValue("asset")
	if asset == "index.html" {
		h.swaggerUI(w, r)
		return
	}
	contentTypes := map[string]string{
		"swagger-ui-bundle.js": "application/javascript; charset=utf-8",
		"swagger-ui.css":       "text/css; charset=utf-8",
		"favicon-16x16.png":    "image/png",
		"favicon-32x32.png":    "image/png",
		"swagger-init.js":      "application/javascript; charset=utf-8",
	}
	contentType, ok := contentTypes[asset]
	if !ok {
		http.NotFound(w, r)
		return
	}
	content, err := swaggerFiles.ReadFile("static/" + asset)
	if err != nil {
		http.Error(w, "Swagger UI asset unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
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
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

const swaggerContentSecurityPolicy = "default-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'; object-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

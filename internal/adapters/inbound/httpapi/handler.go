package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/application"
	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
)

const maxRequestBody = 1 << 20

type CalculationUseCases interface {
	Calculate(context.Context, domain.Operation, []float64) (domain.Calculation, error)
	List(context.Context, int, int) ([]domain.Calculation, int64, error)
	Get(context.Context, int64) (domain.Calculation, error)
}

type ReadinessChecker interface {
	PingContext(context.Context) error
}

type Handler struct {
	service   CalculationUseCases
	readiness ReadinessChecker
}

func NewRouter(service CalculationUseCases, readiness ReadinessChecker, allowedOrigins []string) http.Handler {
	h := &Handler{service: service, readiness: readiness}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", h.live)
	mux.HandleFunc("GET /health/ready", h.ready)
	mux.HandleFunc("POST /api/v1/calculations", h.createCalculation)
	mux.HandleFunc("GET /api/v1/calculations", h.listCalculations)
	mux.HandleFunc("GET /api/v1/calculations/{id}", h.getCalculation)
	mux.HandleFunc("GET /swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /swagger/", h.swaggerUI)
	mux.HandleFunc("GET /swagger/{asset}", h.swaggerAsset)
	mux.HandleFunc("GET /swagger/openapi.json", h.openapi)
	limited := rateLimitAPI(mux, newIPRateLimiter(defaultRateRefillPerSecond, defaultRateBurst, maxRateLimitClients, rateLimitInactiveAfter, rateLimitCleanupInterval))
	return securityHeaders(cors(limited, allowedOrigins))
}

func (h *Handler) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if h.readiness == nil || h.readiness.PingContext(r.Context()) != nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "API dependencies are unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) createCalculation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request struct {
		Operation domain.Operation `json:"operation"`
		Operands  []float64        `json:"operands"`
	}
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Request must be a valid calculation JSON object")
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_request", "Request body must contain one JSON object")
		return
	}
	calculation, err := h.service.Calculate(r.Context(), request.Operation, request.Operands)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidOperation) || errors.Is(err, domain.ErrInvalidArity) {
			writeError(w, http.StatusBadRequest, "invalid_request", publicDomainMessage(err))
			return
		}
		if isDomainError(err) {
			writeError(w, http.StatusUnprocessableEntity, "calculation_error", publicDomainMessage(err))
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "The calculation could not be completed")
		return
	}
	w.Header().Set("Location", "/api/v1/calculations/"+strconv.FormatInt(calculation.ID, 10))
	writeJSON(w, http.StatusCreated, calculation)
}

func (h *Handler) listCalculations(w http.ResponseWriter, r *http.Request) {
	limit, err := parseQueryInt(r, "limit", 20, 1, 100)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_pagination", "limit must be an integer between 1 and 100")
		return
	}
	offset, err := parseQueryInt(r, "offset", 0, 0, 1<<31-1)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_pagination", "offset must be a non-negative integer")
		return
	}
	items, total, err := h.service.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "The calculation history could not be loaded")
		return
	}
	if items == nil {
		items = []domain.Calculation{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":      items,
		"pagination": map[string]any{"limit": limit, "offset": offset, "total": total},
	})
}

func (h *Handler) getCalculation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_id", "Calculation id must be a positive integer")
		return
	}
	calculation, err := h.service.Get(r.Context(), id)
	if errors.Is(err, application.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Calculation not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "The calculation could not be loaded")
		return
	}
	writeJSON(w, http.StatusOK, calculation)
}

func parseQueryInt(r *http.Request, key string, defaultValue, min, max int) (int, error) {
	values, exists := r.URL.Query()[key]
	if !exists {
		return defaultValue, nil
	}
	if len(values) != 1 {
		return 0, errors.New("duplicate value")
	}
	value, err := strconv.Atoi(values[0])
	if err != nil || value < min || value > max {
		return 0, errors.New("out of range")
	}
	return value, nil
}

func isDomainError(err error) bool {
	for _, target := range []error{domain.ErrInvalidOperation, domain.ErrInvalidArity, domain.ErrDivisionByZero, domain.ErrNegativeRoot, domain.ErrInvalidExponent, domain.ErrNonFinite} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func publicDomainMessage(err error) string {
	switch {
	case errors.Is(err, domain.ErrInvalidOperation):
		return "Operation is not supported"
	case errors.Is(err, domain.ErrInvalidArity):
		return "The number of operands does not match the operation"
	case errors.Is(err, domain.ErrDivisionByZero):
		return "Division by zero is not allowed"
	case errors.Is(err, domain.ErrNegativeRoot):
		return "Square root requires a non-negative value"
	case errors.Is(err, domain.ErrInvalidExponent):
		return "Power must produce a real finite result"
	default:
		return "Calculation must produce a finite result"
	}
}

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	response := errorResponse{}
	response.Error.Code, response.Error.Message = code, message
	writeJSON(w, status, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func cors(next http.Handler, allowedOrigins []string) http.Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[strings.TrimSpace(origin)] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		_, isAllowed := allowed[origin]
		if origin != "" {
			w.Header().Add("Vary", "Origin")
		}
		if isAllowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			if origin != "" && !isAllowed {
				http.Error(w, "origin is not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

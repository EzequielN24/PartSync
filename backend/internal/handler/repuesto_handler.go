package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/EzequielN24/PartSync/backend/internal/service"
)

type RepuestoHandler struct {
	service service.RepuestoService
}

func NewRepuestoHandler(service service.RepuestoService) *RepuestoHandler {
	return &RepuestoHandler{service: service}
}

// RegisterRoutes registra los endpoints HTTP del módulo de repuestos.
func (h *RepuestoHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/repuestos", h.Buscar)
	mux.HandleFunc("POST /v1/importar", h.Importar)
}

func (h *RepuestoHandler) Buscar(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	proveedor := r.URL.Query().Get("proveedor")

	page := 1
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}

	limit := 50
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}
	if limit > 200 {
		limit = 200
	}

	repuestos, total, err := h.service.Buscar(r.Context(), query, proveedor, page, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":      repuestos,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"totalPages": totalPages,
	})
}

func (h *RepuestoHandler) Importar(w http.ResponseWriter, r *http.Request) {
	// Límite de 20 MB para el archivo subido.
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "formulario inválido"})
		return
	}

	proveedor := r.FormValue("proveedor")
	if proveedor == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "falta el campo 'proveedor'"})
		return
	}

	fecha := r.FormValue("fecha_modificacion")
	if fecha == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "falta el campo 'fecha'"})
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "falta el archivo 'file'"})
		return
	}
	defer file.Close()

	cantidad, err := h.service.ImportarLista(r.Context(), proveedor, fecha, file)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"mensaje":   "lista importada correctamente",
		"proveedor": proveedor,
		"cantidad":  cantidad,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// WithCORS permite que el frontend (React) haga peticiones al backend en desarrollo.
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

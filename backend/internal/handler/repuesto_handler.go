package handler

import (
	"encoding/json"
	"net/http"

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
	mux.HandleFunc("GET /api/repuestos", h.Buscar)
	mux.HandleFunc("POST /api/importar", h.Importar)
}

func (h *RepuestoHandler) Buscar(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	repuestos, err := h.service.Buscar(r.Context(), query)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, repuestos)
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
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

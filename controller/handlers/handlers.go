package handlers

import (
	"encoding/json"
	"mycluster/controller/service"
	"net/http"
	"strconv"
)

type Handler struct {
	controller *service.Controller
}

func NewHandler(controller *service.Controller) *Handler {
	return &Handler{
		controller: controller,
	}
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	status := h.controller.GetStatus()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (h *Handler) Scale(w http.ResponseWriter, r *http.Request) {
	countParam := r.URL.Query().Get("count")
	if countParam == "" {
		http.Error(w, "missing count parameter", http.StatusBadRequest)
		return
	}
	
	newTarget, err := strconv.Atoi(countParam)
	if err != nil || newTarget < 0 {
		http.Error(w, "invalid count value", http.StatusBadRequest)
		return
	}
	
	h.controller.SetTargetCount(newTarget)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("OK"))
}

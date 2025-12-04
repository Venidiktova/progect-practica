package handlers

import (
	"encoding/json"
	"mycluster/agent/storage"
	"mycluster/pkg/models"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	storage *storage.ReplicaStorage
}

func NewHandler(storage *storage.ReplicaStorage) *Handler {
	return &Handler{
		storage: storage,
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	list := []models.ReplicaInfo{}
	replicas := h.storage.GetAll()
	
	for id, cmd := range replicas {
		if cmd.Process == nil {
			continue
		}
		info := models.ReplicaInfo{
			ID:        id,
			PID:       cmd.Process.Pid,
			StartTime: time.Now().Format(time.RFC3339),
			CmdPath:   cmd.Path,
		}
		list = append(list, info)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	id := uuid.New().String()
	cmd := exec.Command("./bin/workload")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.storage.Add(id, cmd)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(id))
}

func (h *Handler) Stop(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id parameter", http.StatusBadRequest)
		return
	}
	
	cmd, exists := h.storage.Get(id)
	if !exists {
		http.Error(w, "replica not found", http.StatusNotFound)
		return
	}

	if cmd.Process != nil {
		cmd.Process.Kill()
	}
	h.storage.Delete(id)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("ok"))
}

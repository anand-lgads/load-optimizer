package handler

import (
	"encoding/json"
	"load/internal/model"
	service "load/internal/service/optimizer"
	"log"
	"net/http"
)

func StartServer() {
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/api/v1/load-optimizer/optimize", optimizeHandler)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func optimizeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.OptimizeRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if len(req.Orders) > 22 {
		http.Error(w, "too many orders", http.StatusRequestEntityTooLarge)
		return
	}

	resp := service.Optimize(req)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

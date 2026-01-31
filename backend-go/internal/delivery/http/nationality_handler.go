package http

import (
	"backend-go/internal/domain"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type NationalityHandler struct {
	NUsecase domain.NationalityUsecase
}

func NewNationalityHandler(nu domain.NationalityUsecase) *NationalityHandler {
	return &NationalityHandler{
		NUsecase: nu,
	}
}

func (h *NationalityHandler) Init(r *mux.Router) {
	r.HandleFunc("/nationality", h.Fetch).Methods("GET")
}

func (h *NationalityHandler) Fetch(w http.ResponseWriter, r *http.Request) {
	nationalities, err := h.NUsecase.Fetch()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(nationalities)
}

package http

import "github.com/gorilla/mux"

type HTTPHandler struct {
	NationalityHandler *NationalityHandler
	CustomerHandler    *CustomerHandler
}

func NewHTTPHandler(nationalityHandler *NationalityHandler, customerHandler *CustomerHandler) *HTTPHandler {
	return &HTTPHandler{
		NationalityHandler: nationalityHandler,
		CustomerHandler:    customerHandler,
	}
}

func (h *HTTPHandler) MapRoutes(r *mux.Router) {
	h.NationalityHandler.Init(r)
	h.CustomerHandler.Init(r)
}

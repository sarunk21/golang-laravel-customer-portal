//go:build wireinject
// +build wireinject

package main

import (
	"backend-go/internal/delivery/http"
	"backend-go/internal/repository"
	"backend-go/internal/usecase"
	"database/sql"

	"github.com/google/wire"
)

func InitializeAPI(db *sql.DB) (*http.HTTPHandler, error) {
	wire.Build(
		repository.NewNationalityRepository,
		repository.NewCustomerRepository,
		repository.NewFamilyRepository,
		repository.NewTransactionManager,
		usecase.NewNationalityUsecase,
		usecase.NewCustomerUsecase,
		http.NewNationalityHandler,
		http.NewCustomerHandler,
		http.NewHTTPHandler,
	)
	return &http.HTTPHandler{}, nil
}

package repository

import (
	"backend-go/internal/domain"
	"database/sql"
	"errors"
)

type txManager struct {
	db *sql.DB
}

func NewTransactionManager(db *sql.DB) domain.TransactionManager {
	return &txManager{db}
}

func (t *txManager) Begin() (interface{}, error) {
	return t.db.Begin()
}

func (t *txManager) Commit(tx interface{}) error {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("invalid transaction")
	}
	return sqlTx.Commit()
}

func (t *txManager) Rollback(tx interface{}) error {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("invalid transaction")
	}
	return sqlTx.Rollback()
}

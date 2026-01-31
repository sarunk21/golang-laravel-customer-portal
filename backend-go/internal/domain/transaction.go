package domain

type TransactionManager interface {
	Begin() (interface{}, error)
	Commit(tx interface{}) error
	Rollback(tx interface{}) error
}

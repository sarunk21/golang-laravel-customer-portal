package repository

import (
	"backend-go/internal/domain"
	"database/sql"
	"errors"
)

type familyRepository struct {
	db *sql.DB
}

func NewFamilyRepository(db *sql.DB) domain.FamilyRepository {
	return &familyRepository{db}
}

func (r *familyRepository) Store(tx interface{}, f *domain.Family) error {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("invalid transaction")
	}

	query := `
		INSERT INTO family_list (cst_id, fl_relationship, fl_name, fl_dob)
		VALUES ($1, $2, $3, $4)
	`
	_, err := sqlTx.Exec(query, f.CustomerID, f.Relationship, f.Name, f.DOB)
	return err
}

func (r *familyRepository) DeleteByCustomerID(tx interface{}, customerID int) error {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("invalid transaction")
	}

	query := `DELETE FROM family_list WHERE cst_id = $1`
	_, err := sqlTx.Exec(query, customerID)
	return err
}

func (r *familyRepository) FetchByCustomerID(customerID int) ([]domain.Family, error) {
	query := `
		SELECT fl_id, cst_id, fl_relationship, fl_name, fl_dob
		FROM family_list
		WHERE cst_id = $1
	`
	rows, err := r.db.Query(query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var families []domain.Family
	for rows.Next() {
		var f domain.Family
		err := rows.Scan(&f.ID, &f.CustomerID, &f.Relationship, &f.Name, &f.DOB)
		if err != nil {
			return nil, err
		}
		families = append(families, f)
	}
	return families, nil
}

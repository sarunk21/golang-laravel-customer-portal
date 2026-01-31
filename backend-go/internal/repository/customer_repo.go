package repository

import (
	"backend-go/internal/domain"
	"database/sql"
	"errors"
)

type customerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) domain.CustomerRepository {
	return &customerRepository{db}
}


func (r *customerRepository) Fetch() ([]domain.CustomerDetail, error) {
	query := `
		SELECT c.cst_id, c.cst_nationality_id, c.cst_name, c.cst_dob, c.cst_phone_number, c.cst_email, n.nationality_name
		FROM customer c
		JOIN nationality n ON c.cst_nationality_id = n.nationality_id
		ORDER BY c.cst_id DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []domain.CustomerDetail
	for rows.Next() {
		var c domain.CustomerDetail
		err := rows.Scan(&c.ID, &c.NationalityID, &c.Name, &c.DOB, &c.PhoneNumber, &c.Email, &c.NationalityName)
		if err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	return customers, nil
}

func (r *customerRepository) GetByID(id int) (domain.CustomerDetail, error) {
	query := `
		SELECT c.cst_id, c.cst_nationality_id, c.cst_name, c.cst_dob, c.cst_phone_number, c.cst_email, n.nationality_name
		FROM customer c
		JOIN nationality n ON c.cst_nationality_id = n.nationality_id
		WHERE c.cst_id = $1
	`
	var c domain.CustomerDetail
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.NationalityID, &c.Name, &c.DOB, &c.PhoneNumber, &c.Email, &c.NationalityName)
	if err != nil {
		return domain.CustomerDetail{}, err
	}
	return c, nil
}

func (r *customerRepository) Store(tx interface{}, c *domain.Customer) (int, error) {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return 0, errors.New("invalid transaction")
	}

	query := `
		INSERT INTO customer (cst_nationality_id, cst_name, cst_dob, cst_phone_number, cst_email)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING cst_id
	`
	var id int
	err := sqlTx.QueryRow(query, c.NationalityID, c.Name, c.DOB, c.PhoneNumber, c.Email).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *customerRepository) Update(tx interface{}, c *domain.Customer) error {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("invalid transaction")
	}

	query := `
		UPDATE customer
		SET cst_nationality_id = $1, cst_name = $2, cst_dob = $3, cst_phone_number = $4, cst_email = $5
		WHERE cst_id = $6
	`
	_, err := sqlTx.Exec(query, c.NationalityID, c.Name, c.DOB, c.PhoneNumber, c.Email, c.ID)
	return err
}

func (r *customerRepository) Delete(tx interface{}, id int) error {
	sqlTx, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("invalid transaction")
	}

	query := `DELETE FROM customer WHERE cst_id = $1`
	_, err := sqlTx.Exec(query, id)
	return err
}

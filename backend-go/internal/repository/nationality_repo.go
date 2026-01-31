package repository

import (
	"backend-go/internal/domain"
	"database/sql"
)

type nationalityRepository struct {
	db *sql.DB
}

func NewNationalityRepository(db *sql.DB) domain.NationalityRepository {
	return &nationalityRepository{db}
}

func (r *nationalityRepository) Fetch() ([]domain.Nationality, error) {
	query := `SELECT nationality_id, nationality_name, nationality_code FROM nationality`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nationalities []domain.Nationality
	for rows.Next() {
		var n domain.Nationality
		err := rows.Scan(&n.ID, &n.Name, &n.Code)
		if err != nil {
			return nil, err
		}
		nationalities = append(nationalities, n)
	}

	return nationalities, nil
}

package domain

type Nationality struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type NationalityRepository interface {
	Fetch() ([]Nationality, error)
}

type NationalityUsecase interface {
	Fetch() ([]Nationality, error)
}

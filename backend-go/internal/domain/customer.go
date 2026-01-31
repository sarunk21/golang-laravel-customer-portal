package domain

type Customer struct {
	ID            int    `json:"id"`
	NationalityID int    `json:"nationality_id"`
	Name          string `json:"name"`
	DOB           string `json:"dob"`
	PhoneNumber   string `json:"phone_number"`
	Email         string `json:"email"`
}

type CustomerDetail struct {
	Customer
	NationalityName string   `json:"nationality_name"`
	Families        []Family `json:"families"`
}

type CustomerRequest struct {
	NationalityID int      `json:"nationality_id"`
	Name          string   `json:"name"`
	DOB           string   `json:"dob"`
	PhoneNumber   string   `json:"phone_number"`
	Email         string   `json:"email"`
	Families      []Family `json:"families"`
}

type CustomerRepository interface {
	Fetch() ([]CustomerDetail, error)
	GetByID(id int) (CustomerDetail, error)
	Store(tx interface{}, c *Customer) (int, error)
	Update(tx interface{}, c *Customer) error
	Delete(tx interface{}, id int) error
}

type CustomerUsecase interface {
	Fetch() ([]CustomerDetail, error)
	GetByID(id int) (CustomerDetail, error)
	Store(req *CustomerRequest) error
	Update(id int, req *CustomerRequest) error
	Delete(id int) error
}

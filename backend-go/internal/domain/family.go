package domain

type Family struct {
	ID           int    `json:"id"`
	CustomerID   int    `json:"customer_id"`
	Relationship string `json:"relationship"`
	Name         string `json:"name"`
	DOB          string `json:"dob"`
}

type FamilyRepository interface {
	Store(tx interface{}, family *Family) error
	DeleteByCustomerID(tx interface{}, customerID int) error
	FetchByCustomerID(customerID int) ([]Family, error)
}

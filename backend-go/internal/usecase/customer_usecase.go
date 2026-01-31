package usecase

import (
	"backend-go/internal/domain"
	"log"
)

type customerUsecase struct {
	customerRepo domain.CustomerRepository
	familyRepo   domain.FamilyRepository
	txManager    domain.TransactionManager
}

func NewCustomerUsecase(cr domain.CustomerRepository, fr domain.FamilyRepository, tm domain.TransactionManager) domain.CustomerUsecase {
	return &customerUsecase{
		customerRepo: cr,
		familyRepo:   fr,
		txManager:    tm,
	}
}

func (u *customerUsecase) Fetch() ([]domain.CustomerDetail, error) {
	return u.customerRepo.Fetch()
}

func (u *customerUsecase) GetByID(id int) (domain.CustomerDetail, error) {
	customer, err := u.customerRepo.GetByID(id)
	if err != nil {
		return domain.CustomerDetail{}, err
	}

	families, err := u.familyRepo.FetchByCustomerID(id)
	if err != nil {
		return domain.CustomerDetail{}, err
	}

	customer.Families = families
	return customer, nil
}

func (u *customerUsecase) Store(req *domain.CustomerRequest) error {
	tx, err := u.txManager.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			u.txManager.Rollback(tx)
		}
	}()

	customer := &domain.Customer{
		NationalityID: req.NationalityID,
		Name:          req.Name,
		DOB:           req.DOB,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
	}
	customerID, err := u.customerRepo.Store(tx, customer)
	if err != nil {
		log.Println("Error storing customer:", err)
		return err
	}

	for _, f := range req.Families {
		family := &domain.Family{
			CustomerID:   customerID,
			Relationship: f.Relationship,
			Name:         f.Name,
			DOB:          f.DOB,
		}
		if err = u.familyRepo.Store(tx, family); err != nil {
			log.Println("Error storing family:", err)
			return err
		}
	}

	return u.txManager.Commit(tx)
}

func (u *customerUsecase) Update(id int, req *domain.CustomerRequest) error {
	tx, err := u.txManager.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			u.txManager.Rollback(tx)
		}
	}()

	customer := &domain.Customer{
		ID:            id,
		NationalityID: req.NationalityID,
		Name:          req.Name,
		DOB:           req.DOB,
		PhoneNumber:   req.PhoneNumber,
		Email:         req.Email,
	}
	if err = u.customerRepo.Update(tx, customer); err != nil {
		return err
	}

	if err = u.familyRepo.DeleteByCustomerID(tx, id); err != nil {
		return err
	}

	for _, f := range req.Families {
		family := &domain.Family{
			CustomerID:   id,
			Relationship: f.Relationship,
			Name:         f.Name,
			DOB:          f.DOB,
		}
		if err = u.familyRepo.Store(tx, family); err != nil {
			return err
		}
	}

	return u.txManager.Commit(tx)
}

func (u *customerUsecase) Delete(id int) error {
	tx, err := u.txManager.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			u.txManager.Rollback(tx)
		}
	}()

	if err = u.familyRepo.DeleteByCustomerID(tx, id); err != nil {
		return err
	}

	if err = u.customerRepo.Delete(tx, id); err != nil {
		return err
	}

	return u.txManager.Commit(tx)
}

package usecase

import "backend-go/internal/domain"

type nationalityUsecase struct {
	nationalityRepo domain.NationalityRepository
}

func NewNationalityUsecase(nr domain.NationalityRepository) domain.NationalityUsecase {
	return &nationalityUsecase{
		nationalityRepo: nr,
	}
}

func (u *nationalityUsecase) Fetch() ([]domain.Nationality, error) {
	return u.nationalityRepo.Fetch()
}

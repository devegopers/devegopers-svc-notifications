package tests

import (
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/domain/types"
)

type MockSpyRepository struct {
	createCalled bool
	updateCalled bool
	deleteCalled bool
	getCalled    bool
	listCalled   bool
}

func NewMockSpyRepository() MockSpyRepository {
	return MockSpyRepository{
		createCalled: false,
		updateCalled: false,
		deleteCalled: false,
		getCalled:    false,
		listCalled:   false,
	}
}

func (r *MockSpyRepository) Create(model models.notification) error {
	r.createCalled = true

	return nil
}

func (r *MockSpyRepository) Update(model models.notification) error {
	r.updateCalled = true

	return nil
}

func (r *MockSpyRepository) Delete(id types.Id) error {
	r.deleteCalled = true

	return nil
}

func (r *MockSpyRepository) Get(id types.Id) (models.notification, error) {
	r.getCalled = true

	return models.notification{}, nil
}

func (r *MockSpyRepository) List() ([]models.notification, error) {
	r.listCalled = true

	return []models.notification{}, nil
}

func (r *MockSpyRepository) ListHaveBeenCalled() bool {
	result := r.listCalled

	r.listCalled = false

	return result
}

func (r *MockSpyRepository) GetHaveBeenCalled() bool {
	result := r.getCalled

	r.getCalled = false

	return result
}

func (r *MockSpyRepository) DeleteHaveBeenCalled() bool {
	result := r.deleteCalled

	r.deleteCalled = false

	return result
}

func (r *MockSpyRepository) CreateHaveBeenCalled() bool {
	result := r.createCalled

	r.createCalled = false

	return result
}

func (r *MockSpyRepository) UpdateHaveBeenCalled() bool {
	result := r.updateCalled

	r.updateCalled = false

	return result
}

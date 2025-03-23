package usecases

import (
	"GoModuleOrder/internal/domain/models"
	"GoModuleOrder/internal/domain/repository"
)

// OrderUseCase define as operações de negócio para orders.
type OrderUseCase interface {
	CreateOrder(order *models.Order) error
	UpdateOrder(order *models.Order) error
	DeleteOrder(id int64) error
	FindOrderByID(id int64) (*models.Order, error)
	ListOrders() ([]models.Order, error)
}

type orderUseCase struct {
	orderRepo repository.OrderRepository
}

// NewOrderUseCase cria uma nova instância de OrderUseCase.
func NewOrderUseCase(orderRepo repository.OrderRepository) OrderUseCase {
	return &orderUseCase{orderRepo: orderRepo}
}

func (uc *orderUseCase) CreateOrder(order *models.Order) error {
	// Adicione validações ou transformações se necessário
	return uc.orderRepo.Create(order)
}

func (uc *orderUseCase) UpdateOrder(order *models.Order) error {
	return uc.orderRepo.Update(order)
}

func (uc *orderUseCase) DeleteOrder(id int64) error {
	return uc.orderRepo.Delete(id)
}

func (uc *orderUseCase) FindOrderByID(id int64) (*models.Order, error) {
	return uc.orderRepo.FindByID(id)
}

func (uc *orderUseCase) ListOrders() ([]models.Order, error) {
	return uc.orderRepo.ListAll()
}

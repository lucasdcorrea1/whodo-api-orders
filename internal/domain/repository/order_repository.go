package repository

import "GoModuleOrder/internal/domain/models"

// OrderRepository define os métodos para manipulação dos pedidos.
type OrderRepository interface {
	Create(order *models.Order) error
	Update(order *models.Order) error
	Delete(id int64) error
	FindByID(id int64) (*models.Order, error)
	ListAll() ([]models.Order, error)
}

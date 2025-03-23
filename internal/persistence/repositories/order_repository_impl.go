package repositories

import (
	"fmt"

	"GoModuleOrder/internal/domain/models"
	"GoModuleOrder/internal/domain/repository"
	"GoModuleOrder/internal/persistence/database"

	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository cria uma nova instância de OrderRepository.
func NewOrderRepository() repository.OrderRepository {
	return &orderRepository{
		db: database.GetDB(),
	}
}

func (r *orderRepository) Create(order *models.Order) error {
	result := r.db.Create(order)
	if result.Error != nil {
		return fmt.Errorf("error inserting order: %v", result.Error)
	}
	return nil
}

func (r *orderRepository) Update(order *models.Order) error {
	result := r.db.Model(&order).Omit("created_at").Save(order)

	if result.Error != nil {
		return fmt.Errorf("error updating order: %v", result.Error)
	}
	return nil
}

func (r *orderRepository) Delete(id int64) error {
	result := r.db.Delete(&models.Order{}, id)
	if result.Error != nil {
		return fmt.Errorf("error deleting order: %v", result.Error)
	}
	return nil
}

func (r *orderRepository) FindByID(id int64) (*models.Order, error) {
	var order models.Order
	result := r.db.Preload("Status").Preload("Customer").First(&order, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("error finding order: %v", result.Error)
	}
	return &order, nil
}

func (r *orderRepository) ListAll() ([]models.Order, error) {
	var orders []models.Order
	result := r.db.Preload("Status").Preload("Customer").Find(&orders)
	if result.Error != nil {
		return nil, fmt.Errorf("error listing orders: %v", result.Error)
	}
	return orders, nil
}

package models

import (
	"time"
)

type Order struct {
	ID                  int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	Number              int64   `json:"number"`
	StatusID            int     `json:"status_id"` // Define o valor padrão 1
	Authorized          bool    `json:"authorized"`
	HasPayment          bool    `json:"has_payment"`
	Delivered           bool    `json:"delivered"`
	PromocodeID         int     `json:"promocode_id"`
	ValueTotal          float64 `json:"value_total"`
	BuyerValueTotal     float64 `json:"buyer_value_total"`
	ValueProducts       float64 `json:"value_products"`
	ValueShipment       float64 `json:"value_shipment"`
	ValueTax            float64 `json:"value_tax"`
	BuyerValueTax       float64 `json:"buyer_value_tax"`
	ValueDiscount       float64 `json:"value_discount"`
	ValueWalletDiscount float64 `json:"value_wallet_discount"`
	TrackCode           string  `json:"track_code"`
	TrackURL            string  `json:"track_url"`
	DaysDelivery        int     `json:"days_delivery"`
	DateDelivery        *time.Time

	CartToken string    `json:"cart_token"`
	IP        string    `json:"ip"`
	Device    string    `json:"device"`
	PublicURL string    `json:"public_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relacionamentos
	Status     OrderStatus `gorm:"foreignKey:StatusID;references:ID" json:"status"`
	CustomerID int64       `json:"customer_id"`
	Customer   Customer    `gorm:"foreignKey:CustomerID;references:ID" json:"customer"`
	Payments   []Payment   `gorm:"foreignKey:OrderID;references:ID" json:"payments"`
	Discounts  []Discount  `gorm:"foreignKey:OrderID;references:ID" json:"discounts"`
}

func (Order) TableName() string {
	return "orders" // Substitua por o nome desejado
}

// OrderStatus representa o status de um pedido.
type OrderStatus struct {
	ID          int    `gorm:"primaryKey;autoIncrement" json:"id"`
	Alias       string `json:"alias"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (OrderStatus) TableName() string {
	return "order_status" // Substitua por o nome desejado
}

// Payment representa um método de pagamento associado a um pedido.
type Payment struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	OrderID int64  `json:"order_id"`
	Alias   string `json:"alias"`
	Name    string `json:"name"`
	IconURL string `json:"icon_url"`
}

func (Payment) TableName() string {
	return "payment" // Substitua por o nome desejado
}

type Discount struct {
	ID      int64 `gorm:"primaryKey;autoIncrement"`
	OrderID int64
	Name    string
	Value   float64
}

func (Discount) TableName() string {
	return "discount" // Substitua por o nome desejado
}

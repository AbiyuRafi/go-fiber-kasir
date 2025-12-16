package models

type Order struct {
	ID 	  uint   `json:"id" gorm:"primaryKey"`
	UserID uint   `json:"user_id"`
	ProductID uint `json:"product_id"`
	TotalPrice string `json:"total_price"`
	TotalPayment string `json:"total_payment"`
	Change *string `json:"change"`
}
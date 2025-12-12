package model

// Order, tamamlanmış bir kullanıcı siparişini temsil eder.
type Order struct {
	Base
	UserID uint `gorm:"index;not null" json:"user_id"`

	TotalAmount float64 `gorm:"type:numeric(10,2);not null" json:"total_amount"`
	Status      string  `gorm:"type:varchar(50);default:'Pending'" json:"status"` // Pending, Processing, Shipped, Delivered vb.

	// Adres Bilgileri (Basitleştirilmiş)
	ShippingAddress string `gorm:"type:text;not null" json:"shipping_address"`

	// İlişkiler
	User       User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"user"`
	OrderItems []Cart `gorm:"foreignKey:OrderID" json:"order_items"` // Sipariş kalemleri (Cart modeli OrderID'ye sahiptir)
}

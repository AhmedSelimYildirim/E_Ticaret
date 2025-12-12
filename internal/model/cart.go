package model

// Cart, hem kullanıcının anlık sepetini hem de tamamlanmış sipariş kalemlerini (OrderItem) temsil eder.
type Cart struct {
	Base
	UserID    uint  `gorm:"index" json:"user_id"` // Sepeti/Kalemi sahiplenen kullanıcı ID'si
	ProductID uint  `gorm:"index;not null" json:"product_id"`
	OrderID   *uint `gorm:"index" json:"order_id"` // Eğer sepet değil, sipariş kalemi ise doldurulur.

	Quantity int `gorm:"not null" json:"quantity"`
	// Sipariş kalemi olarak kullanıldığında, o anki fiyatı saklar.
	PriceAtPurchase float64 `gorm:"type:numeric(10,2);not null" json:"price_at_purchase"`

	// İlişkiler
	User    User    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user"`
	Product Product `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"product"`
	Order   *Order  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"order,omitempty"`
}

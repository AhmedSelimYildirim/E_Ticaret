package model

// Product, satılan ürünleri temsil eder.
type Product struct {
	Base
	Name          string  `gorm:"type:varchar(255);not null" json:"name"`
	Description   string  `gorm:"type:text" json:"description"`
	Price         float64 `gorm:"type:numeric(10,2);not null" json:"price"` // Örneğin 99999999.99
	StockQuantity int     `gorm:"default:0" json:"stock_quantity"`
	Images        string  `gorm:"type:text" json:"images"` // Ürün görsel URL'lerinin tutulduğu alan (örneğin JSON dizi olarak)

	// İlişkiler
	CategoryID uint     `gorm:"index;not null" json:"category_id"`
	Category   Category `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"category"`
}

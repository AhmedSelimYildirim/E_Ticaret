package model

// Category, ürünlerin sınıflandırılmasını sağlar.
type Category struct {
	Base
	Name string `gorm:"type:varchar(100);unique;not null" json:"name"`
	Slug string `gorm:"uniqueIndex;type:varchar(100);not null" json:"slug"`

	// Hiyerarşik Yapı (Self-Referencing)
	ParentID *uint `gorm:"index" json:"parent_id"` // Üst kategori ID'si (null olabilir)

	// İlişkiler
	Products []Product `gorm:"foreignKey:CategoryID"` // Bu kategoriye ait ürünler
}

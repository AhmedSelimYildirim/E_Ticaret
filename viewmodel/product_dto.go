// viewmodel/product_dto.go
package viewmodel

// ProductCreateRequest DTO, yeni ürün oluşturma isteği için.
type ProductCreateRequest struct {
	Name          string  `json:"name" binding:"required,max=255"`
	Description   string  `json:"description"`
	Price         float64 `json:"price" binding:"required,gt=0"`
	StockQuantity int     `json:"stock_quantity" binding:"required,gte=0"`
	CategoryID    uint    `json:"category_id" binding:"required"`
	Images        string  `json:"images"` // Birden fazla URL için string tutulabilir
}

// ProductResponse DTO, ürün detaylarını döndürmek için.
type ProductResponse struct {
	BaseResponse
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	StockQuantity int     `json:"stock_quantity"`
	CategoryID    uint    `json:"category_id"`
	Images        string  `json:"images"`
	// Kategori detayları da burada döndürülebilir, örneğin:
	// Category CategoryResponse `json:"category"`
}

// CategoryResponse (ProductResponse içinde kullanılabilir, sade versiyon)
type CategoryResponse struct {
	BaseResponse
	Name string `json:"name"`
	Slug string `json:"slug"`
}

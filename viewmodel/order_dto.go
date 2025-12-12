// viewmodel/order_dto.go
package viewmodel

// OrderItemRequest DTO, sipariş oluşturulurken hangi ürünün kaç adet istendiğini belirtir.
type OrderItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

// OrderCreateRequest DTO, yeni sipariş oluşturma isteği.
type OrderCreateRequest struct {
	Items           []OrderItemRequest `json:"items" binding:"required,min=1"`
	ShippingAddress string             `json:"shipping_address" binding:"required"`
	// Ödeme bilgileri burada yer alabilir (örneğin payment_token)
}

// OrderItemResponse DTO, siparişin içindeki tek bir ürünü temsil eder.
type OrderItemResponse struct {
	BaseResponse
	ProductID       uint    `json:"product_id"`
	ProductName     string  `json:"product_name"` // Üründen çekilen isim
	Quantity        int     `json:"quantity"`
	PriceAtPurchase float64 `json:"price_at_purchase"`
}

// OrderResponse DTO, sipariş detaylarını döndürmek için.
type OrderResponse struct {
	BaseResponse
	UserID          uint    `json:"user_id"`
	TotalAmount     float64 `json:"total_amount"`
	Status          string  `json:"status"`
	ShippingAddress string  `json:"shipping_address"`

	// İlişkili DTO'lar
	OrderItems []OrderItemResponse `json:"order_items"`
}

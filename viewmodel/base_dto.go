// viewmodel/base_dto.go
package viewmodel

import "time"

// BaseResponse DTO, tüm yanıt DTO'larının ortak alanlarını içerir.
type BaseResponse struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

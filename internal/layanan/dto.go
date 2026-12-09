package layanan

import "github.com/shopspring/decimal"

type LayananCreateRequest struct {
	JenisLayanan string          `json:"jenis_layanan" binding:"required,max=255"`
	Tarif        decimal.Decimal `json:"tarif" binding:"required"`
}
type UpdateLayananRequest struct {
	JenisLayanan *string          `json:"jenis_layanan" binding:"omitempty,max=255"`
	Tarif        *decimal.Decimal `json:"tarif" binding:"omitempty"`
}
type LayananResponse struct {
	IDLayanan    string          `json:"id_layanan"`
	JenisLayanan string          `json:"jenis_layanan"`
	Tarif        decimal.Decimal `json:"tarif"`
}
type DefaultResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

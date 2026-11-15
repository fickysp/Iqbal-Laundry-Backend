package layanan

import "github.com/shopspring/decimal"

type LayananCreateRequest struct {
	JenisLayanan string          `json:"jenis_layanan" binding:"required"`
	Tarif        decimal.Decimal `json:"tarif" binding:"required"`
}

type LayananResponse struct {
	IDLayanan    string          `json:"id_layanan"`
	JenisLayanan string          `json:"jenis_layanan"`
	Tarif        decimal.Decimal `json:"tarif"`
}

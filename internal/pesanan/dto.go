package pesanan

import (
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreatePesananRequest struct {
	IDLayanan        uuid.UUID `json:"id_layanan" binding:"required"`
	IDVoucher        *uuid.UUID `json:"id_voucher" binding:"omitempty"`
	JenisCucian      string    `json:"jenis_cucian" binding:"required,max=100"`
	BeratPerkiraan   *float64  `json:"berat_perkiraan" binding:"omitempty,gt=0"`
	AlamatJemput     string    `json:"alamat_jemput" binding:"required"`
	Latitude         *float64  `json:"latitude" binding:"omitempty"`
	Longitude        *float64  `json:"longitude" binding:"omitempty"`
	JarakKm          *float64  `json:"jarak_km" binding:"omitempty,gte=0"`
	NamaPemesan      *string   `json:"nama_pemesan" binding:"omitempty,max=255"`
	NoTelp           *string   `json:"no_telp" binding:"omitempty,max=20"`
	MetodePembayaran *string   `json:"metode_pembayaran" binding:"omitempty,max=100"`
}

type LacakPesananRequest struct {
	IDPesanan uuid.UUID `json:"id_pesanan" binding:"required"`
	NoTelp    string    `json:"no_telp" binding:"required"`
}

type StatusStep struct {
	Status  model.StatusPesanan `json:"status"`
	Waktu   *time.Time          `json:"waktu"`
	Selesai bool                `json:"selesai"`
}

type LacakPesananResponse struct {
	IDPesanan                uuid.UUID           `json:"id_pesanan"`
	StatusPesanan            model.StatusPesanan `json:"status_pesanan"`
	NamaPelangganDisamarkan  string              `json:"nama_pelanggan_disamarkan"`
	NoTelpDisamarkan         string              `json:"no_telp_disamarkan"`
	JenisCucian              string              `json:"jenis_cucian"`
	Berat                    *float64            `json:"berat,omitempty"`
	TotalHarga               *decimal.Decimal    `json:"total_harga"`
	StatusPembayaran         string              `json:"status_pembayaran"`
	RiwayatStatus            []StatusStep        `json:"riwayat_status"`
}

type TransaksiBriefResponse struct {
	IDTransaksi      uuid.UUID              `json:"id_transaksi"`
	Nominal          decimal.Decimal        `json:"nominal"`
	MetodePembayaran *string                `json:"metode_pembayaran,omitempty"`
	StatusPembayaran model.StatusPembayaran `json:"status_pembayaran"`
	SnapToken        string                 `json:"snap_token,omitempty"`
	SnapURL          string                 `json:"snap_url,omitempty"`
}

type LayananBriefResponse struct {
	IDLayanan    uuid.UUID       `json:"id_layanan"`
	JenisLayanan string          `json:"jenis_layanan"`
	Tarif        decimal.Decimal `json:"tarif"`
}

type KurirBriefResponse struct {
	IDUser      uuid.UUID `json:"id_user"`
	NamaLengkap string    `json:"nama_lengkap"`
	NoTelp      string    `json:"no_telp"`
}

type PesananResponse struct {
	IDPesanan      uuid.UUID               `json:"id_pesanan"`
	StatusPesanan  model.StatusPesanan     `json:"status_pesanan"`
	IDKurirJemput  *uuid.UUID              `json:"id_kurir_jemput,omitempty"`
	IDKurirAntar   *uuid.UUID              `json:"id_kurir_antar,omitempty"`
	JenisCucian    string                  `json:"jenis_cucian"`
	Berat          *float64                `json:"berat,omitempty"`
	BiayaLogistik  decimal.Decimal         `json:"biaya_logistik"`
	TotalHarga     *decimal.Decimal        `json:"total_harga"`
	AlamatJemput   string                  `json:"alamat_jemput"`
	Latitude       *float64                `json:"latitude,omitempty"`
	Longitude      *float64                `json:"longitude,omitempty"`
	JarakKm        *float64                `json:"jarak_km,omitempty"`
	TanggalSelesai *time.Time              `json:"tanggal_selesai,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
	Layanan        *LayananBriefResponse   `json:"layanan,omitempty"`
	KurirJemput    *KurirBriefResponse     `json:"kurir_jemput,omitempty"`
	KurirAntar     *KurirBriefResponse     `json:"kurir_antar,omitempty"`
	Transaksi      *TransaksiBriefResponse `json:"transaksi,omitempty"`
}

type UpdateStatusPesananAdminRequest struct {
	StatusPesanan model.StatusPesanan `json:"status_pesanan" binding:"required,oneof=menunggu_penjemputan dijemput diterima diproses siap_diantar sedang_diantar selesai menunggu_pembayaran_batal dibatalkan"`
	IDKurirJemput *uuid.UUID          `json:"id_kurir_jemput" binding:"omitempty"`
	IDKurirAntar  *uuid.UUID          `json:"id_kurir_antar" binding:"omitempty"`
}

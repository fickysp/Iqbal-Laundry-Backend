package laporan

import (
	"github.com/shopspring/decimal"
)

type LaporanKeuanganResponse struct {
	PeriodeBulan        string          `json:"periode_bulan"`
	TotalPemasukan      decimal.Decimal `json:"total_pemasukan"`
	TotalPengeluaran    decimal.Decimal `json:"total_pengeluaran"`
	LabaBersih          decimal.Decimal `json:"laba_bersih"`
	TotalPesananSelesai int64           `json:"total_pesanan_selesai"`
	TanggalDibuat       string          `json:"tanggal_dibuat"`
}

type DashboardKPIResponse struct {
	PesananHariIni     int64           `json:"pesanan_hari_ini"`
	PesananAktifCount  int64           `json:"pesanan_aktif_count"`
	KurirAktifCount    int64           `json:"kurir_aktif_count"`
	PendapatanBulanIni decimal.Decimal `json:"pendapatan_bulan_ini"`
}

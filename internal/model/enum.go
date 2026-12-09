package model

type NotificationType string
type StatusPesanan string
type StatusPembayaran string
type Role string
type TipeTugas string
type KategoriPengeluaran string

const (
	UserRole  Role = "user"
	AdminRole Role = "admin"
	KurirRole Role = "kurir"

	NotificationOrder    NotificationType = "pesanan"
	NotificationDiscount NotificationType = "diskon"
	NotificationSystem   NotificationType = "sistem"

	StatusMenungguPenjemputan      StatusPesanan = "menunggu_penjemputan"
	StatusDijemput                 StatusPesanan = "dijemput"
	StatusDiterima                 StatusPesanan = "diterima"
	StatusDiproses                 StatusPesanan = "diproses"
	StatusSiapDiantar              StatusPesanan = "siap_diantar"
	StatusSedangDiantar            StatusPesanan = "sedang_diantar"
	StatusSelesai                  StatusPesanan = "selesai"
	StatusMenungguPembayaranBatal StatusPesanan = "menunggu_pembayaran_batal"
	StatusDibatalkan               StatusPesanan = "dibatalkan"

	PembayaranPending    StatusPembayaran = "pending"
	PembayaranSuccess    StatusPembayaran = "success"
	PembayaranSettlement StatusPembayaran = "settlement"
	PembayaranCancel     StatusPembayaran = "cancel"
	PembayaranExpired    StatusPembayaran = "expired"
	PembayaranDeny       StatusPembayaran = "deny"

	TipePenjemputan TipeTugas = "penjemputan"
	TipePengantaran TipeTugas = "pengantaran"

	KategoriBensinKurir  KategoriPengeluaran = "bensin_kurir"
	KategoriTenagaKurir  KategoriPengeluaran = "tenaga_kurir"
	KategoriBahanLaundry KategoriPengeluaran = "bahan_laundry"
	KategoriOperasional  KategoriPengeluaran = "operasional"
)

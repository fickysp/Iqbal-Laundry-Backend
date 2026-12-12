package sentinel

import "errors"

var (
	// Umum & Auth
	ErrValidate            = "Data tidak valid, cek kembali data anda"
	ErrInternalServerError = errors.New("terjadi kesalahan pada server")
	ErrInvalidCredentials  = errors.New("Email atau password salah")
	ErrEmailIsUsed         = errors.New("Email sudah digunakan")
	ErrPhoneIsUsed         = errors.New("Nomor telepon sudah digunakan")
	ErrUserNotFound        = errors.New("pengguna tidak ditemukan")
	ErrUnauthorized        = errors.New("akses tidak diizinkan")

	// Layanan
	ErrLayananNameIsUsed = errors.New("layanan sudah ada")
	ErrLayananNotFound   = errors.New("layanan tidak ditemukan")
	ErrInvalidTarif      = errors.New("tarif layanan harus lebih besar dari 0")

	// Voucher
	ErrVoucherNotFound      = errors.New("voucher tidak ditemukan")
	ErrInvalidDiscount      = errors.New("nilai diskon harus lebih besar dari 0")
	ErrVoucherCodeIsUsed    = errors.New("kode voucher sedang aktif atau masih berlaku")
	ErrInvalidVoucherPeriod = errors.New("tanggal akhir harus setelah tanggal mulai")

	// Pengeluaran
	ErrPengeluaranNotFound = errors.New("pengeluaran tidak ditemukan")
	ErrInvalidNominal      = errors.New("nominal pengeluaran harus lebih besar dari 0")
	ErrInvalidDateRange    = errors.New("rentang tanggal tidak valid")

	// Kurir, Pesanan, Transaksi, & Storage
	ErrPesananNotFound            = errors.New("pesanan tidak ditemukan")
	ErrTransaksiNotFound          = errors.New("transaksi tidak ditemukan")
	ErrInvalidStatusPembayaran    = errors.New("perubahan status pembayaran tidak valid")
	ErrPaymentGatewayNotConfigured = errors.New("konfigurasi payment gateway midtrans belum lengkap")
	ErrPaymentGatewayFailed       = errors.New("gagal berkomunikasi dengan payment gateway")
	ErrInvalidPaymentAmount       = errors.New("nominal pembayaran harus lebih besar dari 0")
	ErrForbiddenOrderAccess       = errors.New("anda tidak memiliki akses ke pesanan ini")
	ErrInvalidStatusOrder      = errors.New("perubahan status pesanan tidak valid")
	ErrBuktiFotoRequired       = errors.New("foto bukti serah-terima wajib dilampirkan")
	ErrInvalidFileFormat       = errors.New("format file harus berupa .jpg, .jpeg, .png, atau .webp")
	ErrFileTooLarge            = errors.New("ukuran file maksimal 5 MB")
)

package kurir

import (
	"context"
	"log/slog"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/supabase"
	"github.com/google/uuid"
)

type KurirUsecase interface {
	GetAllKurir(ctx context.Context, isActive *bool) ([]KurirListResponse, error)
	UpdateStatusAktif(ctx context.Context, kurirID uuid.UUID, isActive bool) error
	GetTugasHariIni(ctx context.Context, kurirID uuid.UUID) ([]TugasKurirResponse, error)
	UpdateStatusPesanan(ctx context.Context, kurirID uuid.UUID, pesananID uuid.UUID, req UpdateStatusPesananRequest, fileInput *supabase.FileUploadInput) error
}

type kurirUsecase struct {
	repo    KurirRepository
	storage supabase.SupabaseStorage
}

func NewKurirUsecase(repo KurirRepository, storage supabase.SupabaseStorage) KurirUsecase {
	return &kurirUsecase{
		repo:    repo,
		storage: storage,
	}
}

func (u *kurirUsecase) GetAllKurir(ctx context.Context, isActive *bool) ([]KurirListResponse, error) {
	var list []model.User
	var err error
	if isActive != nil {
		list, err = u.repo.FindKurirByStatus(ctx, *isActive)
		if err != nil {
			slog.Error("gagal mengambil daftar kurir berdasarkan status", "error", err, "is_active", *isActive)
			return nil, sentinel.ErrInternalServerError
		}
	} else {
		list, err = u.repo.FindAllKurir(ctx)
		if err != nil {
			slog.Error("gagal mengambil semua daftar kurir", "error", err)
			return nil, sentinel.ErrInternalServerError
		}
	}

	res := make([]KurirListResponse, 0, len(list))
	for _, k := range list {
		res = append(res, KurirListResponse{
			IDUser:      k.IDUser,
			NamaLengkap: k.NamaLengkap,
			Email:       k.Email,
			NoTelp:      k.NoTelp,
			IsActive:    k.IsActive,
		})
	}
	return res, nil
}

func (u *kurirUsecase) UpdateStatusAktif(ctx context.Context, kurirID uuid.UUID, isActive bool) error {
	if err := u.repo.UpdateIsActive(ctx, kurirID, isActive); err != nil {
		slog.Error("gagal memperbarui status aktif kurir", "error", err, "id_kurir", kurirID)
		return err
	}
	return nil
}

func (u *kurirUsecase) GetTugasHariIni(ctx context.Context, kurirID uuid.UUID) ([]TugasKurirResponse, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	list, err := u.repo.FindTugasHariIni(ctx, kurirID, startOfDay, endOfDay)
	if err != nil {
		slog.Error("gagal mengambil daftar tugas kurir hari ini", "error", err, "id_kurir", kurirID)
		return nil, sentinel.ErrInternalServerError
	}

	responses := make([]TugasKurirResponse, 0, len(list))
	for _, p := range list {
		jenisTugas := model.TipePenjemputan
		if p.IDKurirAntar != nil && *p.IDKurirAntar == kurirID &&
			(p.StatusPesanan == model.StatusSiapDiantar || p.StatusPesanan == model.StatusSedangDiantar || p.StatusPesanan == model.StatusSelesai) {
			jenisTugas = model.TipePengantaran
		}

		nama := ""
		noTelp := ""
		if p.Pelanggan.User != nil {
			nama = p.Pelanggan.User.NamaLengkap
			noTelp = p.Pelanggan.User.NoTelp
		} else {
			if p.Pelanggan.NamaTamu != nil {
				nama = *p.Pelanggan.NamaTamu
			}
			if p.Pelanggan.NoTelp != nil {
				noTelp = *p.Pelanggan.NoTelp
			}
		}

		alamat := p.AlamatJemput
		if alamat == "" && p.Pelanggan.Alamat != nil {
			alamat = *p.Pelanggan.Alamat
		}

		responses = append(responses, TugasKurirResponse{
			IDPesanan:     p.IDPesanan,
			JenisTugas:    jenisTugas,
			StatusPesanan: p.StatusPesanan,
			JenisCucian:   p.JenisCucian,
			Berat:         p.Berat,
			TotalHarga:    p.TotalHarga,
			NamaPelanggan: nama,
			NoTelp:        noTelp,
			Alamat:        alamat,
			Latitude:      p.Latitude,
			Longitude:     p.Longitude,
			CreatedAt:     p.CreatedAt,
		})
	}

	return responses, nil
}

func (u *kurirUsecase) UpdateStatusPesanan(
	ctx context.Context,
	kurirID uuid.UUID,
	pesananID uuid.UUID,
	req UpdateStatusPesananRequest,
	fileInput *supabase.FileUploadInput,
) error {
	pesanan, err := u.repo.FindPesananByID(ctx, pesananID)
	if err != nil {
		slog.Error("gagal mencari pesanan", "error", err, "id_pesanan", pesananID)
		return sentinel.ErrInternalServerError
	}
	if pesanan == nil {
		return sentinel.ErrPesananNotFound
	}

	nextStatus := model.StatusPesanan(req.StatusPesanan)

	// Validasi otorisasi peran kurir (jemput vs antar) & urutan transisi status
	if err := validateKurirTransition(pesanan, kurirID, nextStatus); err != nil {
		slog.Warn("akses atau transisi status pesanan oleh kurir ditolak",
			"id_kurir", kurirID,
			"id_pesanan", pesananID,
			"current_status", pesanan.StatusPesanan,
			"next_status", nextStatus,
		)
		return err
	}

	now := time.Now()
	var tanggalSelesai *time.Time
	var bukti *model.BuktiPengiriman
	var uploadedURL string

	// Wajib lampirkan foto bukti saat serah-terima di lokasi pelanggan (dijemput / selesai)
	switch nextStatus {
	case model.StatusDijemput:
		if fileInput == nil {
			return sentinel.ErrBuktiFotoRequired
		}
		url, uploadErr := u.storage.UploadFile(*fileInput, "bukti-pengiriman")
		if uploadErr != nil {
			return uploadErr
		}
		uploadedURL = url

		bukti = &model.BuktiPengiriman{
			IDBukti:    uuid.New(),
			IDPesanan:  pesananID,
			IDKurir:    kurirID,
			Tipe:       model.TipePenjemputan,
			FotoURL:    uploadedURL,
			Catatan:    req.Catatan,
			WaktuSerah: now,
		}

	case model.StatusSelesai:
		if fileInput == nil {
			return sentinel.ErrBuktiFotoRequired
		}
		url, uploadErr := u.storage.UploadFile(*fileInput, "bukti-pengiriman")
		if uploadErr != nil {
			return uploadErr
		}
		uploadedURL = url

		tanggalSelesai = &now
		bukti = &model.BuktiPengiriman{
			IDBukti:    uuid.New(),
			IDPesanan:  pesananID,
			IDKurir:    kurirID,
			Tipe:       model.TipePengantaran,
			FotoURL:    uploadedURL,
			Catatan:    req.Catatan,
			WaktuSerah: now,
		}
	}

	if err := u.repo.UpdateStatusPesananTx(ctx, pesananID, nextStatus, tanggalSelesai, bukti); err != nil {
		// Rollback upload file ke Supabase Storage jika transaksi database gagal
		if uploadedURL != "" {
			if delErr := u.storage.DeleteFile(uploadedURL); delErr != nil {
				slog.Error("gagal menghapus file saat rollback bukti pengiriman", "url", uploadedURL, "error", delErr)
			}
		}
		slog.Error("gagal memperbarui status pesanan oleh kurir", "error", err, "id_pesanan", pesananID)
		return sentinel.ErrInternalServerError
	}

	return nil
}

func validateKurirTransition(pesanan *model.Pesanan, kurirID uuid.UUID, next model.StatusPesanan) error {
	isKurirJemput := pesanan.IDKurirJemput != nil && *pesanan.IDKurirJemput == kurirID
	isKurirAntar := pesanan.IDKurirAntar != nil && *pesanan.IDKurirAntar == kurirID

	if !isKurirJemput && !isKurirAntar {
		return sentinel.ErrForbiddenOrderAccess
	}

	switch next {
	case model.StatusDijemput:
		if !isKurirJemput {
			return sentinel.ErrForbiddenOrderAccess
		}
		if pesanan.StatusPesanan != model.StatusMenungguPenjemputan {
			return sentinel.ErrInvalidStatusOrder
		}

	case model.StatusSedangDiantar:
		if !isKurirAntar {
			return sentinel.ErrForbiddenOrderAccess
		}
		if pesanan.StatusPesanan != model.StatusSiapDiantar {
			return sentinel.ErrInvalidStatusOrder
		}

	case model.StatusSelesai:
		if !isKurirAntar {
			return sentinel.ErrForbiddenOrderAccess
		}
		if pesanan.StatusPesanan != model.StatusSedangDiantar {
			return sentinel.ErrInvalidStatusOrder
		}

	default:
		return sentinel.ErrInvalidStatusOrder
	}

	return nil
}

package layanan

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// --- 1. MOCK REPOSITORY (Pengganti Database Asli) ---
type mockLayananRepo struct {
	layanan map[string]*LayananMock // Simulasi tabel layanan di memori
}

type LayananMock struct {
	ID           uuid.UUID
	JenisLayanan string
	Tarif        decimal.Decimal
}

func (m *mockLayananRepo) FindById(ctx context.Context, id string) (*LayananMock, error) {
	layanan, exists := m.layanan[id]
	if !exists {
		return nil, errors.New("record not found")
	}
	return layanan, nil
}

func (m *mockLayananRepo) Create(ctx context.Context, lay *LayananMock) error {
	if lay.ID == uuid.Nil {
		lay.ID = uuid.New()

	}

	if _, exists := m.layanan[lay.ID.String()]; exists {
		return errors.New("Duplicate primary key")
	}

	m.layanan[lay.ID.String()] = lay
	return nil
}

// --- 2. FUNGSI SERVICE YANG DIUJI ---
// (Contoh fungsi login sederhana yang menggunakan interface repo)
type LayananFind interface {
	FindById(ctx context.Context, id string) (*LayananMock, error)
	Create(ctx context.Context, lay *LayananMock) error
}

func Create(ctx context.Context, repo LayananFind, jenis string, tarif decimal.Decimal) error {
	if jenis == "" || tarif.LessThanOrEqual(decimal.Zero) {
		return errors.New("Nama layanan harus diisi dan tarif lebih dari 0")
	}

	layanan := &LayananMock{
		JenisLayanan: jenis,
		Tarif:        tarif,
	}

	if err := repo.Create(ctx, layanan); err != nil {
		return err
	}
	return nil
}
func GetLayananById(ctx context.Context, repo LayananFind, id string) (*LayananMock, error) {
	if id == "" {
		return nil, errors.New("Id layanan tidak boleh kosong")
	}

	resp, err := repo.FindById(ctx, id)
	if resp == nil && err != nil {
		return nil, err
	} else if resp == nil && err == nil {
		return nil, errors.New("Layanan tidak ditemukan")
	}

	return &LayananMock{
		ID:           resp.ID,
		JenisLayanan: resp.JenisLayanan,
		Tarif:        resp.Tarif,
	}, nil
}

// --- 3. UNIT TEST (Table-Driven Test) ---
func TestCreateLayanan(t *testing.T) {
	tests := []struct {
		name        string
		jenis       string
		tarif       decimal.Decimal
		expectError bool
	}{
		{
			name:        "Sukses-Tambah Layanan Valid",
			jenis:       "Cuci Komplit",
			tarif:       decimal.NewFromInt(8000),
			expectError: false,
		},
		{
			name:        "Gagal-Jenis Layanan Kosong",
			jenis:       "",
			tarif:       decimal.NewFromInt(8000),
			expectError: true,
		},
		{
			name:        "Gagal-Tarif Nol atau Negatif",
			jenis:       "Cuci Express",
			tarif:       decimal.Zero,
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Inisialisasi repo bersih di setiap skenario agar test terisolasi
			mockRepo := &mockLayananRepo{
				layanan: make(map[string]*LayananMock),
			}

			err := Create(context.Background(), mockRepo, tc.jenis, tc.tarif)

			if tc.expectError && err == nil {
				t.Errorf("seharusnya error, tapi malah sukses")
			}
			if !tc.expectError && err != nil {
				t.Errorf("seharusnya sukses, tapi error: %v", err)
			}
			// Pastikan data benar-benar masuk ke map jika skenario sukses
			if !tc.expectError && len(mockRepo.layanan) != 1 {
				t.Errorf("jumlah data tersimpan seharusnya 1, dapat %d", len(mockRepo.layanan))
			}
		})
	}
}

// --- 4. UNIT TEST: GET LAYANAN BY ID ---
func TestGetLayananById(t *testing.T) {
	// Siapkan 1 data awal di dalam mock repository
	existingID := uuid.New()
	mockRepo := &mockLayananRepo{
		layanan: map[string]*LayananMock{
			existingID.String(): {
				ID:           existingID,
				JenisLayanan: "Setrika Saja",
				Tarif:        decimal.NewFromInt(5000),
			},
		},
	}

	tests := []struct {
		name        string
		searchID    string
		wantJenis   string
		expectError bool
	}{
		{
			name:        "Sukses - Data Ditemukan",
			searchID:    existingID.String(),
			wantJenis:   "Setrika Saja",
			expectError: false,
		},
		{
			name:        "Gagal - ID Kosong",
			searchID:    "",
			wantJenis:   "",
			expectError: true,
		},
		{
			name:        "Gagal - ID Tidak Terdaftar",
			searchID:    uuid.New().String(),
			wantJenis:   "",
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := GetLayananById(context.Background(), mockRepo, tc.searchID)

			if tc.expectError && err == nil {
				t.Errorf("seharusnya error, tapi malah sukses")
			}
			if !tc.expectError && err != nil {
				t.Errorf("seharusnya sukses, tapi error: %v", err)
			}
			if !tc.expectError && res.JenisLayanan != tc.wantJenis {
				t.Errorf("jenis layanan tidak sesuai: dapat %q, ingin %q", res.JenisLayanan, tc.wantJenis)
			}
		})
	}
}

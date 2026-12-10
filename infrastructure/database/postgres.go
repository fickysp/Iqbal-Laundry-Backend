package database

import (
	"fmt"
	"log/slog"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/config"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config) *gorm.DB {

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
		cfg.DBSslmode,
		cfg.DBTz,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Info),
		DisableForeignKeyConstraintWhenMigrating: true,
	})

	if err != nil {
		slog.Error("Gagal terhubung dengan database", "error", err)
		panic(err)
	}

	slog.Info("Database berhasil terhubung!")
	if err := db.AutoMigrate(
		&model.User{},
		&model.Pelanggan{},
		&model.Layanan{},
		&model.Voucher{},
		&model.Pesanan{},
		&model.BuktiPengiriman{},
		&model.Transaksi{},
		&model.Notifikasi{},
		&model.Pengeluaran{},
		&model.LaporanKeuangan{},
	); err != nil {
		slog.Error("Gagal melakukan migrasi database", "error", err)
		panic(err)
	}

	slog.Info("Migrasi database berhasil")
	return db
}

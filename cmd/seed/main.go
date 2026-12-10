package main

import (
	"log/slog"
	"os"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/config"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/infrastructure/database"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/logger"
)

func main() {
	logger.InitLogger()
	cfg := config.Load()
	db := database.Connect(cfg)

	if err := database.Seed(db); err != nil {
		slog.Error("Gagal menjalankan seeder database", "error", err)
		os.Exit(1)
	}

	slog.Info("Seeder database berhasil dijalankan")
}

package bootstrap

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/config"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/infrastructure/database"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/auth"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/kurir"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/laporan"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/layanan"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/pelanggan"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/pengeluaran"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/pesanan"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/transaksi"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/voucher"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/logger"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/midtrans"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/supabase"
	"github.com/gin-gonic/gin"
)

func Start() error {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err == nil {
		time.Local = loc
	}

	cfg := config.Load()
	db := database.Connect(cfg)
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWTSecret)
	supabaseStorage := supabase.NewSupabaseStorage(cfg.SupabaseURL, cfg.SupabaseKey, cfg.SupabaseBucket)
	midtransClient := midtrans.NewClient(cfg.MidtransServerKey, cfg.MidtransIsProduction)

	logger.InitLogger()
	helper.InitValidator()
	if cfg.AppEnv != "production" {
		if err := database.Seed(db); err != nil {
			slog.Error("Gagal menjalankan seeder", "error", err)
		}
	}
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server is running",
		})
	})

	api := router.Group("/api/v1")

	public := api.Group("")
	protected := api.Group("")
	protected.Use(authMiddleware.RequireToken())

	pelangganRepo := pelanggan.NewPelangganRepository(db)
	authRepo := auth.NewAuthRepository(db)
	layananRepo := layanan.NewLayananRepository(db)
	voucherRepo := voucher.NewVoucherRepository(db)
	kurirRepo := kurir.NewKurirRepository(db)
	pengeluaranRepo := pengeluaran.NewPengeluaranRepository(db)
	pesananRepo := pesanan.NewPesananRepository(db)
	transaksiRepo := transaksi.NewTransaksiRepository(db)
	laporanRepo := laporan.NewLaporanRepository(db)

	authUsecase := auth.NewAuthUsecase(pelangganRepo, authRepo)
	layananUsecase := layanan.NewLayananUsecase(layananRepo)
	voucherUsecase := voucher.NewVoucherUsecase(voucherRepo)
	kurirUsecase := kurir.NewKurirUsecase(kurirRepo, supabaseStorage)
	pelangganUsecase := pelanggan.NewPelangganUsecase(pelangganRepo)
	pengeluaranUsecase := pengeluaran.NewPengeluaranUsecase(pengeluaranRepo)
	pesananUsecase := pesanan.NewPesananUsecaseWithPayment(pesananRepo, midtransClient, cfg.FrontendURL)
	transaksiUsecase := transaksi.NewTransaksiUsecaseWithGateway(
		transaksiRepo,
		cfg.MidtransServerKey,
		cfg.MidtransClientKey,
		cfg.MidtransIsProduction,
		cfg.FrontendURL,
		midtransClient,
	)
	laporanUsecase := laporan.NewLaporanUsecase(laporanRepo)

	auth.NewAuthHandler(public, protected, authUsecase, authMiddleware, cfg)
	layanan.NewLayananHandler(public, protected, layananUsecase, authMiddleware)
	voucher.NewVoucherHandler(public, protected, voucherUsecase, authMiddleware)
	kurir.NewKurirHandler(protected, kurirUsecase, authMiddleware)
	pelanggan.NewPelangganHandler(protected, pelangganUsecase, authMiddleware)
	pengeluaran.NewPengeluaranHandler(protected, pengeluaranUsecase, authMiddleware)
	pesanan.NewPesananHandler(public, protected, pesananUsecase, authMiddleware)
	transaksi.NewTransaksiHandler(public, protected, transaksiUsecase, authMiddleware)
	laporan.NewLaporanHandler(protected, laporanUsecase, authMiddleware)

	port := os.Getenv("PORT")

	if port == "" {
		port = cfg.AppPort
	}

	slog.Info("HTTP server started", "port", port)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}

	return nil
}

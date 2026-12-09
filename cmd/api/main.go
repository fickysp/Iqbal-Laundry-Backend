package main

import (
	"log/slog"
	"os"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/bootstrap"
)

func main() {
	err := bootstrap.Start()
	if err != nil {
		slog.Error("Gagal menjalankan server", "error", err)
		os.Exit(1)
	}
}

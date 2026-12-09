package shared

import (
	"context"
	"log"
	"os"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func NewConfig() *sheets.Service {
	ctx := context.Background()
	credentialsJSON := os.Getenv("GOOGLE_CREDENTIALS")
	ser, err := sheets.NewService(ctx, option.WithAuthCredentialsJSON(option.CredentialsType(credentialsJSON), []byte(credentialsJSON)))
	if err != nil {
		log.Fatal("Cannot connect to Google Spreadsheets: ", err)
		return nil
	}
	return ser
}

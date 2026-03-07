package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Morphhed/mbgsehat/internal/database"
	"github.com/Morphhed/mbgsehat/internal/delivery/handler"
	"github.com/Morphhed/mbgsehat/internal/repository"
	"github.com/Morphhed/mbgsehat/routes"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan environment OS")
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	appPort := os.Getenv("APP_PORT")

	if appPort == "" {
		appPort = "8080"
	}

	db := database.NewPostgresConnection(host, port, user, password, dbname)
	defer db.Close()

	sensorHandler := handler.NewSensorHandler(repository.NewSensorRepository(db))
	reportHandler := handler.NewReportHandler(repository.NewReportRepository(db))

	// Buat satu router utama
	mux := http.NewServeMux()

	// Daftarkan semua routes ke mux utama
	routes.SetupRoutes(mux, sensorHandler, reportHandler)

	log.Printf("Nutri-Guard Backend server running on port %s...", appPort)
	log.Fatal(http.ListenAndServe(":"+appPort, mux)) // Hanya mengirim satu mux
}

package routes

import (
	"net/http"

	"github.com/Morphhed/mbgsehat/internal/delivery/handler"
)

func SetupRoutes(sensorHandler *handler.SensorHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// Endpoint IoT
	mux.HandleFunc("/api/sensor/upload", sensorHandler.ReceiveData)
	mux.HandleFunc("/api/sensor/latest", sensorHandler.GetLatestData)

	// Endpoint Laporan Dashboard (BARU)
	mux.HandleFunc("/api/report/save", sensorHandler.SaveReport)
	mux.HandleFunc("/api/report/all", sensorHandler.GetReports)

	fs := http.FileServer(http.Dir("./uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", fs))

	return mux
}

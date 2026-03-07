package routes

import (
	"net/http"

	"github.com/Morphhed/mbgsehat/internal/delivery/handler"
)

func SetupRoutes(mux *http.ServeMux, sensorHandler *handler.SensorHandler, reportHandler *handler.ReportHandler) {
	// Endpoint Sensor
	mux.HandleFunc("/api/sensor/upload", sensorHandler.ReceiveData)
	mux.HandleFunc("/api/sensor/latest", sensorHandler.GetLatestData)

	// Endpoint Report
	mux.HandleFunc("/api/report/save", reportHandler.SaveReport)
	mux.HandleFunc("/api/report/all", reportHandler.GetReports)

	// Static files untuk foto
	fs := http.FileServer(http.Dir("./uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", fs))
}

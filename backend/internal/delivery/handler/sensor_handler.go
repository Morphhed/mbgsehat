package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/Morphhed/mbgsehat/internal/delivery/http/request"
	"github.com/Morphhed/mbgsehat/internal/delivery/http/response"
	"github.com/Morphhed/mbgsehat/internal/domain"
	"github.com/Morphhed/mbgsehat/internal/repository"
)

type SensorHandler struct {
	Repo *repository.SensorRepository
}

func NewSensorHandler(repo *repository.SensorRepository) *SensorHandler {
	return &SensorHandler{Repo: repo}
}

func (h *SensorHandler) ReceiveData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Method not allowed"})
		return
	}

	var req request.SensorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Bad request format"})
		return
	}

	sensorData := domain.SensorData{
		Temperature: req.Temperature,
		Humidity:    req.Humidity,
		GasValue:    req.GasValue,
		PHValue:     req.PHValue,
		Status:      req.Status,
	}

	if err := h.Repo.Insert(sensorData); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Failed to save data"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response.BaseResponse{Message: "Data saved successfully"})
}

func (h *SensorHandler) GetLatestData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Method not allowed"})
		return
	}

	data, err := h.Repo.GetLatest()
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Data not found"})
		return
	}

	res := response.SensorResponse{
		Temperature: data.Temperature,
		Humidity:    data.Humidity,
		GasValue:    data.GasValue,
		PHValue:     data.PHValue,
		Status:      data.Status,
		Timestamp:   data.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func saveUploadedFile(r *http.Request, formKey string) string {
	file, header, err := r.FormFile(formKey)
	if err != nil {
		return "" // Kembalikan string kosong jika tidak ada file yang diupload
	}
	defer file.Close()

	// Buat folder 'uploads' secara otomatis jika belum ada
	os.MkdirAll("uploads", os.ModePerm)

	// Buat nama file unik (gabungan timestamp dan nama asli file)
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), header.Filename)
	filepath := filepath.Join("uploads", filename)

	dst, err := os.Create(filepath)
	if err != nil {
		return ""
	}
	defer dst.Close()

	io.Copy(dst, file)
	return filename // Mengembalikan nama file untuk disimpan di database
}

func (h *SensorHandler) SaveReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parsing form dengan batas ukuran file maksimal 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Gagal memproses form data", http.StatusBadRequest)
		return
	}

	// Mengambil data teks
	foodQty, _ := strconv.Atoi(r.FormValue("food_qty"))
	gasValue, _ := strconv.Atoi(r.FormValue("gas_value"))
	temperature, _ := strconv.ParseFloat(r.FormValue("temperature"), 64)
	phValue, _ := strconv.ParseFloat(r.FormValue("ph_value"), 64)

	// Memproses dan menyimpan file fisik ke folder 'uploads'
	photoMbgName := saveUploadedFile(r, "photo_mbg")
	photoSchoolName := saveUploadedFile(r, "photo_school")

	req := domain.Report{
		CityName:     r.FormValue("city_name"),
		DistrictName: r.FormValue("district_name"),
		FoodType:     r.FormValue("food_type"),
		FoodQty:      foodQty,
		GasValue:     gasValue,
		Temperature:  temperature,
		PHValue:      phValue,
		Status:       r.FormValue("status"),
		TimeRange:    r.FormValue("time_range"),
		PhotoMBG:     photoMbgName,
		PhotoSchool:  photoSchoolName,
	}

	if err := h.Repo.InsertReport(req); err != nil {
		http.Error(w, "Gagal menyimpan laporan ke database", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Laporan beserta foto berhasil disimpan!"})
}

func (h *SensorHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	reports, err := h.Repo.GetAllReports()
	if err != nil {
		http.Error(w, "Data not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(reports)
}

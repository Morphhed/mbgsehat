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

type ReportHandler struct {
	Repo *repository.ReportRepository
}

func NewReportHandler(repo *repository.ReportRepository) *ReportHandler {
	return &ReportHandler{Repo: repo}
}

func (h *ReportHandler) SaveReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json") // Tambahkan Header Content-Type

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Method not allowed"})
		return
	}

	// Parsing form dengan batas ukuran file maksimal 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Gagal memproses form data"})
		return
	}

	foodQty, _ := strconv.Atoi(r.FormValue("food_qty"))
	gasValue, _ := strconv.Atoi(r.FormValue("gas_value"))
	temperature, _ := strconv.ParseFloat(r.FormValue("temperature"), 64)
	phValue, _ := strconv.ParseFloat(r.FormValue("ph_value"), 64)

	// Petakan ke struct Request
	reqData := request.ReportRequest{
		CityName:     r.FormValue("city_name"),
		DistrictName: r.FormValue("district_name"),
		FoodType:     r.FormValue("food_type"),
		FoodQty:      foodQty,
		GasValue:     gasValue,
		Temperature:  temperature,
		PHValue:      phValue,
		Status:       r.FormValue("status"),
		TimeRange:    r.FormValue("time_range"),
	}

	photoMbgName := saveUploadedFile(r, "photo_mbg")
	photoSchoolName := saveUploadedFile(r, "photo_school")

	// Petakan dari Request ke Domain
	reportDomain := domain.Report{
		CityName:     reqData.CityName,
		DistrictName: reqData.DistrictName,
		FoodType:     reqData.FoodType,
		FoodQty:      reqData.FoodQty,
		GasValue:     reqData.GasValue,
		Temperature:  reqData.Temperature,
		PHValue:      reqData.PHValue,
		Status:       reqData.Status,
		TimeRange:    reqData.TimeRange,
		PhotoMBG:     photoMbgName,
		PhotoSchool:  photoSchoolName,
	}

	if err := h.Repo.InsertReport(reportDomain); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Gagal menyimpan laporan ke database"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response.BaseResponse{Message: "Laporan beserta foto berhasil disimpan!"})
}

func (h *ReportHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Method not allowed"})
		return
	}

	reports, err := h.Repo.GetAllReports()
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Data not found"})
		return
	}

	// Petakan dari Domain ke struct Response
	var res []response.ReportResponse
	for _, rep := range reports {
		res = append(res, response.ReportResponse{
			ID:           rep.ID,
			CityName:     rep.CityName,
			DistrictName: rep.DistrictName,
			FoodType:     rep.FoodType,
			FoodQty:      rep.FoodQty,
			GasValue:     rep.GasValue,
			Temperature:  rep.Temperature,
			PHValue:      rep.PHValue,
			Status:       rep.Status,
			TimeRange:    rep.TimeRange,
			PhotoMBG:     rep.PhotoMBG,
			PhotoSchool:  rep.PhotoSchool,
			CreatedAt:    rep.CreatedAt,
		})
	}

	// Jika data kosong, kembalikan array kosong bukan null
	if res == nil {
		res = []response.ReportResponse{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func saveUploadedFile(r *http.Request, formKey string) string {
	file, header, err := r.FormFile(formKey)
	if err != nil {
		return ""
	}
	defer file.Close()

	os.MkdirAll("uploads", os.ModePerm)

	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), header.Filename)
	savePath := filepath.Join("uploads", filename)

	dst, err := os.Create(savePath)
	if err != nil {
		return ""
	}
	defer dst.Close()

	io.Copy(dst, file)
	return filename
}

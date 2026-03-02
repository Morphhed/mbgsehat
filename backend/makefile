# ==============================================================================
# Variabel Konfigurasi
# ==============================================================================
DB_CONTAINER = mbgsehat-db
DB_USER = root
DB_NAME = mbgsehat_db

.PHONY: help setup-all docker-up docker-down migrate-up migrate-down migrate-reset backend-run frontend-install frontend-run

# Menampilkan bantuan saat hanya mengetik `make`
help:
	@echo "Daftar Perintah Makefile Nutri-Guard:"
	@echo "  make setup-all      : 🚀 Menyiapkan semuanya (Docker, Migrasi DB, Install Frontend)"
	@echo "  make docker-up      : 🐳 Menyalakan database PostgreSQL via Docker"
	@echo "  make docker-down    : 🛑 Mematikan database Docker"
	@echo "  make migrate-up     : 🗄️  Membuat semua tabel (sensor & laporan) di database"
	@echo "  make backend-run    : ⚙️  Menjalankan server backend (Golang)"
	@echo "  make frontend-run   : 💻 Menjalankan server frontend (React/Vite)"

# ==============================================================================
# 1. PERINTAH DOCKER & DATABASE
# ==============================================================================
docker-up:
	docker-compose -f ../docker-compose.yml up -d --build

docker-down:
	docker-compose -f ../docker-compose.yml down

# Mengeksekusi SEMUA file .up.sql sekaligus
migrate-up:
	@echo "Menjalankan semua file migrasi UP..."
	cat migrations/*.up.sql | docker exec -i $(DB_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME)
	@echo "✅ Migrasi UP selesai! Semua tabel berhasil dibuat."

# Mengeksekusi SEMUA file .down.sql sekaligus
migrate-down:
	@echo "Menjalankan semua file migrasi DOWN..."
	cat migrations/*.down.sql | docker exec -i $(DB_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME)
	@echo "🚨 Migrasi DOWN selesai! Semua tabel dihapus."

# Menjalankan DOWN lalu UP secara berurutan sekaligus (Sangat berguna untuk testing)
migrate-reset: migrate-down migrate-up
	@echo "🔄 Database berhasil di-reset ke kondisi awal!"

# ==============================================================================
# 2. PERINTAH BACKEND (GOLANG)
# ==============================================================================
backend-tidy:
	go mod tidy

backend-run:
	go run cmd/main.go

# ==============================================================================
# 3. PERINTAH FRONTEND (REACT/VITE)
# ==============================================================================
# Pindah ke folder frontend (naik 1 tingkat) lalu jalankan npm
frontend-install:
	cd ../frontend && npm install

frontend-run:
	cd ../frontend && npm run dev

# ==============================================================================
# 4. MAGIC COMMAND (ALL-IN-ONE SETUP)
# ==============================================================================
setup-all: docker-up frontend-install
	@echo "Menunggu database siap (5 detik)..."
	@sleep 5
	@make migrate-up
	@echo "================================================================"
	@echo "🎉 SETUP SELESAI! SEMUA DEPENDENSI & DATABASE SUDAH SIAP."
	@echo "================================================================"
	@echo "Sekarang, buka 2 terminal baru di VS Code untuk menjalankan server:"
	@echo "Terminal 1: Ketik -> make backend-run"
	@echo "Terminal 2: Ketik -> make frontend-run"
	@echo "================================================================"
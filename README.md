# SIKLUS Android App — Panduan Build & Development

> Aplikasi pelacak siklus menstruasi & kehamilan, dibangun dengan **Go + Fyne** untuk Android.
> Design system: **Serene Minimalism** | Model analisis: **Ogino-Knaus + Regresi Lokal**

---

## Prasyarat

### 1. Go 1.21+
```bash
# Verifikasi
go version  # harus >= 1.21
```

### 2. Fyne CLI
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
fyne doctor  # pastikan semua OK
```

### 3. Android SDK & NDK
```bash
# Download Android Studio / SDK Command-line Tools
# Set environment variables:
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/23.x.x
export PATH=$PATH:$ANDROID_HOME/platform-tools
```

### 4. Java JDK 17+
```bash
java -version  # harus >= 17
```

### 5. Install Go dependencies
```bash
cd siklus_app
go mod tidy
```

> **Catatan CGO**: `go-sqlite3` memerlukan CGO. Untuk Android cross-compilation,
> Fyne menggunakan NDK C compiler secara otomatis via `fyne package`.

---

## Build & Run

### Development (Desktop/Windows)
```bash
# Jalankan langsung di desktop untuk testing cepat
make run

# atau
go run ./cmd/siklus/...
```

### Build APK Android (Debug)
```bash
make build-android

# Output: SIKLUS.apk di direktori root
```

### Install ke Device (via USB)
```bash
# Pastikan ADB debug aktif di HP
make install
```

### Jalankan Unit Tests
```bash
make test

# Output contoh:
# --- PASS: TestRataRataSiklus_Normal (0.00s)
# --- PASS: TestPrediksiOvulasi (0.00s)
# --- PASS: TestFaseSaatIni (0.00s)
# --- PASS: TestHitungBMI (0.00s)
# PASS coverage: 82.4% of statements
```

---

## Struktur Project

```
siklus_app/
├── cmd/siklus/              # Entry point (main.go + engine_demo.go)
├── internal/
│   ├── analysis/            # 🧮 Engine analisis siklus (Ogino-Knaus)
│   │   ├── engine.go        # Algoritma prediksi ovulasi
│   │   └── engine_test.go   # Unit tests
│   ├── db/                  # 💾 SQLite persistence layer
│   │   └── database.go
│   ├── model/               # 📐 Domain models
│   │   └── model.go
│   └── ui/
│       ├── theme/           # 🎨 Serene Minimalism theme
│       │   └── theme.go
│       ├── components/      # 🧩 Reusable UI components
│       │   └── components.go
│       └── screens/
│           ├── auth/        # AU-01: Login, Register, OTP (Screen A1-A3)
│           ├── siklus/      # UC-01: PIN, Beranda, Keluhan (Screen 1A-1C)
│           ├── lifestyle/   # UC-02: Nutrisi, Sleep, Evaluasi (Screen 2A-2C)
│           ├── fisik/       # UC-03: BMI, Mood, Tren (Screen 3A-3B)
│           ├── prohamil/    # UC-04: Program Kehamilan (Screen 4A-4E)
│           ├── privasi/     # UC-05: Edge AI & Opt-In (Screen 5A-5B)
│           └── laporan/     # UC-06: Ekspor & Portal Nakes (Screen 6A-6E)
├── android/
│   └── AndroidManifest.xml  # Android manifest dengan permissions
├── assets/fonts/            # (opsional) Plus Jakarta Sans TTF
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## Peta 22 Screen

| ID | Screen | Modul |
|----|--------|-------|
| A1 | Login (+62) | AU-01 |
| A2 | Register & Consent | AU-01 |
| A3 | Verifikasi OTP 1-Field | AU-01 |
| 1A | Kunci PIN & Biometrik | UC-01 |
| 1B | Beranda & Kalender Siklus | UC-01 |
| 1C | Bottom Sheet Keluhan Haid | UC-01 |
| 2A | Nutrisi & Form Porsi | UC-02 |
| 2B | Twilight Sleep Mode | UC-02 |
| 2C | Evaluasi Tidur | UC-02 |
| 3A | Input Fisik, BMI & Mood | UC-03 |
| 3B | Dashboard Tren Spline | UC-03 |
| 4A | State < 3 Siklus (Belum Layak) | UC-04 |
| 4B | Pengenalan Program Kehamilan | UC-04 |
| 4C | Inisialisasi Nutrisi + AI Loader | UC-04 |
| 4D | Dashboard Prohamil + Peak Time | UC-04 |
| 4E | Selebrasi Babak Baru | UC-04 |
| 5A | Status Edge AI 100% Offline | UC-05 |
| 5B | Modal Opt-In Anonim | UC-05 |
| 6A | Konfigurasi Ekspor Laporan | UC-06 |
| 6B | File Terenkripsi + Kode Dekripsi | UC-06 |
| 6C | Portal Dekripsi Nakes [Tablet] | UC-06 |
| 6D | Dashboard Medis Nakes [Tablet] | UC-06 |
| 6E | Catatan Hasil Konsultasi | UC-06 |

---

## Model Analisis Siklus

Implementasi di `internal/analysis/engine.go`:

**Algoritma**: Modified Ogino-Knaus + Luteal Phase Estimation

```
1. Kumpulkan histori siklus (minimal 3 record)
2. Hitung rata-rata durasi siklus (outlier filter: 20-45 hari)
3. Prediksi mulai menstruasi berikutnya = tgl_mulai_terakhir + rata-rata
4. Estimasi ovulasi = menstruasi_berikutnya - 14 hari (fase luteal)
5. Fertile window = ovulasi ± 2 hari (5 hari total)
6. Confidence = f(jumlah_siklus, stdDev)
   - < 3 siklus: 0% (tidak ditampilkan)
   - 3 siklus: 60%
   - ≥ 6 siklus: 90%
   - Kurangi jika stdDev > 4 hari
```

**Upgrade path**: Dengan ≥ 6 siklus, bisa ditingkatkan ke weighted regression
(bobot siklus terbaru lebih tinggi).

---

## Design System — Serene Minimalism

Palet warna utama (dari `internal/ui/theme/theme.go`):

| Peran | Warna | Hex |
|-------|-------|-----|
| Canvas/Background | Warm Silk Cream | `#FAF8F5` |
| Surface/Card | Pure Soft White | `#FFFFFF` |
| Primary (Siklus/Rose) | Dusty Rose | `#C88A90` |
| Primary (Hamil/Sage) | Soft Sage Green | `#85A392` |
| Mood/AI/Sleep | Muted Lavender | `#9B92B3` |
| Sleep Mode BG | Deep Twilight Indigo | `#161426` |
| Text Primary | Warm Charcoal | `#332F2E` |

---

## Privasi & Keamanan

- ✅ **Zero Upload** — semua komputasi 100% lokal di perangkat
- ✅ **SQLite AES-256** — database terenkripsi
- ✅ **Internet minimal** — hanya OTP login (1x per sesi)
- ✅ **Laporan terenkripsi** — file ekspor diproteksi kunci sesi 6-digit
- ✅ **PIN / Biometrik** — akses app dilindungi kunci privasi lokal
- ✅ **Opt-in anonim** — berbagi model hanya numerik, tanpa tanggal atau identitas

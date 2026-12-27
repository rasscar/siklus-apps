// Package model mendefinisikan semua struct domain untuk aplikasi SIKLUS.
package model

import "time"

// AppRole menunjukkan mode pengguna: siklus (menstruasi) atau hamil
type AppRole string

const (
	RoleSiklus AppRole = "siklus"
	RoleHamil  AppRole = "hamil"
)

// CyclePhase menunjukkan fase siklus menstruasi saat ini
type CyclePhase string

const (
	PhaseMenstruasi  CyclePhase = "menstruasi"
	PhaseFolikular   CyclePhase = "folikular"
	PhaseOvulasi     CyclePhase = "ovulasi"
	PhaseLuteal      CyclePhase = "luteal"
)

// User mewakili profil pengguna
type User struct {
	ID          int64
	Nama        string
	NomorHP     string // format: 62xxxxxxxxxx
	Role        AppRole
	PINHash     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CycleRecord mewakili satu catatan siklus menstruasi
type CycleRecord struct {
	ID             int64
	UserID         int64
	TanggalMulai   time.Time
	TanggalSelesai *time.Time // nil jika masih berlangsung
	DurasiHaid     int        // hari
	DurasiSiklus   int        // hari dari mulai ke mulai berikutnya
	Keluhan        []string   // simptom/keluhan harian
	CatatanHarian  string
	CreatedAt      time.Time
}

// HarianLog mewakili log harian keluhan, mood, fisik
type HarianLog struct {
	ID          int64
	UserID      int64
	Tanggal     time.Time
	Keluhan     []string   // e.g. ["Kram Perut", "Punggung Pegal"]
	Mood        int        // 1-5 (1=sangat buruk, 5=sangat baik)
	MoodLabel   string     // "😊 Senang", "😌 Tenang", "😔 Sedih", "😟 Cemas", "😤 Marah"
	BeratBadan  float64    // kg
	TinggiBadan float64    // cm (opsional, disimpan hanya saat berubah)
	BMI         float64    // dihitung otomatis
	Langkah     int        // step count dari sensor
	DetakJantung int       // BPM rata-rata harian
	CreatedAt   time.Time
}

// GayaHidupLog mewakili log gaya hidup harian (nutrisi + tidur)
type GayaHidupLog struct {
	ID               int64
	UserID           int64
	Tanggal          time.Time
	PorsiMakan       string   // "kecil", "sedang", "besar"
	KategoriRasa     []string // "hangat/sup", "gurih", "manis", "asam", "asin"
	JamMulaiTidur    *time.Time
	JamBangunTidur   *time.Time
	DurasiTidurMenit int
	KualitasTidur    int    // 1-5
	CatatanTidur     string
	CreatedAt        time.Time
}

// SupemenLog mewakili log suplemen harian untuk program kehamilan
type SuplemenLog struct {
	ID        int64
	UserID    int64
	Tanggal   time.Time
	Nama      string // "Asam Folat 400mcg", "Vitamin D", dll
	WaktuDosis string // "07:30"
	Diminum   bool
	CreatedAt time.Time
}

// MedicalNote mewakili catatan konsultasi medis dari nakes
type MedicalNote struct {
	ID              int64
	UserID          int64
	TanggalKonsultasi time.Time
	NamaDokter       string
	Spesialisasi     string
	Anjuran          string
	Diagnosis        string
	TindakLanjut     string
	CreatedAt        time.Time
}

// LaporanEkspor mewakili metadata laporan yang diekspor
type LaporanEkspor struct {
	ID           int64
	UserID       int64
	Periode      string    // "1bulan", "3bulan", "6bulan"
	TanggalBuat  time.Time
	PathFile     string
	KodeDekripsi string    // 6-digit temporary key untuk nakes
	Terenkripsi  bool
}

// OvulasiPrediction mewakili prediksi ovulasi dari engine analisis
type OvulasiPrediction struct {
	TanggalOvulasi    time.Time
	WindowMulai       time.Time  // fertile window start
	WindowSelesai     time.Time  // fertile window end
	Confidence        float64    // 0.0 - 1.0
	MetodePrediksi    string     // "ogino-knaus", "luteal-phase", "regression"
	TotalSiklusDianalisis int
	RataRataSiklus    float64
	StdDevSiklus      float64
}

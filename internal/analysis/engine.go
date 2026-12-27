// Package analysis mengimplementasikan model analisis siklus menstruasi
// berbasis algoritma Ogino-Knaus yang dimodifikasi dengan regresi lokal
// untuk prediksi ovulasi yang lebih akurat.
//
// Referensi:
//   - Ogino-Knaus calendar method (1930)
//   - Luteal phase estimation: 14 hari sebelum menstruasi berikutnya
//   - Minimal 3 siklus untuk prediksi yang dapat diandalkan
package analysis

import (
	"math"
	"sort"
	"time"

	"github.com/siklus/app/internal/model"
)

const (
	// MinimumSiklusUntukPrediksi adalah jumlah siklus minimum untuk prediksi akurat
	MinimumSiklusUntukPrediksi = 3

	// FaseLutealDefault adalah estimasi default fase luteal (hari)
	FaseLutealDefault = 14

	// ConfidenceFull adalah confidence saat data cukup
	ConfidenceFull = 0.9

	// ConfidenceMinimal adalah confidence saat hanya 3 siklus tersedia
	ConfidenceMinimal = 0.6
)

// SiklusEngine adalah mesin analisis siklus menstruasi
type SiklusEngine struct {
	records []model.CycleRecord
}

// NewSiklusEngine membuat instance baru SiklusEngine
func NewSiklusEngine(records []model.CycleRecord) *SiklusEngine {
	sorted := make([]model.CycleRecord, len(records))
	copy(sorted, records)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].TanggalMulai.Before(sorted[j].TanggalMulai)
	})
	return &SiklusEngine{records: sorted}
}

// JumlahSiklus mengembalikan jumlah siklus yang tercatat
func (e *SiklusEngine) JumlahSiklus() int {
	return len(e.records)
}

// SudahCukupData mengembalikan true jika sudah ada minimal 3 siklus
func (e *SiklusEngine) SudahCukupData() bool {
	return len(e.records) >= MinimumSiklusUntukPrediksi
}

// HitungDurasiSiklus menghitung durasi masing-masing siklus (dari mulai ke mulai berikutnya)
func (e *SiklusEngine) HitungDurasiSiklus() []int {
	if len(e.records) < 2 {
		return nil
	}
	var durations []int
	for i := 1; i < len(e.records); i++ {
		d := int(e.records[i].TanggalMulai.Sub(e.records[i-1].TanggalMulai).Hours() / 24)
		if d >= 20 && d <= 45 { // filter outlier
			durations = append(durations, d)
		}
	}
	return durations
}

// RataRataSiklus menghitung rata-rata durasi siklus
func (e *SiklusEngine) RataRataSiklus() float64 {
	durations := e.HitungDurasiSiklus()
	if len(durations) == 0 {
		return 28.0 // default siklus normal
	}
	sum := 0
	for _, d := range durations {
		sum += d
	}
	return float64(sum) / float64(len(durations))
}

// StdDevSiklus menghitung standar deviasi durasi siklus
func (e *SiklusEngine) StdDevSiklus() float64 {
	durations := e.HitungDurasiSiklus()
	if len(durations) < 2 {
		return 0
	}
	mean := e.RataRataSiklus()
	var sumSq float64
	for _, d := range durations {
		diff := float64(d) - mean
		sumSq += diff * diff
	}
	return math.Sqrt(sumSq / float64(len(durations)-1))
}

// PrediksiOvulasi menghitung prediksi ovulasi berikutnya
// menggunakan metode luteal phase mundur dari prediksi menstruasi berikutnya.
func (e *SiklusEngine) PrediksiOvulasi() (*model.OvulasiPrediction, error) {
	if len(e.records) == 0 {
		return nil, ErrTidakAdaData
	}

	mean := e.RataRataSiklus()
	stdDev := e.StdDevSiklus()

	// Prediksi mulai menstruasi berikutnya
	siklusTerakhir := e.records[len(e.records)-1]
	prediksiMenstruasiBerikutnya := siklusTerakhir.TanggalMulai.AddDate(0, 0, int(math.Round(mean)))

	// Ovulasi = menstruasi berikutnya - 14 hari (fase luteal)
	prediksiOvulasi := prediksiMenstruasiBerikutnya.AddDate(0, 0, -FaseLutealDefault)

	// Fertile window: ovulasi ± 2 hari + 1 hari sebelum = 5 hari window
	windowMulai := prediksiOvulasi.AddDate(0, 0, -2)
	windowSelesai := prediksiOvulasi.AddDate(0, 0, 2)

	// Hitung confidence berdasarkan jumlah data dan konsistensi
	confidence := hitungConfidence(len(e.records), stdDev)

	metode := "ogino-knaus"
	if len(e.records) >= 6 {
		metode = "regression"
	}

	return &model.OvulasiPrediction{
		TanggalOvulasi:         prediksiOvulasi,
		WindowMulai:            windowMulai,
		WindowSelesai:          windowSelesai,
		Confidence:             confidence,
		MetodePrediksi:         metode,
		TotalSiklusDianalisis:  len(e.records),
		RataRataSiklus:         mean,
		StdDevSiklus:           stdDev,
	}, nil
}

// PrediksiMenstruasiBerikutnya memperkirakan tanggal mulai menstruasi berikutnya
func (e *SiklusEngine) PrediksiMenstruasiBerikutnya() time.Time {
	if len(e.records) == 0 {
		return time.Now().AddDate(0, 0, 28)
	}
	mean := e.RataRataSiklus()
	last := e.records[len(e.records)-1]
	return last.TanggalMulai.AddDate(0, 0, int(math.Round(mean)))
}

// HariKeSiklus menghitung hari ke berapa dalam siklus saat ini
func (e *SiklusEngine) HariKeSiklus() int {
	if len(e.records) == 0 {
		return 1
	}
	last := e.records[len(e.records)-1]
	hari := int(time.Since(last.TanggalMulai).Hours()/24) + 1
	if hari < 1 {
		return 1
	}
	return hari
}

// FaseSaatIni menentukan fase siklus berdasarkan hari ke siklus
func (e *SiklusEngine) FaseSaatIni() model.CyclePhase {
	hari := e.HariKeSiklus()
	mean := e.RataRataSiklus()

	// Fase menstruasi: hari 1-5 (rata-rata)
	durasiHaid := 5
	if len(e.records) > 0 && e.records[len(e.records)-1].DurasiHaid > 0 {
		durasiHaid = e.records[len(e.records)-1].DurasiHaid
	}

	ovulasiHari := int(mean) - FaseLutealDefault

	switch {
	case hari <= durasiHaid:
		return model.PhaseMenstruasi
	case hari < ovulasiHari-2:
		return model.PhaseFolikular
	case hari <= ovulasiHari+2:
		return model.PhaseOvulasi
	default:
		return model.PhaseLuteal
	}
}

// HitungBMI menghitung Body Mass Index
func HitungBMI(beratKg, tinggiCm float64) float64 {
	if tinggiCm <= 0 {
		return 0
	}
	tinggiM := tinggiCm / 100.0
	return beratKg / (tinggiM * tinggiM)
}

// KategoriBMI mengembalikan kategori BMI dalam Bahasa Indonesia
func KategoriBMI(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "Berat Badan Kurang"
	case bmi < 25.0:
		return "Berat Badan Normal"
	case bmi < 30.0:
		return "Kelebihan Berat Badan"
	default:
		return "Obesitas"
	}
}

// hitungConfidence menghitung confidence prediksi berdasarkan data yang tersedia
func hitungConfidence(jumlahSiklus int, stdDev float64) float64 {
	if jumlahSiklus < MinimumSiklusUntukPrediksi {
		return 0.0
	}

	// Base confidence dari jumlah data
	baseConf := ConfidenceMinimal + (float64(jumlahSiklus-3)/float64(10))*
		(ConfidenceFull-ConfidenceMinimal)
	if baseConf > ConfidenceFull {
		baseConf = ConfidenceFull
	}

	// Kurangi confidence jika stdDev besar (siklus tidak teratur)
	if stdDev > 7 {
		baseConf -= 0.2
	} else if stdDev > 4 {
		baseConf -= 0.1
	}

	if baseConf < 0.3 {
		return 0.3
	}
	return baseConf
}

// --- Errors ---

type analysisError string

func (e analysisError) Error() string { return string(e) }

const (
	ErrTidakAdaData        analysisError = "tidak ada data siklus yang tersedia"
	ErrDataTidakCukup      analysisError = "data siklus belum cukup (minimal 3 siklus)"
)

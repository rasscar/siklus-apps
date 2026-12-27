package analysis

import (
	"testing"
	"time"

	"github.com/siklus/app/internal/model"
)

func buatSiklus(tanggalMulai []string) []model.CycleRecord {
	records := make([]model.CycleRecord, len(tanggalMulai))
	for i, t := range tanggalMulai {
		parsed, _ := time.Parse("2006-01-02", t)
		records[i] = model.CycleRecord{
			ID:           int64(i + 1),
			TanggalMulai: parsed,
			DurasiHaid:   5,
		}
	}
	return records
}

func TestRataRataSiklus_Normal(t *testing.T) {
	records := buatSiklus([]string{
		"2026-01-01", "2026-01-29", "2026-02-26", "2026-03-26",
	})
	engine := NewSiklusEngine(records)
	rata := engine.RataRataSiklus()
	// Rata-rata: (28+28+28)/3 = 28
	if rata < 27 || rata > 29 {
		t.Errorf("RataRataSiklus = %.2f; want ~28", rata)
	}
}

func TestSudahCukupData(t *testing.T) {
	r1 := buatSiklus([]string{"2026-01-01", "2026-01-29"})
	e1 := NewSiklusEngine(r1)
	if e1.SudahCukupData() {
		t.Error("2 siklus seharusnya belum cukup")
	}

	r2 := buatSiklus([]string{"2026-01-01", "2026-01-29", "2026-02-26", "2026-03-25"})
	e2 := NewSiklusEngine(r2)
	if !e2.SudahCukupData() {
		t.Error("4 siklus seharusnya sudah cukup")
	}
}

func TestPrediksiOvulasi(t *testing.T) {
	records := buatSiklus([]string{
		"2026-09-01", "2026-09-29", "2026-10-28", "2026-11-26",
	})
	engine := NewSiklusEngine(records)
	pred, err := engine.PrediksiOvulasi()
	if err != nil {
		t.Fatalf("PrediksiOvulasi error: %v", err)
	}
	if pred.Confidence <= 0 {
		t.Error("Confidence harus lebih dari 0")
	}
	if pred.WindowSelesai.Before(pred.WindowMulai) {
		t.Error("WindowSelesai harus setelah WindowMulai")
	}
	t.Logf("Prediksi ovulasi: %s (confidence: %.2f)", pred.TanggalOvulasi.Format("2006-01-02"), pred.Confidence)
}

func TestFaseSaatIni(t *testing.T) {
	// Simulasi hari ini = hari ke-3 (dalam menstruasi)
	today := time.Now()
	mulai := today.AddDate(0, 0, -2) // mulai 2 hari lalu = hari ke-3
	prev1 := mulai.AddDate(0, 0, -28)
	prev2 := prev1.AddDate(0, 0, -28)
	prev3 := prev2.AddDate(0, 0, -28)

	records := []model.CycleRecord{
		{TanggalMulai: prev3, DurasiHaid: 5},
		{TanggalMulai: prev2, DurasiHaid: 5},
		{TanggalMulai: prev1, DurasiHaid: 5},
		{TanggalMulai: mulai, DurasiHaid: 5},
	}
	engine := NewSiklusEngine(records)
	fase := engine.FaseSaatIni()
	if fase != model.PhaseMenstruasi {
		t.Errorf("Fase = %s; want menstruasi (hari ke-3)", fase)
	}
}

func TestHitungBMI(t *testing.T) {
	bmi := HitungBMI(55.0, 160.0)
	// BMI = 55 / (1.6^2) = 55 / 2.56 = 21.48
	if bmi < 21 || bmi > 22 {
		t.Errorf("BMI = %.2f; want ~21.48", bmi)
	}
	cat := KategoriBMI(bmi)
	if cat != "Berat Badan Normal" {
		t.Errorf("Kategori = %s; want 'Berat Badan Normal'", cat)
	}
}

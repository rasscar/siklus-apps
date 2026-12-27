// main_fix.go menggantikan helper yang bermasalah di main.go
package main

import (
	"time"

	"github.com/siklus/app/internal/analysis"
	"github.com/siklus/app/internal/model"
)

// createDemoEngineFixed membuat engine dengan data demo (versi yang benar)
func createDemoEngineFixed() *analysis.SiklusEngine {
	now := time.Now().Truncate(24 * time.Hour)
	records := []model.CycleRecord{
		{TanggalMulai: now.AddDate(0, 0, -84), DurasiHaid: 5}, // ~12 minggu lalu
		{TanggalMulai: now.AddDate(0, 0, -56), DurasiHaid: 5}, // ~8 minggu lalu
		{TanggalMulai: now.AddDate(0, 0, -28), DurasiHaid: 5}, // ~4 minggu lalu
		{TanggalMulai: now, DurasiHaid: 5},                    // hari ini (haid hari ke-1)
	}
	return analysis.NewSiklusEngine(records)
}

// Screens Fisik: UC-03 — Input Fisik, BMI, Mood & Dashboard Tren
package fisik

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/siklus/app/assets"
	"github.com/siklus/app/internal/analysis"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator interface navigasi
type AppNavigator interface {
	GoTo(screenID string)
}

// --- Screen 3A: Input Fisik, BMI & Mood ---

// FisikScreen membuat tampilan kondisi fisik, BMI, dan mood persis dengan Screen 3A
func FisikScreen(nav AppNavigator) fyne.CanvasObject {
	header := comp.TopAppHeader("SIKLUS", func() {})

	subHdr := comp.Text("PEMANTAUAN TUBUH & PIKIRAN", siklustheme.ColorTextMuted, 11, true, fyne.TextAlignLeading)
	heading := comp.Text("Kondisi Fisik & Mood", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	descTxt := comp.MultilineText(
		"Sinkronisasi ritme tubuh, pantau kebugaran, dan\ndengarkan suasana hatimu hari ini secara lembut.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading,
	)

	// Dual Telemetry Cards (Langkah & BPM)
	stepsCard := comp.Card(
		container.NewVBox(
			container.NewHBox(comp.CircleIcon(28, siklustheme.ColorSageTint, assets.IconLeafSage, 14, nil), layout.NewSpacer(), comp.Text("Target 8k", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignTrailing)),
			comp.SpacerV(10),
			comp.Text("6.420", siklustheme.ColorTextPrimary, 24, true, fyne.TextAlignLeading),
			comp.Text("langkah hari ini", siklustheme.ColorTextSecondary, 11, false, fyne.TextAlignLeading),
			comp.SpacerV(10),
			comp.ProgressBar(80, 100, siklustheme.ColorSubtle, siklustheme.ColorSageDark),
			comp.SpacerV(4),
			comp.Text("80% tercapai", siklustheme.ColorTextMuted, 10, false, fyne.TextAlignLeading),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 20, 14,
	)

	bpmCard := comp.Card(
		container.NewVBox(
			container.NewHBox(comp.CircleIcon(28, siklustheme.ColorRoseTint, assets.IconHeartActive, 14, nil), layout.NewSpacer(), comp.Text("Sensor Stabil", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignTrailing)),
			comp.SpacerV(10),
			comp.Text("74 bpm", siklustheme.ColorTextPrimary, 24, true, fyne.TextAlignLeading),
			comp.Text("denyut istirahat", siklustheme.ColorTextSecondary, 11, false, fyne.TextAlignLeading),
			comp.SpacerV(10),
			comp.ProgressBar(28, 100, siklustheme.ColorSubtle, siklustheme.ColorRose),
			comp.SpacerV(4),
			comp.Text("28/100 • Tenang", siklustheme.ColorTextMuted, 10, false, fyne.TextAlignLeading),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 20, 14,
	)

	telemetryGrid := container.NewGridWithColumns(2, stepsCard, bpmCard)

	// --- BMI Card ---
	beratEntry, beratField := comp.RoundedTextInput("Berat Badan (kg)", "52.5")
	beratEntry.SetText("52.5")
	tinggiEntry, tinggiField := comp.RoundedTextInput("Tinggi Badan (cm)", "160")
	tinggiEntry.SetText("160")

	bmiScoreTxt := comp.Text("BMI 20.5", siklustheme.ColorTextPrimary, 20, true, fyne.TextAlignTrailing)
	bmiCatTxt := comp.Text("Rentang Sehat & Seimbang", siklustheme.ColorSageDark, 12, true, fyne.TextAlignLeading)

	updateBMI := func() {
		b, err1 := strconv.ParseFloat(beratEntry.Text, 64)
		t, err2 := strconv.ParseFloat(tinggiEntry.Text, 64)
		if err1 == nil && err2 == nil && t > 0 {
			bmi := analysis.HitungBMI(b, t)
			bmiScoreTxt.Text = fmt.Sprintf("BMI %.1f", bmi)
			bmiScoreTxt.Refresh()
			bmiCatTxt.Text = analysis.KategoriBMI(bmi)
			bmiCatTxt.Refresh()
		}
	}
	beratEntry.OnChanged = func(string) { updateBMI() }
	tinggiEntry.OnChanged = func(string) { updateBMI() }

	bmiPillBg := canvas.NewRectangle(siklustheme.ColorSageTint)
	bmiPillBg.CornerRadius = 14
	bmiBadgeRow := container.NewStack(bmiPillBg, comp.Pad(10, 10, 12, 12,
		container.NewHBox(comp.SvgIcon(assets.IconLeafSage, 15), comp.SpacerH(8), bmiCatTxt),
	))

	bmiCard := comp.Card(
		container.NewVBox(
			comp.Text("Indeks Massa Tubuh (BMI)", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
			comp.SpacerV(2),
			comp.Text("Hitung kebutuhan nutrisi & kebugaranmu.", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
			comp.SpacerV(14),
			container.NewGridWithColumns(2, beratField, tinggiField),
			comp.SpacerV(14),
			container.NewHBox(
				comp.Text("Skor BMI Saat Ini", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
				layout.NewSpacer(),
				bmiScoreTxt,
			),
			comp.SpacerV(10),
			bmiBadgeRow,
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18,
	)

	// --- Mood & Faktor Card ---
	activeMood := "Tenang"
	moodGrid := container.NewGridWithColumns(3)
	var rebuildMood func()
	rebuildMood = func() {
		moodGrid.Objects = nil
		for _, m := range []string{"Senang", "Tenang", "Cemas"} {
			m := m
			moodGrid.Add(comp.Chip(m, activeMood == m, func() {
				activeMood = m
				rebuildMood()
			}))
		}
		moodGrid.Refresh()
	}
	rebuildMood()

	factors := []string{"Cukup Tidur", "Banyak Minum", "Pekerjaan Padat", "Kram Ringan"}
	factorSel := map[string]bool{"Cukup Tidur": true, "Banyak Minum": true}
	factorGrid := container.NewGridWithColumns(2)
	var rebuildFactors func()
	rebuildFactors = func() {
		factorGrid.Objects = nil
		for _, f := range factors {
			f := f
			factorGrid.Add(comp.Chip(f, factorSel[f], func() {
				factorSel[f] = !factorSel[f]
				rebuildFactors()
			}))
		}
		factorGrid.Refresh()
	}
	rebuildFactors()

	moodCard := comp.Card(
		container.NewVBox(
			comp.Text("Bagaimana suasana hatimu hari ini?", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
			comp.SpacerV(12),
			moodGrid,
			comp.SpacerV(16),
			comp.Text("Faktor pemicu atau catatan tubuh:", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
			comp.SpacerV(8),
			factorGrid,
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18,
	)

	saveBtn := comp.PillButtonLeading("Simpan Kondisi Fisik", siklustheme.ColorSageDark, assets.IconCheck, func() {
		nav.GoTo("3B")
	})

	trenLink := comp.TextLink("Lihat Grafik Tren Kebugaran Mingguan ->", siklustheme.ColorTextSecondary, 13, true, func() {
		nav.GoTo("3B")
	})

	body := container.NewVScroll(comp.Pad(14, 20, 20, 20, container.NewVBox(
		subHdr,
		comp.SpacerV(4),
		heading,
		comp.SpacerV(4),
		descTxt,
		comp.SpacerV(18),
		telemetryGrid,
		comp.SpacerV(18),
		bmiCard,
		comp.SpacerV(18),
		moodCard,
		comp.SpacerV(20),
		saveBtn,
		comp.SpacerV(10),
		container.NewCenter(trenLink),
	)))

	return container.NewBorder(header, nil, nil, nil, body)
}

// --- Screen 3B: Dashboard Resume Tren Stres & Mood ---

// TrenScreen membuat dashboard tren mood dan kebugaran
func TrenScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("3A")
	})

	heading := comp.Text("Tren Kesehatan", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)

	activeFilter := "7 Hari"
	filterRow := container.NewHBox()
	var rebuildFilter func()
	rebuildFilter = func() {
		filterRow.Objects = nil
		for _, f := range []string{"7 Hari", "30 Hari"} {
			f := f
			filterRow.Add(comp.Chip(f, activeFilter == f, func() {
				activeFilter = f
				rebuildFilter()
			}))
			filterRow.Add(comp.SpacerH(8))
		}
		filterRow.Refresh()
	}
	rebuildFilter()

	// Mood bar chart dengan canvas rectangles berwarna
	days := []string{"Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"}
	heights := []float32{48, 68, 36, 72, 86, 56, 76}
	var barCols []fyne.CanvasObject
	for i, d := range days {
		h := heights[i]
		clr := siklustheme.ColorRose
		if h >= 70 {
			clr = siklustheme.ColorSage
		}
		bar := canvas.NewRectangle(clr)
		bar.CornerRadius = 6
		bar.SetMinSize(fyne.NewSize(18, h))

		col := container.NewVBox(
			layout.NewSpacer(),
			container.NewCenter(bar),
			comp.SpacerV(6),
			container.NewCenter(comp.Text(d, siklustheme.ColorTextMuted, 11, false, fyne.TextAlignCenter)),
		)
		barCols = append(barCols, col)
	}
	chartCard := comp.Card(
		container.NewVBox(
			comp.Text("Dinamika Mood & Ketenangan", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.Text("Skor stabilitas mingguan rata-rata 4.1 / 5.0", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
			comp.SpacerV(16),
			container.NewGridWithColumns(7, barCols...),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18,
	)

	// BMI History
	bmiRows := container.NewVBox(
		bmiRow("26 Nov", "52.5 kg", "20.5", "Normal"),
		comp.SpacerV(10),
		bmiRow("19 Nov", "52.8 kg", "20.6", "Normal"),
		comp.SpacerV(10),
		bmiRow("12 Nov", "53.0 kg", "20.7", "Normal"),
	)
	bmiCard := comp.Card(
		container.NewVBox(
			comp.Text("Riwayat BMI", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
			comp.SpacerV(12),
			bmiRows,
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18,
	)

	eksporBtn := comp.PillButton("Ekspor Laporan Medis", siklustheme.ColorRose, assets.IconForward, func() {
		nav.GoTo("6A")
	})

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heading,
		comp.SpacerV(12),
		filterRow,
		comp.SpacerV(18),
		chartCard,
		comp.SpacerV(18),
		bmiCard,
		comp.SpacerV(22),
		eksporBtn,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

func bmiRow(tgl, berat, bmi, status string) fyne.CanvasObject {
	return container.NewHBox(
		comp.Text(tgl, siklustheme.ColorTextMuted, 12, false, fyne.TextAlignLeading),
		layout.NewSpacer(),
		comp.Text(berat, siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading),
		comp.SpacerH(12),
		comp.Text("BMI "+bmi, siklustheme.ColorTextPrimary, 13, true, fyne.TextAlignLeading),
		comp.SpacerH(10),
		comp.Badge(status, siklustheme.ColorSageTint, siklustheme.ColorSageDark, false),
	)
}

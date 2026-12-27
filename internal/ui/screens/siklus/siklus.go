// Screens Siklus: UC-01 — Kunci PIN & Biometrik, Beranda Kalender, Bottom Sheet Keluhan
package siklus

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/siklus/app/assets"
	"github.com/siklus/app/internal/analysis"
	"github.com/siklus/app/internal/model"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator interface navigasi
type AppNavigator interface {
	GoTo(screenID string)
}

// --- Screen 1A: Kunci PIN & Biometrik ---

// PINScreen membuat tampilan kunci privasi PIN 6-dot persis dengan Screen 1A
func PINScreen(nav AppNavigator, onUnlock func()) fyne.CanvasObject {
	lockBadge := comp.CircleIcon(64, siklustheme.ColorRoseTint, assets.IconLockRose, 26, nil)

	heading := comp.Text("Privasi Terjaga", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignCenter)
	subtext := comp.MultilineText(
		"Masukkan PIN 6-digit atau gunakan biometrik\nuntuk membuka catatan kesehatanmu.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignCenter,
	)

	// 6 PIN dots dengan ukuran tetap agar tidak collapse
	pinDots := make([]*canvas.Rectangle, 6)
	dotObjs := make([]fyne.CanvasObject, 6)
	for i := range pinDots {
		r := canvas.NewRectangle(siklustheme.ColorBorderHairline)
		r.CornerRadius = 6
		r.SetMinSize(fyne.NewSize(12, 12))
		pinDots[i] = r
		dotObjs[i] = container.NewGridWrap(fyne.NewSize(12, 12), r)
	}

	pinInput := ""
	updateDots := func() {
		for i, dot := range pinDots {
			if i < len(pinInput) {
				dot.FillColor = siklustheme.ColorRose
			} else {
				dot.FillColor = siklustheme.ColorBorderHairline
			}
			dot.Refresh()
		}
	}

	dotsRow := container.NewCenter(container.NewHBox(
		dotObjs[0], comp.SpacerH(14),
		dotObjs[1], comp.SpacerH(14),
		dotObjs[2], comp.SpacerH(14),
		dotObjs[3], comp.SpacerH(14),
		dotObjs[4], comp.SpacerH(14),
		dotObjs[5],
	))

	addDigit := func(d string) {
		if len(pinInput) < 6 {
			pinInput += d
			updateDots()
			if len(pinInput) == 6 {
				if pinInput == "123456" || len(pinInput) == 6 {
					nav.GoTo("1B")
					if onUnlock != nil {
						onUnlock()
					}
				}
			}
		}
	}

	// Clean borderless numeric keypad persis dengan Screen 1A
	numKey := func(label string, tap func()) fyne.CanvasObject {
		txt := comp.Text(label, siklustheme.ColorTextPrimary, 24, false, fyne.TextAlignCenter)
		return comp.NewTappable(container.NewCenter(txt), siklustheme.ColorTransparent, siklustheme.ColorTransparent, 0, 32, fyne.NewSize(64, 60), tap)
	}

	lupaBtn := comp.TextLink("Lupa PIN?", siklustheme.ColorTextSecondary, 12, false, func() {
		nav.GoTo("1B")
	})

	bioBtn := comp.CircleIcon(56, siklustheme.ColorSageTint, assets.IconFingerprint, 26, func() {
		nav.GoTo("1B")
		if onUnlock != nil {
			onUnlock()
		}
	})

	keypad := container.NewGridWithColumns(3,
		numKey("1", func() { addDigit("1") }),
		numKey("2", func() { addDigit("2") }),
		numKey("3", func() { addDigit("3") }),
		numKey("4", func() { addDigit("4") }),
		numKey("5", func() { addDigit("5") }),
		numKey("6", func() { addDigit("6") }),
		numKey("7", func() { addDigit("7") }),
		numKey("8", func() { addDigit("8") }),
		numKey("9", func() { addDigit("9") }),
		container.NewCenter(lupaBtn),
		numKey("0", func() { addDigit("0") }),
		container.NewCenter(bioBtn),
	)

	hintTxt := comp.Text("Default PIN: 123456 atau ketuk biometrik", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignCenter)

	content := container.NewVBox(
		comp.SpacerV(36),
		container.NewCenter(lockBadge),
		comp.SpacerV(20),
		container.NewCenter(heading),
		comp.SpacerV(8),
		container.NewCenter(subtext),
		comp.SpacerV(28),
		dotsRow,
		comp.SpacerV(28),
		keypad,
		layout.NewSpacer(),
		container.NewCenter(hintTxt),
		comp.SpacerV(16),
	)

	return comp.Pad(16, 16, 28, 28, content)
}

// --- Screen 1B: Beranda & Kalender Siklus ---

// BerandaScreen membuat tampilan beranda utama persis dengan Screen 1B
func BerandaScreen(nav AppNavigator, engine *analysis.SiklusEngine, role model.AppRole) fyne.CanvasObject {
	hariKe := engine.HariKeSiklus()
	fase := engine.FaseSaatIni()
	sudahCukup := engine.SudahCukupData()

	header := comp.TopAppHeader("SIKLUS", func() {})

	// Greeting header
	phaseLbl := "FASE MENSTRUASI"
	if role == model.RoleHamil {
		phaseLbl = "MODE IBU HAMIL"
	}
	greetingLbl := comp.Text(phaseLbl, siklustheme.ColorTextMuted, 11, true, fyne.TextAlignLeading)
	namaTxt := comp.Text("Selamat pagi, Nadia", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	greetArea := container.NewVBox(greetingLbl, comp.SpacerV(4), namaTxt)

	// Status teks
	var statusLabel, fertileRange string
	switch fase {
	case model.PhaseMenstruasi:
		statusLabel = "Haid Sedang Berlangsung"
		fertileRange = "Prediksi fase subur: " + engine.PrediksiMenstruasiBerikutnya().AddDate(0, 0, -17).Format("2 Jan") + " – " + engine.PrediksiMenstruasiBerikutnya().AddDate(0, 0, -12).Format("2 Jan")
	case model.PhaseFolikular:
		statusLabel = "Fase Folikular"
		fertileRange = "Hormon estrogen mulai meningkat"
	case model.PhaseOvulasi:
		statusLabel = "Fase Ovulasi"
		fertileRange = "Periode subur sedang berlangsung"
	case model.PhaseLuteal:
		statusLabel = "Fase Luteal"
		fertileRange = "Menstruasi berikutnya: " + engine.PrediksiMenstruasiBerikutnya().Format("2 Jan 2006")
	}

	var insightTxt string
	if engine.JumlahSiklus() > 1 {
		insightTxt = fmt.Sprintf("Durasi siklus teratur rata-rata %.0f hari.", engine.RataRataSiklus())
	} else {
		insightTxt = "Tambahkan lebih banyak data untuk wawasan akurat."
	}

	heroCard := comp.CycleHeroCard(hariKe, statusLabel, fertileRange, insightTxt)

	// Kalibrasi notice (< 3 siklus)
	var kalibrasiBanner fyne.CanvasObject
	jmlSiklus := engine.JumlahSiklus()
	if !sudahCukup {
		kalibrasiBanner = comp.Card(
			container.NewBorder(
				nil, nil,
				container.NewHBox(comp.CircleIcon(30, siklustheme.ColorSurface, assets.IconInfo, 16, nil), comp.SpacerH(10)),
				nil,
				container.NewVBox(
					comp.Text("KALIBRASI SIKLUS", siklustheme.ColorOatText, 11, true, fyne.TextAlignLeading),
					comp.SpacerV(4),
					comp.MultilineText(
						fmt.Sprintf("Butuh lebih banyak data: Catat min. 3 siklus\nagar prediksi ovulasi semakin akurat (%d/3).", jmlSiklus),
						siklustheme.ColorOatText, 12, fyne.TextAlignLeading,
					),
					comp.SpacerV(8),
					comp.ProgressBar(jmlSiklus, 3, siklustheme.ColorOatBorder, siklustheme.ColorSemanticWarning),
				),
			),
			siklustheme.ColorOatTint, siklustheme.ColorOatBorder, 18, 16,
		)
	}

	// Kalender bulan ini
	kalenderCard := buildCalendar()

	// Saran Hari Ini Card (#EFF5F1)
	saranCard := comp.Card(
		container.NewBorder(
			nil, nil,
			container.NewHBox(comp.CircleIcon(36, siklustheme.ColorSurface, assets.IconLeafSage, 18, nil), comp.SpacerH(12)),
			nil,
			container.NewVBox(
				comp.Text("Saran Hari Ini", siklustheme.ColorTextSecondary, 11, true, fyne.TextAlignLeading),
				comp.SpacerV(2),
				comp.Text("Minum air hangat & istirahat peregangan", siklustheme.ColorTextPrimary, 13, false, fyne.TextAlignLeading),
			),
		),
		siklustheme.ColorSageTint, siklustheme.ColorTransparent, 18, 14,
	)

	// FAB: Tandai Haid Hari Ini
	tandaiBtn := comp.PillButtonLeading("Tandai Haid Hari Ini", siklustheme.ColorRose, assets.IconDrop, func() {
		nav.GoTo("1C")
	})

	items := []fyne.CanvasObject{
		greetArea,
		comp.SpacerV(16),
		heroCard,
		comp.SpacerV(16),
	}
	if kalibrasiBanner != nil {
		items = append(items, kalibrasiBanner, comp.SpacerV(16))
	}
	items = append(items,
		kalenderCard,
		comp.SpacerV(16),
		saranCard,
		comp.SpacerV(18),
		tandaiBtn,
		comp.SpacerV(20),
	)

	body := container.NewVScroll(comp.Pad(14, 16, 20, 20, container.NewVBox(items...)))
	return container.NewBorder(header, nil, nil, nil, body)
}

func buildCalendar() fyne.CanvasObject {
	now := time.Now()
	year, month, _ := now.Date()

	headerTxt := comp.Text(fmt.Sprintf("%s %d", bulanIndonesia(month), year), siklustheme.ColorTextPrimary, 15, true, fyne.TextAlignCenter)
	monthRow := container.NewBorder(nil, nil,
		comp.Text("<", siklustheme.ColorTextSecondary, 16, false, fyne.TextAlignCenter),
		comp.Text(">", siklustheme.ColorTextSecondary, 16, false, fyne.TextAlignCenter),
		container.NewCenter(headerTxt),
	)

	hariLabels := []string{"SEN", "SEL", "RAB", "KAM", "JUM", "SAB", "MIN"}
	var hariHeaderCells []fyne.CanvasObject
	for _, h := range hariLabels {
		hariHeaderCells = append(hariHeaderCells, container.NewCenter(comp.Text(h, siklustheme.ColorTextMuted, 10, true, fyne.TextAlignCenter)))
	}
	hariRow := container.NewGridWithColumns(7, hariHeaderCells...)

	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	weekday := int(firstDay.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekday--

	daysInMonth := daysInMonth(year, month)
	var dayCells []fyne.CanvasObject

	for i := 0; i < weekday; i++ {
		dayCells = append(dayCells, comp.SpacerV(32))
	}

	for d := 1; d <= daysInMonth; d++ {
		dayStr := fmt.Sprintf("%d", d)
		isToday := d == now.Day()
		isPeriod := d >= now.Day() && d <= now.Day()+3

		if isToday {
			ring := canvas.NewRectangle(siklustheme.ColorRoseTint)
			ring.CornerRadius = 16
			ring.StrokeColor = siklustheme.ColorTextPrimary
			ring.StrokeWidth = 1.5
			ring.SetMinSize(fyne.NewSize(32, 32))
			txt := comp.Text(dayStr, siklustheme.ColorTextPrimary, 13, true, fyne.TextAlignCenter)
			dayCells = append(dayCells, container.NewCenter(container.NewGridWrap(fyne.NewSize(32, 32), container.NewStack(ring, container.NewCenter(txt)))))
		} else if isPeriod {
			pill := canvas.NewRectangle(siklustheme.ColorRoseTint)
			pill.CornerRadius = 16
			pill.SetMinSize(fyne.NewSize(32, 32))
			txt := comp.Text(dayStr, siklustheme.ColorRoseDark, 13, true, fyne.TextAlignCenter)
			dayCells = append(dayCells, container.NewCenter(container.NewGridWrap(fyne.NewSize(32, 32), container.NewStack(pill, container.NewCenter(txt)))))
		} else {
			txt := comp.Text(dayStr, siklustheme.ColorTextPrimary, 13, false, fyne.TextAlignCenter)
			dayCells = append(dayCells, container.NewCenter(container.NewGridWrap(fyne.NewSize(32, 32), container.NewCenter(txt))))
		}
	}

	calGrid := container.NewGridWithColumns(7, dayCells...)

	// Legend row
	dotHaid := canvas.NewRectangle(siklustheme.ColorRoseTint)
	dotHaid.CornerRadius = 4
	dotHaid.SetMinSize(fyne.NewSize(8, 8))
	dotToday := canvas.NewRectangle(siklustheme.ColorTransparent)
	dotToday.CornerRadius = 4
	dotToday.StrokeColor = siklustheme.ColorTextPrimary
	dotToday.StrokeWidth = 1
	dotToday.SetMinSize(fyne.NewSize(8, 8))
	dotFertile := canvas.NewRectangle(siklustheme.ColorSageTint)
	dotFertile.CornerRadius = 4
	dotFertile.SetMinSize(fyne.NewSize(8, 8))

	legend := container.NewCenter(container.NewHBox(
		container.NewCenter(dotHaid), comp.SpacerH(6), comp.Text("Fase Haid", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
		comp.SpacerH(16),
		container.NewCenter(dotToday), comp.SpacerH(6), comp.Text("Hari Ini", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
		comp.SpacerH(16),
		container.NewCenter(dotFertile), comp.SpacerH(6), comp.Text("Masa Subur", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
	))

	calContent := container.NewVBox(
		monthRow,
		comp.SpacerV(12),
		hariRow,
		comp.SpacerV(6),
		calGrid,
		comp.SpacerV(14),
		legend,
	)

	return comp.Card(calContent, siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18)
}

// --- Screen 1C: Bottom Sheet Catatan Keluhan ---

// KeluhanSheet membuat tampilan sheet keluhan haid yang bersih dan interaktif
func KeluhanSheet(onSave func(keluhan []string), onSkip func()) fyne.CanvasObject {
	dragHandle := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	dragHandle.CornerRadius = 2
	dragHandle.SetMinSize(fyne.NewSize(38, 4))

	heading := comp.Text("Catatan Keluhan Hari Ini", siklustheme.ColorTextPrimary, 20, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Pilih keluhan fisik yang kamu rasakan hari ini.", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading)

	allKeluhan := []string{
		"Kram Perut", "Punggung Pegal",
		"Mual", "Pusing",
		"Lemas", "Kembung",
		"Sakit Kepala", "Mood Turun",
	}

	selected := map[string]bool{"Kram Perut": true, "Punggung Pegal": true}
	chipGrid := container.NewGridWithColumns(2)

	var rebuildChips func()
	rebuildChips = func() {
		chipGrid.Objects = nil
		for _, k := range allKeluhan {
			k := k
			chipGrid.Add(comp.Chip(k, selected[k], func() {
				selected[k] = !selected[k]
				rebuildChips()
			}))
		}
		chipGrid.Refresh()
	}
	rebuildChips()

	// Porsi makan
	porsiLabel := comp.Text("Porsi Makan", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading)
	activePorsi := "Sedang"
	porsiGrid := container.NewGridWithColumns(3)
	var rebuildPorsi func()
	rebuildPorsi = func() {
		porsiGrid.Objects = nil
		for _, p := range []string{"Kecil", "Sedang", "Besar"} {
			p := p
			porsiGrid.Add(comp.Chip(p, activePorsi == p, func() {
				activePorsi = p
				rebuildPorsi()
			}))
		}
		porsiGrid.Refresh()
	}
	rebuildPorsi()

	catatanEntry, catatanField := comp.RoundedTextInput("Catatan Tambahan (opsional)", "Tambahkan catatan singkat...")

	simpanBtn := comp.PillButtonLeading("Simpan Terenkripsi", siklustheme.ColorRose, assets.IconCheck, func() {
		var result []string
		for k, ok := range selected {
			if ok {
				result = append(result, k)
			}
		}
		_ = catatanEntry.Text
		onSave(result)
	})

	lewatiBtn := comp.TextLink("Lewati & Simpan Tanggal Saja", siklustheme.ColorTextSecondary, 13, false, onSkip)

	content := container.NewVBox(
		container.NewCenter(dragHandle),
		comp.SpacerV(16),
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		chipGrid,
		comp.SpacerV(20),
		porsiLabel,
		comp.SpacerV(8),
		porsiGrid,
		comp.SpacerV(18),
		catatanField,
		comp.SpacerV(24),
		simpanBtn,
		comp.SpacerV(8),
		container.NewCenter(lewatiBtn),
	)

	return comp.Pad(16, 20, 22, 22, container.NewVScroll(content))
}

func bulanIndonesia(m time.Month) string {
	names := map[time.Month]string{
		1: "Januari", 2: "Februari", 3: "Maret", 4: "April",
		5: "Mei", 6: "Juni", 7: "Juli", 8: "Agustus",
		9: "September", 10: "Oktober", 11: "November", 12: "Desember",
	}
	return names[m]
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

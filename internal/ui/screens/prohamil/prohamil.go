// Screens Prohamil: UC-04 — Program Kehamilan & Prediksi Ovulasi
package prohamil

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/siklus/app/assets"
	"github.com/siklus/app/internal/analysis"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator interface navigasi
type AppNavigator interface {
	GoTo(screenID string)
}

// --- Screen 4A: State Belum Layak (<3 siklus) ---

// BelumLayakScreen menampilkan state edukasi saat data siklus kurang dari 3
func BelumLayakScreen(nav AppNavigator, jumlahSiklus int) fyne.CanvasObject {
	header := comp.TopAppHeader("SIKLUS & FERTILITAS", func() {})

	tunasBadge := comp.CircleIcon(76, siklustheme.ColorSageTint, assets.IconLeafSage, 38, nil)

	heading := comp.MultilineText("Program Kehamilan\nBelum Tersedia", siklustheme.ColorTextPrimary, 22, fyne.TextAlignCenter)
	subTxt := comp.MultilineText(
		fmt.Sprintf("Butuh minimal 3 siklus untuk prediksi ovulasi\nyang akurat. Saat ini tercatat %d/3 siklus.", jumlahSiklus),
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignCenter,
	)

	alasanCard := comp.Card(
		comp.MultilineText(
			"Setiap siklus memberi data ritme unik yang membantu\nAI lokal mempelajari pola ovulasi personal Anda.\nMinimal 3 siklus = prediksi yang dapat dipercaya.",
			siklustheme.ColorSageDark, 12, fyne.TextAlignLeading,
		),
		siklustheme.ColorSageTint, siklustheme.ColorTransparent, 18, 16,
	)

	progLabel := comp.Text(fmt.Sprintf("Kalibrasi data: %d dari 3 siklus", jumlahSiklus), siklustheme.ColorTextSecondary, 12, true, fyne.TextAlignLeading)
	progBar := comp.ProgressBar(jumlahSiklus, 3, siklustheme.ColorSubtle, siklustheme.ColorSage)

	catatBtn := comp.PillButton("Catat Siklus Sekarang", siklustheme.ColorSageDark, assets.IconForward, func() {
		nav.GoTo("1B")
	})

	demoBtn := comp.TextLink("Pratinjau Mode Prohamil ->", siklustheme.ColorRoseDark, 12, true, func() {
		nav.GoTo("4B")
	})

	body := container.NewVScroll(comp.Pad(24, 20, 24, 24, container.NewVBox(
		comp.SpacerV(12),
		container.NewCenter(tunasBadge),
		comp.SpacerV(20),
		container.NewCenter(heading),
		comp.SpacerV(8),
		container.NewCenter(subTxt),
		comp.SpacerV(24),
		alasanCard,
		comp.SpacerV(20),
		progLabel,
		comp.SpacerV(8),
		progBar,
		comp.SpacerV(28),
		catatBtn,
		comp.SpacerV(10),
		container.NewCenter(demoBtn),
	)))

	return container.NewBorder(header, nil, nil, nil, body)
}

// --- Screen 4B: Pengenalan Program Kehamilan ---

// PengenalanProhamilScreen menampilkan manfaat program kehamilan
func PengenalanProhamilScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("1B")
	})

	heroCard := comp.Card(
		container.NewVBox(
			container.NewCenter(comp.CircleIcon(56, siklustheme.ColorSurface, assets.IconLeafSage, 28, nil)),
			comp.SpacerV(12),
			container.NewCenter(comp.Text("Program Kehamilan", siklustheme.ColorSageDark, 22, true, fyne.TextAlignCenter)),
			comp.SpacerV(4),
			container.NewCenter(comp.MultilineText("Rencana personal berbasis Edge AI lokal,\n100% privat di perangkat Anda.", siklustheme.ColorSageDark, 13, fyne.TextAlignCenter)),
		),
		siklustheme.ColorSageTint, siklustheme.ColorTransparent, 24, 22,
	)

	manfaats := []struct {
		Judul string
		Desc  string
	}{
		{"Prediksi Peak Time Presisi", "AI lokal menghitung jendela subur spesifik dari data siklus Anda."},
		{"Rekomendasi Nutrisi & Suplemen", "Jadwal asam folat, vitamin D, dan suplemen sesuai fase."},
		{"100% Privat & Offline", "Semua komputasi dilakukan di perangkat Anda, zero upload."},
		{"Laporan Klinis untuk Dokter", "Ekspor laporan terenkripsi untuk konsultasi tenaga kesehatan."},
	}

	var cards []fyne.CanvasObject
	for _, m := range manfaats {
		c := comp.Card(
			container.NewVBox(
				comp.Text(m.Judul, siklustheme.ColorTextPrimary, 14, true, fyne.TextAlignLeading),
				comp.SpacerV(3),
				comp.Text(m.Desc, siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
			),
			siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 18, 14,
		)
		cards = append(cards, c, comp.SpacerV(10))
	}

	mulaiBtn := comp.PillButton("Mulai Program Kehamilan", siklustheme.ColorSageDark, assets.IconForward, func() {
		nav.GoTo("4C")
	})

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heroCard,
		comp.SpacerV(20),
		comp.Text("Yang Akan Anda Dapatkan", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading),
		comp.SpacerV(10),
		container.NewVBox(cards...),
		comp.SpacerV(14),
		mulaiBtn,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

// --- Screen 4C: Form Inisialisasi Nutrisi & Suplemen ---

// InisialisasiScreen membuat form setup awal program kehamilan
func InisialisasiScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("4B")
	})

	heading := comp.Text("Inisialisasi Program", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Atur suplemen dan preferensi nutrisi harian Anda.", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading)

	suplemenList := []string{
		"Asam Folat 400 mcg (Pagi 07:30)",
		"Vitamin D3 1000 IU (Siang 12:00)",
		"Omega-3 DHA 200 mg (Malam 20:00)",
		"Zat Besi 30 mg (Pagi 08:00)",
	}
	var checks []fyne.CanvasObject
	for i, s := range suplemenList {
		c := widget.NewCheck(s, func(bool) {})
		c.Checked = i == 0
		checks = append(checks, c)
	}
	supCard := comp.Card(container.NewVBox(checks...), siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 20, 14)

	kaloriEntry, kaloriField := comp.RoundedTextInput("Target Kalori (kkal)", "1800")
	kaloriEntry.SetText("1800")
	protEntry, protField := comp.RoundedTextInput("Target Protein (g)", "60")
	protEntry.SetText("60")

	aiNotice := comp.Card(
		container.NewHBox(
			container.NewCenter(comp.SvgIcon(assets.IconSparkle, 18)),
			comp.SpacerH(10),
			comp.MultilineText("Edge AI Lokal menyiapkan prediksi ovulasi\nberbasis regresi data siklus secara offline.", siklustheme.ColorLavenderDark, 12, fyne.TextAlignLeading),
		),
		siklustheme.ColorLavenderTint, siklustheme.ColorTransparent, 18, 14,
	)

	aktivasiBtn := comp.PillButton("Aktifkan & Analisis Program", siklustheme.ColorSageDark, assets.IconForward, func() {
		nav.GoTo("4D")
	})

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		comp.Text("Suplemen Harian", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading),
		comp.SpacerV(8),
		supCard,
		comp.SpacerV(18),
		container.NewGridWithColumns(2, kaloriField, protField),
		comp.SpacerV(18),
		aiNotice,
		comp.SpacerV(22),
		aktivasiBtn,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

// --- Screen 4D: Dashboard Program Kehamilan ---

// DashboardProhamilScreen menampilkan dashboard ruang pendampingan konsepsi persis dengan Screen 4D
func DashboardProhamilScreen(nav AppNavigator, engine *analysis.SiklusEngine) fyne.CanvasObject {
	header := comp.TopAppHeader("SIKLUS & FERTILITAS", func() {})

	heading := comp.Text("Ruang Pendampingan Konsepsi", siklustheme.ColorTextPrimary, 21, true, fyne.TextAlignLeading)
	subTxt := comp.MultilineText("Ritme tubuh dan nutrisi terarah untuk menyambut\nkehadiran buah hati.", siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading)

	// Peak Time Hero Card
	peakRange := "4 – 6 Desember 2026"
	if pred, err := engine.PrediksiOvulasi(); err == nil {
		peakRange = fmt.Sprintf("%s – %s", pred.WindowMulai.Format("2 Jan"), pred.WindowSelesai.Format("2 Jan 2006"))
	}

	// 7-day fertile strip
	stripDays := []struct {
		Hari string
		Tgl  string
		Peak bool
	}{
		{"Sen", "1", false}, {"Sel", "2", false}, {"Rab", "3", false},
		{"Kam", "4", true}, {"Jum", "5", true}, {"Sab", "6", true}, {"Min", "7", false},
	}
	var stripCols []fyne.CanvasObject
	for _, d := range stripDays {
		bg := siklustheme.ColorSubtle
		txtClr := siklustheme.ColorTextPrimary
		if d.Peak {
			bg = siklustheme.ColorSageTint
			txtClr = siklustheme.ColorSageDark
		}
		pill := comp.Card(
			container.NewVBox(
				container.NewCenter(comp.Text(d.Hari, siklustheme.ColorTextMuted, 10, false, fyne.TextAlignCenter)),
				comp.SpacerV(4),
				container.NewCenter(comp.Text(d.Tgl, txtClr, 14, true, fyne.TextAlignCenter)),
			),
			bg, siklustheme.ColorTransparent, 14, 6,
		)
		stripCols = append(stripCols, pill)
	}

	peakCard := comp.Card(
		container.NewVBox(
			container.NewHBox(comp.Badge("REKOMENDASI PEAK TIME BERDASARKAN EDGE AI", siklustheme.ColorRoseTint, siklustheme.ColorRoseDark, false), layout.NewSpacer()),
			comp.SpacerV(12),
			comp.Text("PELUANG OVULASI PUNCAK", siklustheme.ColorTextMuted, 10, true, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.Text(peakRange, siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.MultilineText("Peluang konsepsi tertinggi teridentifikasi dari\nriwayat siklus & panjang fase lutealmu.", siklustheme.ColorTextSecondary, 12, fyne.TextAlignLeading),
			comp.SpacerV(14),
			container.NewGridWithColumns(7, stripCols...),
			comp.SpacerV(12),
			comp.Text("Dihitung privat di ponsel (Akurasi 94%)", siklustheme.ColorSageDark, 11, true, fyne.TextAlignLeading),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18,
	)

	// Anjuran Nutrisi & Suplemen Hari Ini
	supItems := []struct {
		Judul string
		Jam   string
		Sub   string
		Done  bool
	}{
		{"Pagi: Asam Folat 400 mcg", "07.30 WIB", "Mendukung pembelahan sel awal.", true},
		{"Siang: Menu Kaya Protein & Vit. D", "Belum dicatat", "Saran: Telur rebus, bayam, alpukat.", false},
		{"Malam: Istirahat Optimal 8 Jam", "Matikan Layar 22.00", "Mendukung melatonin & kualitas sel telur.", false},
	}
	var supCards []fyne.CanvasObject
	for _, s := range supItems {
		chk := widget.NewCheck(s.Judul, func(bool) {})
		chk.Checked = s.Done
		row := container.NewBorder(nil, nil, nil, comp.Badge(s.Jam, siklustheme.ColorSubtle, siklustheme.ColorTextSecondary, false), chk)
		supCards = append(supCards,
			comp.Card(
				container.NewVBox(row, comp.SpacerV(4), comp.Text(s.Sub, siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading)),
				siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 18, 12,
			),
			comp.SpacerV(10),
		)
	}

	// Konfirmasi Hamil Card
	hamilCard := comp.Card(
		container.NewVBox(
			comp.Text("Sudah melihat dua garis di testpack?", siklustheme.ColorTextPrimary, 15, true, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.MultilineText("Ketuk untuk mengalihkan aplikasi ke Mode Ibu\nHamil secara lembut.", siklustheme.ColorTextSecondary, 12, fyne.TextAlignLeading),
			comp.SpacerV(14),
			comp.OutlinePillButton("Konfirmasi Saya Hamil", siklustheme.ColorSage, siklustheme.ColorSageDark, func() {
				nav.GoTo("4E")
			}),
		),
		siklustheme.ColorSageTint, siklustheme.ColorSage, 22, 16,
	)

	eksporLink := comp.TextLink("Ekspor Laporan Program Kehamilan ->", siklustheme.ColorTextSecondary, 12, true, func() {
		nav.GoTo("6A")
	})

	body := container.NewVScroll(comp.Pad(14, 20, 20, 20, container.NewVBox(
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(16),
		peakCard,
		comp.SpacerV(20),
		comp.Text("Anjuran Nutrisi & Suplemen Hari Ini", siklustheme.ColorTextPrimary, 15, true, fyne.TextAlignLeading),
		comp.SpacerV(10),
		container.NewVBox(supCards...),
		comp.SpacerV(12),
		hamilCard,
		comp.SpacerV(12),
		container.NewCenter(eksporLink),
	)))

	return container.NewBorder(header, nil, nil, nil, body)
}

// --- Screen 4E: Selebrasi Babak Baru (Mode Ibu Hamil) ---

// SelebrasiScreen menampilkan selebrasi saat user konfirmasi kehamilan
func SelebrasiScreen(nav AppNavigator) fyne.CanvasObject {
	bg := canvas.NewRectangle(siklustheme.ColorSageTint)

	icon := comp.CircleIcon(80, siklustheme.ColorSurface, assets.IconLeafSage, 40, nil)

	heading := comp.MultilineText("Selamat!\nBabak Baru Dimulai", siklustheme.ColorSageDark, 26, fyne.TextAlignCenter)
	subTxt := comp.MultilineText(
		"Kami sangat senang menemani perjalanan Anda.\nAplikasi kini beralih ke Mode Ibu Hamil dengan\ntema hijau sage yang menenangkan.",
		siklustheme.ColorSageDark, 13, fyne.TextAlignCenter,
	)

	masukBtn := comp.PillButton("Masuk ke Mode Ibu Hamil", siklustheme.ColorSageDark, assets.IconForward, func() {
		nav.GoTo("1B-hamil")
	})

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(icon),
		comp.SpacerV(24),
		container.NewCenter(heading),
		comp.SpacerV(12),
		container.NewCenter(subTxt),
		layout.NewSpacer(),
		masukBtn,
		comp.SpacerV(20),
	)

	return container.NewStack(bg, comp.Pad(16, 16, 28, 28, content))
}

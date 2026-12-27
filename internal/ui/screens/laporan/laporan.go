// Screens Laporan: UC-06 — Ekspor Laporan & Portal Nakes
package laporan

import (
	"fmt"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/siklus/app/assets"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator interface navigasi
type AppNavigator interface {
	GoTo(screenID string)
}

// --- Screen 6A: Menu Laporan & Konfigurasi Ekspor ---

// KonfigurasiEksporScreen membuat halaman konfigurasi ekspor laporan
func KonfigurasiEksporScreen(nav AppNavigator) fyne.CanvasObject {
	header := comp.TopAppHeader("SIKLUS", func() {})

	heading := comp.Text("Ekspor Laporan Medis", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Buat laporan terenkripsi untuk konsultasi dokter.", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading)

	activePeriode := "3 Bulan"
	periodeGrid := container.NewGridWithColumns(3)
	var rebuildPeriode func()
	rebuildPeriode = func() {
		periodeGrid.Objects = nil
		for _, p := range []string{"1 Bulan", "3 Bulan", "6 Bulan"} {
			p := p
			periodeGrid.Add(comp.Chip(p, activePeriode == p, func() {
				activePeriode = p
				rebuildPeriode()
			}))
		}
		periodeGrid.Refresh()
	}
	rebuildPeriode()

	dataOpts := []string{
		"Siklus menstruasi & tanggal",
		"Keluhan harian",
		"Data fisik & BMI",
		"Data mood & wellbeing",
		"Riwayat tidur",
	}
	var checks []fyne.CanvasObject
	for i, opt := range dataOpts {
		c := widget.NewCheck(opt, func(bool) {})
		c.Checked = i < 4
		checks = append(checks, c)
	}
	dataCard := comp.Card(container.NewVBox(checks...), siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 20, 14)

	enkripCard := comp.Card(
		container.NewVBox(
			comp.Text("Enkripsi AES-256-GCM", siklustheme.ColorLavenderDark, 14, true, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.MultilineText("Kode dekripsi 6-digit dibuat lokal dan hanya\ndapat dibuka oleh nakes dengan kode Anda.", siklustheme.ColorTextSecondary, 12, fyne.TextAlignLeading),
			comp.SpacerV(10),
			comp.TextLink("Lihat Kebijakan Privasi & AI Lokal ->", siklustheme.ColorRoseDark, 12, true, func() {
				nav.GoTo("5A")
			}),
		),
		siklustheme.ColorLavenderTint, siklustheme.ColorTransparent, 20, 16,
	)

	buatBtn := comp.PillButton("Buat & Enkripsi Laporan", siklustheme.ColorRose, assets.IconForward, func() {
		nav.GoTo("6B")
	})

	body := container.NewVScroll(comp.Pad(14, 20, 20, 20, container.NewVBox(
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		comp.Text("Pilih Periode Laporan", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading),
		comp.SpacerV(8),
		periodeGrid,
		comp.SpacerV(18),
		comp.Text("Data yang Disertakan", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading),
		comp.SpacerV(8),
		dataCard,
		comp.SpacerV(18),
		enkripCard,
		comp.SpacerV(22),
		buatBtn,
	)))

	return container.NewBorder(header, nil, nil, nil, body)
}

// --- Screen 6B: Laporan Terenkripsi Siap Diserahkan ---

// LaporanTerenkripsiScreen menampilkan file terenkripsi dan kode 6-digit
func LaporanTerenkripsiScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("6A")
	})

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	kode := fmt.Sprintf("%06d", r.Intn(900000)+100000)

	heading := comp.Text("Laporan Siap Diserahkan", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Dibuat: "+time.Now().Format("2 Jan 2006, 15:04"), siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading)

	fileCard := comp.Card(
		container.NewVBox(
			container.NewCenter(comp.CircleIcon(48, siklustheme.ColorSubtle, assets.IconDocActive, 24, nil)),
			comp.SpacerV(10),
			container.NewCenter(comp.Text("SIKLUS_Laporan_3Bln.enc.pdf", siklustheme.ColorTextPrimary, 14, true, fyne.TextAlignCenter)),
			comp.SpacerV(2),
			container.NewCenter(comp.Text("Terenkripsi AES-256-GCM • 128 KB", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignCenter)),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 20, 18,
	)

	kodeCard := comp.Card(
		container.NewVBox(
			container.NewCenter(comp.Text("KODE DEKRIPSI PASIEN", siklustheme.ColorRoseDark, 11, true, fyne.TextAlignCenter)),
			comp.SpacerV(8),
			container.NewCenter(comp.Text(kode[:3]+"  –  "+kode[3:], siklustheme.ColorRoseDark, 28, true, fyne.TextAlignCenter)),
			comp.SpacerV(6),
			container.NewCenter(comp.Text("Berlaku 24 jam • Berikan ke dokter saat konsultasi", siklustheme.ColorRoseDark, 11, false, fyne.TextAlignCenter)),
		),
		siklustheme.ColorRoseTint, siklustheme.ColorTransparent, 20, 18,
	)

	bagikanBtn := comp.PillButton("Bagikan File Laporan", siklustheme.ColorRose, nil, func() {})
	portalBtn := comp.OutlinePillButton("Buka di Portal Nakes", siklustheme.ColorBorderHairline, siklustheme.ColorTextPrimary, func() {
		nav.GoTo("6C")
	})

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		fileCard,
		comp.SpacerV(16),
		kodeCard,
		comp.SpacerV(22),
		bagikanBtn,
		comp.SpacerV(10),
		portalBtn,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

// --- Screen 6C: Portal Tenaga Kesehatan ---

// PortalNakesScreen membuat layar dekripsi portal dokter
func PortalNakesScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("6B")
	})

	heading := comp.Text("Portal Tenaga Kesehatan", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.MultilineText(
		"Upload file laporan terenkripsi dan masukkan\nkode dekripsi 6-digit dari pasien.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading,
	)

	uploadCard := comp.Card(
		container.NewVBox(
			container.NewCenter(comp.CircleIcon(48, siklustheme.ColorSurface, assets.IconDoc, 24, nil)),
			comp.SpacerV(10),
			container.NewCenter(comp.Text("SIKLUS_Laporan_3Bln.enc.pdf", siklustheme.ColorTextPrimary, 13, true, fyne.TextAlignCenter)),
			comp.SpacerV(2),
			container.NewCenter(comp.Text("File terenkripsi siap didekripsi", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignCenter)),
		),
		siklustheme.ColorSubtle, siklustheme.ColorBorderHairline, 20, 18,
	)

	kodeEntry, kodeField := comp.RoundedTextInput("Kode Dekripsi (6-digit)", "482910")
	kodeEntry.SetText("482910")

	dekripsiBtn := comp.PillButton("Buka & Dekripsi Laporan", siklustheme.ColorSageDark, assets.IconForward, func() {
		if len(kodeEntry.Text) == 6 {
			nav.GoTo("6D")
		}
	})

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(20),
		uploadCard,
		comp.SpacerV(18),
		kodeField,
		comp.SpacerV(14),
		comp.Text("Data hanya tersedia selama sesi konsultasi aktif.", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
		comp.SpacerV(22),
		dekripsiBtn,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

// --- Screen 6D: Dashboard Ringkasan Medis Nakes ---

// DashboardNakesScreen menampilkan ringkasan klinis pasien untuk dokter
func DashboardNakesScreen(nav AppNavigator) fyne.CanvasObject {
	heading := comp.Text("Ringkasan Medis Pasien", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Nadia • 28 th • Periode: Sep–Nov 2026", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading)

	mkMetric := func(label, value, status string) fyne.CanvasObject {
		return comp.Card(
			container.NewVBox(
				comp.Text(label, siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
				comp.SpacerV(4),
				comp.Text(value, siklustheme.ColorTextPrimary, 18, true, fyne.TextAlignLeading),
				comp.SpacerV(4),
				comp.Badge(status, siklustheme.ColorSageTint, siklustheme.ColorSageDark, false),
			),
			siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 18, 12,
		)
	}

	grid := container.NewGridWithColumns(2,
		mkMetric("Rata-rata Siklus", "28.3 hari", "Normal"),
		mkMetric("Durasi Haid", "5.1 hari", "Normal"),
		mkMetric("BMI Rata-rata", "20.5", "Ideal"),
		mkMetric("Avg Tidur", "6.8 jam", "Perlu +30m"),
	)

	_, diagField := comp.RoundedTextInput("Diagnosis Klinis", "Siklus teratur, dismenore ringan...")
	_, anjuranField := comp.RoundedTextInput("Anjuran Dokter", "Lanjutkan asam folat & tidur 7-8 jam...")

	simpanBtn := comp.PillButtonLeading("Simpan Anjuran Medis", siklustheme.ColorSageDark, assets.IconCheck, func() {
		nav.GoTo("6E")
	})
	tutupBtn := comp.TextLink("Tutup & Hapus Sesi", siklustheme.ColorTextSecondary, 12, false, func() {
		nav.GoTo("6C")
	})

	content := container.NewVBox(
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		grid,
		comp.SpacerV(18),
		diagField,
		comp.SpacerV(14),
		anjuranField,
		comp.SpacerV(22),
		simpanBtn,
		comp.SpacerV(10),
		container.NewCenter(tutupBtn),
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

// --- Screen 6E: Catatan Hasil Konsultasi ---

// HasilKonsultasiScreen menampilkan catatan anjuran dokter untuk pasien
func HasilKonsultasiScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("6A")
	})

	heading := comp.Text("Hasil Konsultasi Medis", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)

	docCard := comp.Card(
		container.NewVBox(
			comp.Text("dr. Anisa Rahayu, Sp.OG", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
			comp.SpacerV(2),
			comp.Text("Spesialis Obstetri & Ginekologi", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.Text("Konsultasi: "+time.Now().Format("2 January 2006"), siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
		),
		siklustheme.ColorSubtle, siklustheme.ColorBorderHairline, 20, 16,
	)

	anjuranCard := comp.Card(
		container.NewVBox(
			comp.Text("Anjuran & Tindak Lanjut", siklustheme.ColorTextPrimary, 15, true, fyne.TextAlignLeading),
			comp.SpacerV(10),
			comp.MultilineText(
				"• Lanjutkan suplemen asam folat 400 mcg/hari\n• Olahraga ringan 30 menit/hari (yoga/jalan)\n• Target tidur 7-8 jam sebelum pukul 22.30\n• Kontrol ulang 3 bulan ke depan",
				siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading,
			),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 20, 16,
	)

	unduhBtn := comp.PillButton("Kembali ke Menu Laporan", siklustheme.ColorRose, nil, func() {
		nav.GoTo("6A")
	})

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heading,
		comp.SpacerV(16),
		docCard,
		comp.SpacerV(16),
		anjuranCard,
		comp.SpacerV(24),
		unduhBtn,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

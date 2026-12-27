// Screens Privasi: UC-05 — Status Edge AI Offline & Modal Opt-In
package privasi

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/siklus/app/assets"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator interface navigasi
type AppNavigator interface {
	GoTo(screenID string)
}

// --- Screen 5A: Status Kecerdasan Lokal / Privasi ---

// PrivasiScreen menampilkan status Edge AI 100% offline
func PrivasiScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("6A")
	})

	heading := comp.Text("Kecerdasan Lokal & Privasi", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Semua analisis berjalan 100% di perangkat Anda.", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading)

	offlineCard := comp.Card(
		container.NewBorder(
			nil, nil,
			container.NewHBox(comp.CircleIcon(40, siklustheme.ColorSurface, assets.IconShield, 20, nil), comp.SpacerH(12)),
			nil,
			container.NewVBox(
				comp.Text("Edge AI Lokal — 100% Offline", siklustheme.ColorSageDark, 15, true, fyne.TextAlignLeading),
				comp.SpacerV(4),
				comp.MultilineText("Model regresi ovulasi berjalan di memori\nperangkat tanpa mengirim data ke server luar.", siklustheme.ColorSageDark, 12, fyne.TextAlignLeading),
			),
		),
		siklustheme.ColorSageTint, siklustheme.ColorTransparent, 20, 16,
	)

	items := []struct {
		Judul  string
		Detail string
	}{
		{"Algoritma Ovulasi", "Ogino-Knaus + Regresi Lokal berbasis histori siklus Anda."},
		{"Penyimpanan Data", "SQLite lokal terenkripsi AES-256 di perangkat."},
		{"Koneksi Internet", "Hanya saat OTP WhatsApp login. Data siklus: ZERO upload."},
		{"Enkripsi Laporan", "File ekspor diproteksi kunci sesi 6-digit untuk nakes."},
	}

	var itemCards []fyne.CanvasObject
	for _, it := range items {
		itemCards = append(itemCards,
			comp.Card(
				container.NewVBox(
					comp.Text(it.Judul, siklustheme.ColorTextPrimary, 14, true, fyne.TextAlignLeading),
					comp.SpacerV(2),
					comp.Text(it.Detail, siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
				),
				siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 16, 14,
			),
			comp.SpacerV(10),
		)
	}

	risetCard := comp.Card(
		container.NewVBox(
			comp.Text("Bantu Riset SIKLUS", siklustheme.ColorLavenderDark, 15, true, fyne.TextAlignLeading),
			comp.SpacerV(4),
			comp.MultilineText("Bagikan bobot model numerik anonim tanpa\nidentitas atau tanggal untuk akurasi komunitas.", siklustheme.ColorTextSecondary, 12, fyne.TextAlignLeading),
			comp.SpacerV(12),
			comp.OutlinePillButton("Pelajari Lebih Lanjut", siklustheme.ColorLavender, siklustheme.ColorLavenderDark, func() {
				nav.GoTo("5B")
			}),
		),
		siklustheme.ColorLavenderTint, siklustheme.ColorTransparent, 20, 16,
	)

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		offlineCard,
		comp.SpacerV(18),
		container.NewVBox(itemCards...),
		comp.SpacerV(10),
		risetCard,
	)

	return comp.Pad(16, 20, 20, 20, container.NewVScroll(content))
}

// --- Screen 5B: Modal Opt-In Privasi ---

// OptInSheet membuat modal opt-in berbagi model anonim
func OptInSheet(onShare func(), onDecline func()) fyne.CanvasObject {
	dragHandle := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	dragHandle.CornerRadius = 2
	dragHandle.SetMinSize(fyne.NewSize(38, 4))

	badge := comp.CircleIcon(56, siklustheme.ColorLavenderTint, assets.IconShield, 26, nil)

	heading := comp.Text("Bagikan Pembaruan Model?", siklustheme.ColorTextPrimary, 20, true, fyne.TextAlignCenter)
	subTxt := comp.MultilineText(
		"Model lokalmu baru saja diperbarui. Kamu dapat\nmembagikan bobot angka anonim tanpa identitas.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignCenter,
	)

	shareBox := comp.Card(
		comp.MultilineText(
			"+ Bobot numerik model regresi lokal\n+ Statistik akurasi (tanpa tanggal nyata)\n- Tidak ada nama, nomor HP, atau catatan harian",
			siklustheme.ColorSageDark, 12, fyne.TextAlignLeading,
		),
		siklustheme.ColorSageTint, siklustheme.ColorTransparent, 18, 16,
	)

	shareBtn := comp.PillButton("Bagikan Pembaruan Model", siklustheme.ColorLavenderDark, nil, onShare)
	declineBtn := comp.OutlinePillButton("Simpan di Perangkat Saja", siklustheme.ColorBorderHairline, siklustheme.ColorTextPrimary, onDecline)

	content := container.NewVBox(
		container.NewCenter(dragHandle),
		comp.SpacerV(20),
		container.NewCenter(badge),
		comp.SpacerV(16),
		container.NewCenter(heading),
		comp.SpacerV(8),
		container.NewCenter(subTxt),
		comp.SpacerV(22),
		shareBox,
		layout.NewSpacer(),
		shareBtn,
		comp.SpacerV(10),
		declineBtn,
	)

	return comp.Pad(16, 20, 24, 24, content)
}

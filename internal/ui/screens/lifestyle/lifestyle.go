// Screens Lifestyle: UC-02 — Nutrisi, Twilight Sleep Mode, Evaluasi Tidur
package lifestyle

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/siklus/app/assets"
	"github.com/siklus/app/internal/model"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator interface navigasi
type AppNavigator interface {
	GoTo(screenID string)
}

// --- Screen 2A: Gaya Hidup — Nutrisi & Tidur ---

// NutrisiScreen membuat tampilan gaya hidup persis dengan Screen 2A
func NutrisiScreen(nav AppNavigator, log *model.GayaHidupLog) fyne.CanvasObject {
	header := comp.TopAppHeader("SIKLUS", func() {})

	heading := comp.Text("Gaya Hidup & Pola Istirahat", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subHeading := comp.MultilineText(
		"Pelihara ritme alami tubuh dengan asupan bergizi\ndan tidur teratur.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading,
	)

	// --- Card Asupan Makan ---
	asupanTitleRow := container.NewBorder(
		nil, nil,
		container.NewHBox(comp.CircleIcon(40, siklustheme.ColorRoseTint, assets.IconSparkle, 18, nil), comp.SpacerH(12)),
		comp.Badge("Seimbang", siklustheme.ColorSageTint, siklustheme.ColorSageDark, true),
		container.NewVBox(
			comp.Text("Asupan Makan Terakhir", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
			comp.Text("Tercatat: Makan Siang • 12:45 WIB", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
		),
	)

	porsiHdr := comp.Text("UKURAN PORSI", siklustheme.ColorTextMuted, 11, true, fyne.TextAlignLeading)
	activePorsi := "Sedang"
	if log != nil && log.PorsiMakan != "" {
		activePorsi = log.PorsiMakan
	}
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

	rasaHdr := comp.Text("Kategori Rasa Makanan", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading)
	rasaOpts := []string{"Hangat/Sup", "Gurih", "Manis", "Pedas", "Asam", "Hambar"}
	rasaSel := map[string]bool{"Hangat/Sup": true}
	rasaGrid := container.NewGridWithColumns(3)
	var rebuildRasa func()
	rebuildRasa = func() {
		rasaGrid.Objects = nil
		for _, r := range rasaOpts {
			r := r
			rasaGrid.Add(comp.Chip(r, rasaSel[r], func() {
				rasaSel[r] = !rasaSel[r]
				rebuildRasa()
			}))
		}
		rasaGrid.Refresh()
	}
	rebuildRasa()

	menuEntry, menuField := comp.RoundedTextInput("Catatan Menu Singkat", "Sup ayam hangat & infused water")
	_ = menuEntry

	asupanCard := comp.Card(
		container.NewVBox(
			asupanTitleRow,
			comp.SpacerV(16),
			porsiHdr,
			comp.SpacerV(8),
			porsiGrid,
			comp.SpacerV(16),
			rasaHdr,
			comp.SpacerV(8),
			rasaGrid,
			comp.SpacerV(16),
			menuField,
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 18,
	)

	// --- Lavender Sleep Card ---
	sleepCard := comp.Card(
		container.NewVBox(
			container.NewBorder(
				nil, nil,
				container.NewHBox(comp.CircleIcon(40, siklustheme.ColorSurface, assets.IconMoon, 20, nil), comp.SpacerH(12)),
				nil,
				container.NewVBox(
					comp.Text("Tidur Malam & Relaksasi", siklustheme.ColorTextPrimary, 16, true, fyne.TextAlignLeading),
					comp.Text("Target istirahat ideal: 7–9 jam", siklustheme.ColorTextSecondary, 12, false, fyne.TextAlignLeading),
				),
			),
			comp.SpacerV(14),
			comp.Card(
				container.NewVBox(
					comp.Text("JADWAL TIDUR DIANJURKAN", siklustheme.ColorTextMuted, 10, true, fyne.TextAlignLeading),
					comp.SpacerV(2),
					comp.Text("22.00 – 22.30 WIB", siklustheme.ColorTextPrimary, 15, true, fyne.TextAlignLeading),
				),
				siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 16, 12,
			),
			comp.SpacerV(14),
			comp.PillButtonLeading("Mulai Mode Tidur", siklustheme.ColorLavenderDark, assets.IconMoon, func() {
				nav.GoTo("2B")
			}),
		),
		siklustheme.ColorLavenderTint, siklustheme.ColorTransparent, 24, 18,
	)

	saveBtn := comp.PillButton("Simpan Gaya Hidup Hari Ini", siklustheme.ColorRose, nil, func() {
		nav.GoTo("1B")
	})

	body := container.NewVScroll(comp.Pad(14, 20, 20, 20, container.NewVBox(
		heading,
		comp.SpacerV(4),
		subHeading,
		comp.SpacerV(18),
		asupanCard,
		comp.SpacerV(18),
		sleepCard,
		comp.SpacerV(18),
		saveBtn,
	)))

	return container.NewBorder(header, nil, nil, nil, body)
}

// --- Screen 2B: Twilight Sleep Mode ---

// SleepModeScreen membuat tampilan Sleep Mode (Deep Twilight Indigo #161426) persis Screen 2B
func SleepModeScreen(nav AppNavigator) fyne.CanvasObject {
	bg := canvas.NewRectangle(siklustheme.ColorTwilight)

	moonBadge := comp.CircleIcon(48, siklustheme.ColorTwilightCard, assets.IconMoon, 22, nil)
	statusBadge := comp.Badge("Sedang Tidur", siklustheme.ColorTwilightCard, siklustheme.ColorTwilightAccent, true)
	subTxt := comp.Text("Mulai pukul 22.15 WIB • Ruang gelap & tenang", siklustheme.ColorTwilightAccent, 12, false, fyne.TextAlignCenter)

	// Circular Timer Ring
	ringOuter := canvas.NewRectangle(siklustheme.ColorTwilightCard)
	ringOuter.CornerRadius = 110
	ringOuter.StrokeWidth = 3
	ringOuter.StrokeColor = siklustheme.ColorTwilightAccent
	ringOuter.SetMinSize(fyne.NewSize(220, 220))

	timerTxt := comp.Text("07:42:17", siklustheme.ColorTwilightText, 36, true, fyne.TextAlignCenter)
	timerPill := comp.Badge("Siklus tidur aktif lokal", siklustheme.ColorTwilight, siklustheme.ColorTwilightAccent, true)

	ringStack := container.NewCenter(container.NewGridWrap(
		fyne.NewSize(220, 220),
		container.NewStack(
			ringOuter,
			container.NewCenter(container.NewVBox(
				container.NewCenter(timerTxt),
				comp.SpacerV(8),
				container.NewCenter(timerPill),
			)),
		),
	))

	quote := comp.MultilineText(
		"\"Istirahat yang tenang untukmu. Tubuhmu\nsedang memulihkan energinya.\"",
		siklustheme.ColorTwilightAccent, 13, fyne.TextAlignCenter,
	)

	wakeBtn := comp.PillButton("Selesai Tidur", siklustheme.ColorTwilightCard, nil, func() {
		nav.GoTo("2C")
	})

	lockHint := comp.Text("Kunci otomatis aktif untuk menjaga melatonin Anda.", siklustheme.ColorTwilightAccent, 11, false, fyne.TextAlignCenter)

	content := container.NewVBox(
		comp.SpacerV(28),
		container.NewCenter(moonBadge),
		comp.SpacerV(12),
		container.NewCenter(statusBadge),
		comp.SpacerV(8),
		container.NewCenter(subTxt),
		layout.NewSpacer(),
		ringStack,
		layout.NewSpacer(),
		container.NewCenter(quote),
		comp.SpacerV(24),
		wakeBtn,
		comp.SpacerV(10),
		container.NewCenter(lockHint),
		comp.SpacerV(16),
	)

	return container.NewStack(bg, comp.Pad(16, 16, 24, 24, content))
}

// --- Screen 2C: Ringkasan Evaluasi Tidur ---

// EvaluasiTidurScreen membuat tampilan evaluasi setelah tidur
func EvaluasiTidurScreen(nav AppNavigator, durasiMenit int) fyne.CanvasObject {
	jam := durasiMenit / 60
	menit := durasiMenit % 60

	heading := comp.Text("Evaluasi Tidur", siklustheme.ColorTextPrimary, 22, true, fyne.TextAlignLeading)
	subTxt := comp.Text("Tidur kemarin malam", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading)

	durasiCard := comp.Card(
		container.NewVBox(
			container.NewCenter(comp.Text(fmt.Sprintf("%dj %dm", jam, menit), siklustheme.ColorTextPrimary, 36, true, fyne.TextAlignCenter)),
			comp.SpacerV(4),
			container.NewCenter(comp.Text("Durasi Tidur Tercatat", siklustheme.ColorTextMuted, 12, false, fyne.TextAlignCenter)),
			comp.SpacerV(10),
			container.NewCenter(comp.Badge("Durasi tidur optimal", siklustheme.ColorSageTint, siklustheme.ColorSageDark, true)),
		),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 22,
	)

	kualitasLbl := comp.Text("Bagaimana kualitas tidurmu?", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading)
	activeQual := "Nyenyak"
	qualGrid := container.NewGridWithColumns(3)
	var rebuildQual func()
	rebuildQual = func() {
		qualGrid.Objects = nil
		for _, q := range []string{"Kurang", "Cukup", "Nyenyak"} {
			q := q
			qualGrid.Add(comp.Chip(q, activeQual == q, func() {
				activeQual = q
				rebuildQual()
			}))
		}
		qualGrid.Refresh()
	}
	rebuildQual()

	_, catatanField := comp.RoundedTextInput("Catatan Tidur (opsional)", "Misal: tidur pulas tanpa terbangun...")

	savedBadge := comp.Badge("Tersimpan ke SQLite lokal terenkripsi", siklustheme.ColorSageTint, siklustheme.ColorSageDark, true)

	trenBtn := comp.PillButton("Lihat Tren Tidur & Mood", siklustheme.ColorRose, assets.IconForward, func() {
		nav.GoTo("3B")
	})
	homeBtn := comp.OutlinePillButton("Kembali ke Beranda", siklustheme.ColorBorderHairline, siklustheme.ColorTextPrimary, func() {
		nav.GoTo("1B")
	})

	content := container.NewVBox(
		heading,
		comp.SpacerV(4),
		subTxt,
		comp.SpacerV(18),
		durasiCard,
		comp.SpacerV(20),
		kualitasLbl,
		comp.SpacerV(8),
		qualGrid,
		comp.SpacerV(16),
		catatanField,
		comp.SpacerV(14),
		container.NewHBox(savedBadge, layout.NewSpacer()),
		comp.SpacerV(22),
		trenBtn,
		comp.SpacerV(10),
		homeBtn,
	)

	return comp.Pad(16, 20, 22, 22, container.NewVScroll(content))
}

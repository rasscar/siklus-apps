// Package components menyediakan custom widget Fyne yang faithful terhadap
// design system Serene Minimalism SIKLUS (rounded pill, borderless inputs, SVG icons, cards).
package components

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/siklus/app/assets"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// --- Tappable Container Widget ---

// TappableWidget adalah widget kustom berbasis BaseWidget yang merespons klik/tap dengan halus
type TappableWidget struct {
	widget.BaseWidget
	content fyne.CanvasObject
	bg      *canvas.Rectangle
	onTap   func()
	minSize fyne.Size
}

func NewTappable(content fyne.CanvasObject, bgColor, borderColor color.NRGBA, strokeW, cornerRadius float32, minSize fyne.Size, onTap func()) *TappableWidget {
	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = cornerRadius
	if strokeW > 0 {
		bg.StrokeWidth = strokeW
		bg.StrokeColor = borderColor
	}
	if minSize.Width > 0 || minSize.Height > 0 {
		bg.SetMinSize(minSize)
	}
	t := &TappableWidget{
		content: content,
		bg:      bg,
		onTap:   onTap,
		minSize: minSize,
	}
	t.ExtendBaseWidget(t)
	return t
}

func (t *TappableWidget) CreateRenderer() fyne.WidgetRenderer {
	stack := container.NewStack(t.bg, t.content)
	return widget.NewSimpleRenderer(stack)
}

func (t *TappableWidget) MinSize() fyne.Size {
	s := t.BaseWidget.MinSize()
	if t.minSize.Width > s.Width {
		s.Width = t.minSize.Width
	}
	if t.minSize.Height > s.Height {
		s.Height = t.minSize.Height
	}
	return s
}

func (t *TappableWidget) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *TappableWidget) TappedSecondary(*fyne.PointEvent) {}

// --- Spacer & Padding Helpers ---

// SpacerV membuat jarak vertikal tetap
func SpacerV(h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(siklustheme.ColorTransparent)
	r.SetMinSize(fyne.NewSize(1, h))
	return r
}

// SpacerH membuat jarak horizontal tetap
func SpacerH(w float32) fyne.CanvasObject {
	r := canvas.NewRectangle(siklustheme.ColorTransparent)
	r.SetMinSize(fyne.NewSize(w, 1))
	return r
}

// Pad memberikan padding kustom di sekeliling object
func Pad(top, bottom, left, right float32, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewBorder(
		SpacerV(top),
		SpacerV(bottom),
		SpacerH(left),
		SpacerH(right),
		obj,
	)
}

// SvgIcon membuat gambar SVG dengan ukuran tetap
func SvgIcon(res fyne.Resource, size float32) fyne.CanvasObject {
	img := canvas.NewImageFromResource(res)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(size, size))
	return container.NewGridWrap(fyne.NewSize(size, size), img)
}

// CircleIcon membuat ikon di dalam lingkaran dengan warna background tetap
func CircleIcon(circleSize float32, bg color.NRGBA, iconRes fyne.Resource, iconSize float32, onTap func()) fyne.CanvasObject {
	circle := canvas.NewRectangle(bg)
	circle.CornerRadius = circleSize / 2
	circle.SetMinSize(fyne.NewSize(circleSize, circleSize))

	content := container.NewCenter(SvgIcon(iconRes, iconSize))
	if onTap != nil {
		return NewTappable(content, bg, siklustheme.ColorTransparent, 0, circleSize/2, fyne.NewSize(circleSize, circleSize), onTap)
	}
	return container.NewGridWrap(fyne.NewSize(circleSize, circleSize), container.NewStack(circle, content))
}

// --- Typography Helpers ---

// Text membuat canvas.Text dengan font Plus Jakarta Sans
func Text(str string, clr color.NRGBA, size float32, bold bool, align fyne.TextAlign) *canvas.Text {
	t := canvas.NewText(str, clr)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	t.Alignment = align
	return t
}

// MultilineText merender teks multi-baris tanpa karakter tofu (\n) dan otomatis membungkus baris panjang
func MultilineText(str string, clr color.NRGBA, size float32, align fyne.TextAlign) fyne.CanvasObject {
	rawLines := strings.Split(str, "\n")
	var objs []fyne.CanvasObject
	for _, raw := range rawLines {
		for _, line := range wrapLine(raw, 38) {
			t := canvas.NewText(line, clr)
			t.TextSize = size
			t.Alignment = align
			objs = append(objs, t)
		}
	}
	return container.NewVBox(objs...)
}

func wrapLine(s string, maxChars int) []string {
	if len(s) <= maxChars {
		return []string{s}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{s}
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if len(cur)+1+len(w) <= maxChars {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	lines = append(lines, cur)
	return lines
}

// --- Primary & Outline Pill Buttons ---

// PillButton membuat tombol pill utama setinggi 52px dengan radius penuh
func PillButton(label string, fillColor color.NRGBA, icon fyne.Resource, onTap func()) fyne.CanvasObject {
	txt := Text(label, siklustheme.ColorSurface, 15, true, fyne.TextAlignCenter)
	var inner fyne.CanvasObject
	if icon != nil {
		inner = container.NewCenter(container.NewHBox(
			txt,
			SpacerH(6),
			SvgIcon(icon, 18),
		))
	} else {
		inner = container.NewCenter(txt)
	}
	return NewTappable(inner, fillColor, siklustheme.ColorTransparent, 0, 26, fyne.NewSize(0, 52), onTap)
}

// PillButtonLeading membuat tombol pill dengan ikon di sebelah kiri teks
func PillButtonLeading(label string, fillColor color.NRGBA, icon fyne.Resource, onTap func()) fyne.CanvasObject {
	txt := Text(label, siklustheme.ColorSurface, 15, true, fyne.TextAlignCenter)
	var inner fyne.CanvasObject
	if icon != nil {
		inner = container.NewCenter(container.NewHBox(
			SvgIcon(icon, 18),
			SpacerH(8),
			txt,
		))
	} else {
		inner = container.NewCenter(txt)
	}
	return NewTappable(inner, fillColor, siklustheme.ColorTransparent, 0, 26, fyne.NewSize(0, 52), onTap)
}

// OutlinePillButton membuat tombol outline putih dengan border tipis
func OutlinePillButton(label string, borderColor, textColor color.NRGBA, onTap func()) fyne.CanvasObject {
	txt := Text(label, textColor, 14, true, fyne.TextAlignCenter)
	return NewTappable(container.NewCenter(txt), siklustheme.ColorSurface, borderColor, 1, 24, fyne.NewSize(0, 48), onTap)
}

// TextLink membuat teks yang dapat diklik tanpa kotak tombol
func TextLink(label string, clr color.NRGBA, size float32, bold bool, onTap func()) fyne.CanvasObject {
	txt := Text(label, clr, size, bold, fyne.TextAlignCenter)
	return NewTappable(Pad(6, 6, 8, 8, container.NewCenter(txt)), siklustheme.ColorTransparent, siklustheme.ColorTransparent, 0, 8, fyne.NewSize(0, 32), onTap)
}

// --- Borderless Rounded Inputs ---

// RoundedPhoneInput membuat field input nomor HP (+62) persis seperti Screen A1
func RoundedPhoneInput(placeholder string) (*widget.Entry, fyne.CanvasObject) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(placeholder)

	icon := SvgIcon(assets.IconSmartphone, 18)
	prefix := Text("+62", siklustheme.ColorTextPrimary, 14, true, fyne.TextAlignLeading)

	sep := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	sep.SetMinSize(fyne.NewSize(1, 20))

	leftPart := container.NewHBox(
		SpacerH(6),
		container.NewCenter(icon),
		SpacerH(6),
		container.NewCenter(prefix),
		SpacerH(8),
		container.NewCenter(sep),
		SpacerH(4),
	)

	row := container.NewBorder(nil, nil, leftPart, SpacerH(8), Pad(6, 6, 0, 0, entry))

	bg := canvas.NewRectangle(siklustheme.ColorSubtle)
	bg.CornerRadius = 14
	bg.SetMinSize(fyne.NewSize(0, 52))

	return entry, container.NewStack(bg, row)
}

// RoundedTextInput membuat input text minimalis tanpa border abu-abu bawaan Fyne
func RoundedTextInput(label, placeholder string) (*widget.Entry, fyne.CanvasObject) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(placeholder)

	bg := canvas.NewRectangle(siklustheme.ColorSubtle)
	bg.CornerRadius = 14
	bg.SetMinSize(fyne.NewSize(0, 50))

	box := container.NewStack(bg, Pad(6, 6, 12, 12, entry))
	if label == "" {
		return entry, box
	}
	lbl := Text(label, siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading)
	return entry, container.NewVBox(lbl, SpacerV(6), box)
}

// --- Cards & Badges ---

// Card membuat kartu elevated putih (#FFFFFF) dengan radius 24px dan hairline border
func Card(content fyne.CanvasObject, bgColor, borderColor color.NRGBA, radius, pad float32) fyne.CanvasObject {
	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = radius
	bg.StrokeWidth = 1
	bg.StrokeColor = borderColor
	return container.NewStack(bg, Pad(pad, pad, pad, pad, content))
}

// Badge membuat pill badge kecil (e.g. "SIKLUS HARI KE-1")
func Badge(label string, bgColor, textColor color.NRGBA, withDot bool) fyne.CanvasObject {
	txt := Text(label, textColor, 11, true, fyne.TextAlignCenter)
	var inner fyne.CanvasObject
	if withDot {
		dot := canvas.NewRectangle(textColor)
		dot.CornerRadius = 3
		dot.SetMinSize(fyne.NewSize(6, 6))
		inner = container.NewHBox(container.NewCenter(dot), SpacerH(6), txt)
	} else {
		inner = txt
	}
	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = 999
	return container.NewStack(bg, Pad(5, 5, 10, 10, inner))
}

// Chip membuat pill chip yang bisa di-toggle (Screen 1C, 2A, 3A)
func Chip(label string, selected bool, onTap func()) fyne.CanvasObject {
	bg := siklustheme.ColorSurface
	border := siklustheme.ColorBorderHairline
	txtClr := siklustheme.ColorTextSecondary
	stroke := float32(1)
	if selected {
		bg = siklustheme.ColorRoseTint
		border = siklustheme.ColorRose
		txtClr = siklustheme.ColorRoseDark
		stroke = 1.5
	}
	txt := Text(label, txtClr, 13, selected, fyne.TextAlignCenter)
	return NewTappable(Pad(8, 8, 14, 14, container.NewCenter(txt)), bg, border, stroke, 20, fyne.NewSize(0, 38), onTap)
}

// CycleHeroCard membuat hero card beranda yang persis dengan Screen 1B
func CycleHeroCard(hariKe int, statusLabel, fertileRange, insightText string) fyne.CanvasObject {
	badge := Badge("SIKLUS HARI KE-"+itoa(hariKe), siklustheme.ColorRoseTint, siklustheme.ColorRoseDark, true)
	topRow := container.NewHBox(badge, layout.NewSpacer(), SvgIcon(assets.IconLeaf, 18))

	subStatus := Text("Status saat ini", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignLeading)
	mainStatus := Text(statusLabel, siklustheme.ColorTextPrimary, 20, true, fyne.TextAlignLeading)
	fertileTxt := Text(fertileRange, siklustheme.ColorTextMuted, 12, false, fyne.TextAlignLeading)

	// Lingkaran hari ke-X di kanan
	ringBg := canvas.NewRectangle(siklustheme.ColorRoseTint)
	ringBg.CornerRadius = 30
	ringBg.StrokeWidth = 3
	ringBg.StrokeColor = siklustheme.ColorRose
	ringBg.SetMinSize(fyne.NewSize(60, 60))
	dayNum := Text(itoa(hariKe), siklustheme.ColorRoseDark, 18, true, fyne.TextAlignCenter)
	ringWidget := container.NewGridWrap(fyne.NewSize(60, 60), container.NewStack(ringBg, container.NewCenter(dayNum)))

	middleRow := container.NewBorder(nil, nil, nil, container.NewCenter(ringWidget),
		container.NewVBox(subStatus, SpacerV(2), mainStatus, SpacerV(4), fertileTxt),
	)

	// Insight well (#F2EDE8)
	insightTitle := Text("Wawasan Siklus Anda", siklustheme.ColorTextSecondary, 11, true, fyne.TextAlignLeading)
	insightBody := Text(insightText, siklustheme.ColorTextPrimary, 13, false, fyne.TextAlignLeading)
	insightBg := canvas.NewRectangle(siklustheme.ColorSubtle)
	insightBg.CornerRadius = 14
	insightBox := container.NewStack(insightBg, Pad(12, 12, 12, 12,
		container.NewBorder(nil, nil, container.NewHBox(container.NewCenter(SvgIcon(assets.IconSparkle, 16)), SpacerH(8)), nil,
			container.NewVBox(insightTitle, SpacerV(2), insightBody),
		),
	))

	cardContent := container.NewVBox(
		topRow,
		SpacerV(12),
		middleRow,
		SpacerV(14),
		insightBox,
	)

	return Card(cardContent, siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 24, 20)
}

// ProgressBar membuat progress bar tipis membulat (Screen 1B kalibrasi)
func ProgressBar(current, total int, trackColor, fillColor color.NRGBA) fyne.CanvasObject {
	ratio := float32(current) / float32(total)
	if ratio > 1 {
		ratio = 1
	}
	if ratio < 0.08 {
		ratio = 0.08
	}

	track := canvas.NewRectangle(trackColor)
	track.CornerRadius = 4
	track.SetMinSize(fyne.NewSize(0, 6))

	fill := canvas.NewRectangle(fillColor)
	fill.CornerRadius = 4
	fill.SetMinSize(fyne.NewSize(280*ratio, 6))

	return container.NewStack(track, container.NewHBox(fill, layout.NewSpacer()))
}

// --- Mood Picker ---

type MoodOption struct {
	Emoji string
	Label string
	Value int
}

var DefaultMoods = []MoodOption{
	{Emoji: ":)", Label: "Senang", Value: 5},
	{Emoji: ":-)", Label: "Tenang", Value: 4},
	{Emoji: ":|", Label: "Biasa", Value: 3},
	{Emoji: ":(", Label: "Sedih", Value: 2},
	{Emoji: ":/", Label: "Cemas", Value: 1},
}

// MoodPicker membuat pemilih mood pill
func MoodPicker(currentValue int, onChange func(MoodOption)) fyne.CanvasObject {
	var items []fyne.CanvasObject
	for _, m := range DefaultMoods {
		m := m
		items = append(items, Chip(m.Label, m.Value == currentValue, func() {
			onChange(m)
		}))
	}
	return container.NewGridWithColumns(3, items...)
}

// --- Bottom Navigation Bar (Screen 1B-6A) ---

type NavTabItem struct {
	Label      string
	Icon       fyne.Resource
	ActiveIcon fyne.Resource
	OnTap      func()
}

// BottomNavBar membuat bottom bar persis dengan design system (ikon + label kecil di bawah)
func BottomNavBar(items []NavTabItem, activeIdx int) fyne.CanvasObject {
	var cols []fyne.CanvasObject
	for i, item := range items {
		item := item
		isActive := i == activeIdx
		iconRes := item.Icon
		txtClr := siklustheme.ColorTextMuted
		if isActive {
			iconRes = item.ActiveIcon
			txtClr = siklustheme.ColorRoseDark
		}
		tabContent := container.NewVBox(
			SpacerV(6),
			container.NewCenter(SvgIcon(iconRes, 20)),
			SpacerV(2),
			container.NewCenter(Text(item.Label, txtClr, 10, isActive, fyne.TextAlignCenter)),
			SpacerV(6),
		)
		cols = append(cols, NewTappable(tabContent, siklustheme.ColorSurface, siklustheme.ColorTransparent, 0, 0, fyne.NewSize(0, 58), item.OnTap))
	}

	bar := container.NewGridWithColumns(len(cols), cols...)
	topLine := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	topLine.SetMinSize(fyne.NewSize(0, 1))
	bg := canvas.NewRectangle(siklustheme.ColorSurface)

	return container.NewStack(bg, container.NewBorder(topLine, nil, nil, nil, bar))
}

// TopAppHeader membuat header top bar (SIKLUS logo + notifikasi) untuk halaman tab utama
func TopAppHeader(subtitle string, onBell func()) fyne.CanvasObject {
	logo := SvgIcon(assets.IconSiklusLogo, 26)
	title := Text("SIKLUS", siklustheme.ColorRoseDark, 15, true, fyne.TextAlignLeading)
	sub := Text(subtitle, siklustheme.ColorTextMuted, 10, false, fyne.TextAlignLeading)

	left := container.NewHBox(
		container.NewCenter(logo),
		SpacerH(10),
		container.NewVBox(title, sub),
	)

	bell := CircleIcon(38, siklustheme.ColorSubtle, assets.IconBell, 18, onBell)
	row := container.NewBorder(nil, nil, left, bell, layout.NewSpacer())
	sep := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	sep.SetMinSize(fyne.NewSize(0, 1))

	bg := canvas.NewRectangle(siklustheme.ColorCanvas)
	return container.NewStack(bg, container.NewBorder(nil, sep, nil, nil, Pad(10, 10, 18, 18, row)))
}

// --- Helpers ---

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	if neg {
		result = "-" + result
	}
	return result
}

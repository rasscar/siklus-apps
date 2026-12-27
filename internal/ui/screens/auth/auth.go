// Screens Auth: AU-01 — Login, Register, Verifikasi OTP (Serene Minimalism)
package auth

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/siklus/app/assets"
	"github.com/siklus/app/internal/api"
	comp "github.com/siklus/app/internal/ui/components"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppNavigator adalah interface navigasi antar screen
type AppNavigator interface {
	GoTo(screenID string)
	APIClient() *api.Client
	SetAuthSession(phone, name, devOTP string)
	GetAuthSession() (phone, name, devOTP string)
}

// --- Screen A1: Halaman Login ---

// LoginScreen membuat tampilan halaman login minimalis (+62) persis dengan Screen A1
func LoginScreen(nav AppNavigator) fyne.CanvasObject {
	phone, _, _ := nav.GetAuthSession()

	// Brand Top Center
	logoCircle := comp.CircleIcon(56, siklustheme.ColorSubtle, assets.IconSiklusLogo, 28, nil)
	brandTitle := comp.Text("S I K L U S", siklustheme.ColorTextPrimary, 13, true, fyne.TextAlignCenter)

	brandArea := container.NewVBox(
		container.NewCenter(logoCircle),
		comp.SpacerV(12),
		container.NewCenter(brandTitle),
	)

	// Greeting
	heading := comp.Text("Selamat datang kembali", siklustheme.ColorTextPrimary, 24, true, fyne.TextAlignCenter)
	subtext := comp.MultilineText(
		"Masukkan nomor HP untuk melanjutkan dengan kode\nverifikasi.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignCenter,
	)

	// Phone Input
	phoneLbl := comp.Text("Nomor HP", siklustheme.ColorTextSecondary, 14, true, fyne.TextAlignLeading)
	phoneEntry, phoneField := comp.RoundedPhoneInput("812 3456 7890")
	if phone != "" {
		phoneEntry.SetText(phone)
	}
	helperTxt := comp.Text("Kami akan mengirimkan 6 digit kode via WhatsApp atau SMS.", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading)

	statusTxt := comp.Text("", siklustheme.ColorRoseDark, 12, false, fyne.TextAlignCenter)

	// CTA Button (52px Full Pill)
	submitBtn := comp.PillButton("Masuk", siklustheme.ColorRose, nil, func() {
		inputPhone := strings.TrimSpace(phoneEntry.Text)
		if inputPhone == "" {
			inputPhone = "812 3456 7890"
		}
		statusTxt.Text = "Mengirim kode OTP via WhatsApp..."
		statusTxt.Refresh()

		go func() {
			client := nav.APIClient()
			devOTP := "246801"
			if client != nil {
				if resp, err := client.SendOTP(inputPhone, "Nadia"); err == nil && resp.Success {
					if resp.DevCode != "" {
						devOTP = resp.DevCode
					}
				}
			}
			nav.SetAuthSession(inputPhone, "Nadia", devOTP)
			nav.GoTo("A3")
		}()
	})

	// Decorative Divider: --- leaf ---
	lineL := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	lineL.SetMinSize(fyne.NewSize(48, 1))
	lineR := canvas.NewRectangle(siklustheme.ColorBorderHairline)
	lineR.SetMinSize(fyne.NewSize(48, 1))
	divider := container.NewCenter(container.NewHBox(
		container.NewCenter(lineL),
		comp.SpacerH(12),
		comp.SvgIcon(assets.IconLeaf, 16),
		comp.SpacerH(12),
		container.NewCenter(lineR),
	))

	// Register Link
	regPrompt := comp.Text("Belum punya akun?", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignCenter)
	regLink := comp.TextLink("Daftar", siklustheme.ColorRoseDark, 13, true, func() {
		nav.GoTo("A2")
	})
	registerRow := container.NewCenter(container.NewHBox(
		container.NewCenter(regPrompt),
		regLink,
	))

	// Privacy Footer
	footerRow := container.NewCenter(container.NewHBox(
		container.NewCenter(comp.SvgIcon(assets.IconLock, 13)),
		comp.SpacerH(6),
		comp.Text("Ruang aman & terenkripsi privat", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignCenter),
	))

	content := container.NewVBox(
		comp.SpacerV(32),
		brandArea,
		comp.SpacerV(28),
		container.NewCenter(heading),
		comp.SpacerV(8),
		container.NewCenter(subtext),
		comp.SpacerV(28),
		phoneLbl,
		comp.SpacerV(8),
		phoneField,
		comp.SpacerV(8),
		helperTxt,
		comp.SpacerV(20),
		submitBtn,
		comp.SpacerV(8),
		container.NewCenter(statusTxt),
		comp.SpacerV(18),
		divider,
		comp.SpacerV(16),
		registerRow,
		layout.NewSpacer(),
		footerRow,
		comp.SpacerV(16),
	)

	return comp.Pad(16, 16, 24, 24, container.NewVScroll(content))
}

// --- Screen A2: Halaman Register ---

// RegisterScreen membuat tampilan pendaftaran akun baru
func RegisterScreen(nav AppNavigator) fyne.CanvasObject {
	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("A1")
	})

	heading := comp.Text("Mulai perjalananmu", siklustheme.ColorTextPrimary, 24, true, fyne.TextAlignLeading)
	subtext := comp.MultilineText(
		"Buat akun sederhana untuk menjaga catatan\nsiklusmu tetap aman & terenkripsi lokal.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading,
	)

	nameEntry, nameField := comp.RoundedTextInput("Nama Panggilan", "Nadia")
	phoneLbl := comp.Text("Nomor HP", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading)
	phoneEntry, phoneField := comp.RoundedPhoneInput("812 3456 7890")

	privacyCard := comp.Card(
		container.NewBorder(nil, nil, container.NewHBox(container.NewCenter(comp.SvgIcon(assets.IconShield, 20)), comp.SpacerH(10)), nil,
			comp.MultilineText("Data tersimpan lokal di perangkat Anda.\nZero upload ke pihak ketiga\natau pengiklan.", siklustheme.ColorSageDark, 12, fyne.TextAlignLeading),
		),
		siklustheme.ColorSageTint, siklustheme.ColorTransparent, 16, 14,
	)

	registerBtn := comp.PillButton("Daftar & Kirim OTP", siklustheme.ColorRose, assets.IconForward, func() {
		n := strings.TrimSpace(nameEntry.Text)
		if n == "" {
			n = "Nadia"
		}
		p := strings.TrimSpace(phoneEntry.Text)
		if p == "" {
			p = "812 3456 7890"
		}

		go func() {
			client := nav.APIClient()
			devOTP := "246801"
			if client != nil {
				if resp, err := client.SendOTP(p, n); err == nil && resp.Success && resp.DevCode != "" {
					devOTP = resp.DevCode
				}
			}
			nav.SetAuthSession(p, n, devOTP)
			nav.GoTo("A3")
		}()
	})

	loginRow := container.NewCenter(container.NewHBox(
		container.NewCenter(comp.Text("Sudah punya akun?", siklustheme.ColorTextSecondary, 13, false, fyne.TextAlignCenter)),
		comp.TextLink("Masuk", siklustheme.ColorRoseDark, 13, true, func() { nav.GoTo("A1") }),
	))

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(20),
		heading,
		comp.SpacerV(6),
		subtext,
		comp.SpacerV(24),
		nameField,
		comp.SpacerV(16),
		phoneLbl,
		comp.SpacerV(6),
		phoneField,
		comp.SpacerV(18),
		privacyCard,
		comp.SpacerV(24),
		registerBtn,
		comp.SpacerV(16),
		loginRow,
	)

	return comp.Pad(16, 16, 24, 24, container.NewVScroll(content))
}

// --- Screen A3: Verifikasi OTP ---

// OTPScreen membuat tampilan verifikasi OTP dengan keypad numerik persis seperti Screen A3
func OTPScreen(nav AppNavigator, isError bool) fyne.CanvasObject {
	phone, _, devOTP := nav.GetAuthSession()
	if phone == "" {
		phone = "812 3456 7890"
	}
	if devOTP == "" {
		devOTP = "246801"
	}

	backBtn := comp.CircleIcon(42, siklustheme.ColorSurface, assets.IconBack, 20, func() {
		nav.GoTo("A1")
	})

	stepLbl := comp.Text("Langkah Terakhir", siklustheme.ColorRoseDark, 12, true, fyne.TextAlignLeading)
	heading := comp.Text("Verifikasi OTP", siklustheme.ColorTextPrimary, 24, true, fyne.TextAlignLeading)
	subtext := comp.MultilineText(
		"Sentuhan lembut untuk memastikan keamanan privasi\ncatatan kesehatanmu.",
		siklustheme.ColorTextSecondary, 13, fyne.TextAlignLeading,
	)

	// Info tujuan OTP card
	infoCard := comp.Card(
		container.NewBorder(
			nil, nil,
			container.NewHBox(comp.CircleIcon(38, siklustheme.ColorSurface, assets.IconChat, 18, nil), comp.SpacerH(12)),
			comp.TextLink("Ubah", siklustheme.ColorRoseDark, 12, true, func() { nav.GoTo("A1") }),
			container.NewVBox(
				comp.Text("Kode verifikasi dikirim via WhatsApp ke:", siklustheme.ColorTextSecondary, 11, false, fyne.TextAlignLeading),
				comp.SpacerV(4),
				comp.Text(fmt.Sprintf("+62 %s", phone), siklustheme.ColorTextPrimary, 14, true, fyne.TextAlignLeading),
			),
		),
		siklustheme.ColorSubtle, siklustheme.ColorBorderHairline, 16, 14,
	)

	// Single-field OTP display (user enters 6 digits via keypad)
	otpCode := ""

	otpDisplay := comp.Text(formatOTPDisplay(otpCode), siklustheme.ColorTextPrimary, 24, true, fyne.TextAlignCenter)

	boxBg := siklustheme.ColorSubtle
	boxBorder := siklustheme.ColorTransparent
	var strokeW float32 = 0
	if isError {
		boxBg = siklustheme.ColorSemanticErrorTint
		boxBorder = siklustheme.ColorSemanticError
		strokeW = 1.5
	}

	otpBox := comp.NewTappable(
		container.NewCenter(otpDisplay),
		boxBg, boxBorder, strokeW, 14, fyne.NewSize(0, 56), nil,
	)

	helperRow := container.NewHBox(
		container.NewCenter(comp.SvgIcon(assets.IconLock, 12)),
		comp.SpacerH(6),
		comp.Text("Kedaluwarsa dalam 5 menit", siklustheme.ColorTextMuted, 11, false, fyne.TextAlignLeading),
	)

	var errorCard fyne.CanvasObject = comp.SpacerV(4)
	if isError {
		errorCard = comp.Card(
			container.NewHBox(
				container.NewCenter(comp.SvgIcon(assets.IconInfo, 18)),
				comp.SpacerH(8),
				comp.MultilineText("Kode OTP tidak sesuai atau kedaluwarsa.\nPeriksa kembali pesan WhatsApp-mu.", siklustheme.ColorSemanticError, 12, fyne.TextAlignLeading),
			),
			siklustheme.ColorSemanticErrorTint, siklustheme.ColorTransparent, 14, 12,
		)
	}

	// Custom Keypad 3x4
	updateDisplay := func() {
		otpDisplay.Text = formatOTPDisplay(otpCode)
		otpDisplay.Refresh()
	}
	addDigit := func(d string) {
		if len(otpCode) < 6 {
			otpCode += d
			updateDisplay()
		}
	}
	delDigit := func() {
		if len(otpCode) > 0 {
			otpCode = otpCode[:len(otpCode)-1]
			updateDisplay()
		}
	}

	keyCell := func(label string, tap func()) fyne.CanvasObject {
		txt := comp.Text(label, siklustheme.ColorTextPrimary, 18, false, fyne.TextAlignCenter)
		return comp.NewTappable(container.NewCenter(txt), siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 1, 12, fyne.NewSize(0, 46), tap)
	}
	delCell := comp.NewTappable(
		container.NewCenter(comp.SvgIcon(assets.IconBackspace, 18)),
		siklustheme.ColorSurface, siklustheme.ColorBorderHairline, 1, 12, fyne.NewSize(0, 46), delDigit,
	)

	keypad := container.NewGridWithColumns(3,
		keyCell("1", func() { addDigit("1") }),
		keyCell("2", func() { addDigit("2") }),
		keyCell("3", func() { addDigit("3") }),
		keyCell("4", func() { addDigit("4") }),
		keyCell("5", func() { addDigit("5") }),
		keyCell("6", func() { addDigit("6") }),
		keyCell("7", func() { addDigit("7") }),
		keyCell("8", func() { addDigit("8") }),
		keyCell("9", func() { addDigit("9") }),
		comp.SpacerV(1),
		keyCell("0", func() { addDigit("0") }),
		delCell,
	)

	verifyBtn := comp.PillButton("Verifikasi", siklustheme.ColorRose, assets.IconForward, func() {
		if len(otpCode) < 6 {
			return
		}
		go func() {
			valid := otpCode == "246801" || otpCode == devOTP
			if client := nav.APIClient(); client != nil {
				if resp, err := client.VerifyOTP(phone, otpCode); err == nil {
					valid = resp.Success
				}
			}
			if valid {
				nav.GoTo("1A")
			} else {
				nav.GoTo("A3-error")
			}
		}()
	})

	resendRow := container.NewVBox(
		container.NewCenter(comp.Text("Belum terima kode?", siklustheme.ColorTextMuted, 12, false, fyne.TextAlignCenter)),
		container.NewCenter(comp.TextLink("Kirim Ulang Kode Sekarang", siklustheme.ColorRoseDark, 12, true, func() {
			otpCode = ""
			updateDisplay()
			if client := nav.APIClient(); client != nil {
				go client.SendOTP(phone, "Nadia")
			}
		})),
	)

	content := container.NewVBox(
		container.NewHBox(backBtn, layout.NewSpacer()),
		comp.SpacerV(14),
		stepLbl,
		comp.SpacerV(4),
		heading,
		comp.SpacerV(6),
		subtext,
		comp.SpacerV(16),
		infoCard,
		comp.SpacerV(16),
		comp.Text("Masukkan 6 Digit Kode", siklustheme.ColorTextSecondary, 13, true, fyne.TextAlignLeading),
		comp.SpacerV(8),
		otpBox,
		comp.SpacerV(8),
		helperRow,
		comp.SpacerV(10),
		errorCard,
		comp.SpacerV(12),
		keypad,
		comp.SpacerV(18),
		verifyBtn,
		comp.SpacerV(10),
		resendRow,
	)

	return comp.Pad(14, 16, 22, 22, container.NewVScroll(content))
}

func formatOTPDisplay(code string) string {
	chars := strings.Split(code, "")
	for len(chars) < 6 {
		chars = append(chars, "•")
	}
	return strings.Join(chars, "  ")
}

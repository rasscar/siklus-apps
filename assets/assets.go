package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed fonts/PlusJakartaSans-Regular.ttf
var fontRegularBytes []byte

//go:embed fonts/PlusJakartaSans-Medium.ttf
var fontMediumBytes []byte

//go:embed fonts/PlusJakartaSans-SemiBold.ttf
var fontSemiBoldBytes []byte

//go:embed fonts/PlusJakartaSans-Light.ttf
var fontLightBytes []byte

var (
	FontRegular  = fyne.NewStaticResource("PlusJakartaSans-Regular.ttf", fontRegularBytes)
	FontMedium   = fyne.NewStaticResource("PlusJakartaSans-Medium.ttf", fontMediumBytes)
	FontSemiBold = fyne.NewStaticResource("PlusJakartaSans-SemiBold.ttf", fontSemiBoldBytes)
	FontLight    = fyne.NewStaticResource("PlusJakartaSans-Light.ttf", fontLightBytes)
)

// --- Crisp 1.5px Stroke SVG Icons (Serene Minimalism) ---

var (
	IconSiklusLogo = fyne.NewStaticResource("siklus_logo.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none">
  <path d="M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Z" stroke="#844F55" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M12 7c-2.76 0-5 2.24-5 5s2.24 5 5 5c1.8 0 3.37-.96 4.24-2.4" stroke="#A86B72" stroke-width="1.5" stroke-linecap="round"/>
  <circle cx="12" cy="12" r="1.75" fill="#C88A90"/>
</svg>`))

	IconSmartphone = fyne.NewStaticResource("smartphone.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <rect x="6" y="2" width="12" height="20" rx="2"/>
  <line x1="12" y1="18" x2="12.01" y2="18"/>
</svg>`))

	IconLock = fyne.NewStaticResource("lock.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A39B97" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <rect x="4" y="11" width="16" height="10" rx="2"/>
  <path d="M8 11V7a4 4 0 0 1 8 0v4"/>
</svg>`))

	IconLockRose = fyne.NewStaticResource("lock_rose.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#C88A90" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <rect x="4" y="11" width="16" height="10" rx="2"/>
  <path d="M8 11V7a4 4 0 0 1 8 0v4"/>
  <circle cx="12" cy="16" r="1" fill="#C88A90"/>
</svg>`))

	IconLeaf = fyne.NewStaticResource("leaf.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A39B97" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 22V12"/>
  <path d="M12 12C12 7 7 4 3 4c0 5 3 8 9 8Z"/>
  <path d="M12 12c0-5 5-8 9-8 0 5-3 8-9 8Z"/>
</svg>`))

	IconLeafSage = fyne.NewStaticResource("leaf_sage.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#5E7D6C" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 22V12"/>
  <path d="M12 12C12 7 7 4 3 4c0 5 3 8 9 8Z"/>
  <path d="M12 12c0-5 5-8 9-8 0 5-3 8-9 8Z"/>
</svg>`))

	IconBack = fyne.NewStaticResource("arrow_back.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#332F2E" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <polyline points="15 18 9 12 15 6"/>
</svg>`))

	IconForward = fyne.NewStaticResource("arrow_forward.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#FFFFFF" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <line x1="5" y1="12" x2="19" y2="12"/>
  <polyline points="12 5 19 12 12 19"/>
</svg>`))

	IconChat = fyne.NewStaticResource("chat.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
</svg>`))

	IconFingerprint = fyne.NewStaticResource("fingerprint.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#5E7D6C" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 0 0 8 11a4 4 0 1 1 8 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0 0 15.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 0 0 8 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4"/>
</svg>`))

	IconBackspace = fyne.NewStaticResource("backspace.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M21 4H8l-7 8 7 8h13a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2z"/>
  <line x1="18" y1="9" x2="12" y2="15"/>
  <line x1="12" y1="9" x2="18" y2="15"/>
</svg>`))

	IconCalendar = fyne.NewStaticResource("calendar.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <rect x="3" y="4" width="18" height="18" rx="2"/>
  <line x1="16" y1="2" x2="16" y2="6"/>
  <line x1="8" y1="2" x2="8" y2="6"/>
  <line x1="3" y1="10" x2="21" y2="10"/>
</svg>`))

	IconCalendarActive = fyne.NewStaticResource("calendar_active.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <rect x="3" y="4" width="18" height="18" rx="2"/>
  <line x1="16" y1="2" x2="16" y2="6"/>
  <line x1="8" y1="2" x2="8" y2="6"/>
  <line x1="3" y1="10" x2="21" y2="10"/>
</svg>`))

	IconMoon = fyne.NewStaticResource("moon.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
</svg>`))

	IconMoonActive = fyne.NewStaticResource("moon_active.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
</svg>`))

	IconHeart = fyne.NewStaticResource("heart.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/>
</svg>`))

	IconHeartActive = fyne.NewStaticResource("heart_active.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/>
</svg>`))

	IconSeedling = fyne.NewStaticResource("seedling.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M7 20h10"/>
  <path d="M12 20V10"/>
  <path d="M12 14c-4 0-6-3-6-6 3 0 6 2 6 6Z"/>
  <path d="M12 10c0-4 3-6 6-6 0 3-2 6-6 6Z"/>
</svg>`))

	IconSeedlingActive = fyne.NewStaticResource("seedling_active.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <path d="M7 20h10"/>
  <path d="M12 20V10"/>
  <path d="M12 14c-4 0-6-3-6-6 3 0 6 2 6 6Z"/>
  <path d="M12 10c0-4 3-6 6-6 0 3-2 6-6 6Z"/>
</svg>`))

	IconDoc = fyne.NewStaticResource("doc.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#6E6764" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
  <polyline points="14 2 14 8 20 8"/>
  <line x1="16" y1="13" x2="8" y2="13"/>
  <line x1="16" y1="17" x2="8" y2="17"/>
</svg>`))

	IconDocActive = fyne.NewStaticResource("doc_active.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
  <polyline points="14 2 14 8 20 8"/>
  <line x1="16" y1="13" x2="8" y2="13"/>
  <line x1="16" y1="17" x2="8" y2="17"/>
</svg>`))

	IconBell = fyne.NewStaticResource("bell.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#332F2E" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
  <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
</svg>`))

	IconSparkle = fyne.NewStaticResource("sparkle.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#A86B72" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 3l1.9 5.8L19.7 10.7l-5.8 1.9L12 18.4l-1.9-5.8L4.3 10.7l5.8-1.9L12 3z"/>
</svg>`))

	IconDrop = fyne.NewStaticResource("drop.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#FFFFFF" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 2.69l5.66 5.66a8 8 0 1 1-11.31 0z"/>
</svg>`))

	IconInfo = fyne.NewStaticResource("info.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#C4965A" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <circle cx="12" cy="12" r="10"/>
  <line x1="12" y1="16" x2="12" y2="12"/>
  <line x1="12" y1="8" x2="12.01" y2="8"/>
</svg>`))

	IconShield = fyne.NewStaticResource("shield.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#5E7D6C" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>
  <polyline points="9 12 11 14 15 10"/>
</svg>`))

	IconCheck = fyne.NewStaticResource("check.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#FFFFFF" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
  <polyline points="20 6 9 17 4 12"/>
</svg>`))
)

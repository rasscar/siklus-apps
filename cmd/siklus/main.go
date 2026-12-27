// Package main adalah entry point aplikasi SIKLUS untuk Android & Desktop (via Fyne)
package main

import (
	"log"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	"github.com/siklus/app/assets"
	"github.com/siklus/app/internal/analysis"
	"github.com/siklus/app/internal/api"
	"github.com/siklus/app/internal/db"
	"github.com/siklus/app/internal/model"
	comp "github.com/siklus/app/internal/ui/components"
	"github.com/siklus/app/internal/ui/screens/auth"
	"github.com/siklus/app/internal/ui/screens/fisik"
	"github.com/siklus/app/internal/ui/screens/laporan"
	"github.com/siklus/app/internal/ui/screens/lifestyle"
	"github.com/siklus/app/internal/ui/screens/privasi"
	"github.com/siklus/app/internal/ui/screens/prohamil"
	"github.com/siklus/app/internal/ui/screens/siklus"
	siklustheme "github.com/siklus/app/internal/ui/theme"
)

// AppState menyimpan state global aplikasi
type AppState struct {
	DB          *db.Database
	CurrentUser *model.User
	Engine      *analysis.SiklusEngine
	Role        model.AppRole
	APIClient   *api.Client
	Phone       string
	Name        string
	DevOTP      string
}

// Router adalah navigator antar screen
type Router struct {
	window  fyne.Window
	state   *AppState
	current string
}

// GoTo navigasi ke screen tertentu
func (r *Router) GoTo(screenID string) {
	content := r.buildScreen(screenID)
	r.current = screenID
	r.window.SetContent(content)
}

func (r *Router) APIClient() *api.Client {
	return r.state.APIClient
}

func (r *Router) SetAuthSession(phone, name, devOTP string) {
	r.state.Phone = phone
	r.state.Name = name
	r.state.DevOTP = devOTP
}

func (r *Router) GetAuthSession() (string, string, string) {
	return r.state.Phone, r.state.Name, r.state.DevOTP
}

func (r *Router) buildScreen(screenID string) fyne.CanvasObject {
	switch screenID {
	// --- Auth ---
	case "A1":
		return auth.LoginScreen(r)
	case "A2":
		return auth.RegisterScreen(r)
	case "A3":
		return auth.OTPScreen(r, false)
	case "A3-error":
		return auth.OTPScreen(r, true)

	// --- UC-01: Siklus ---
	case "1A":
		return siklus.PINScreen(r, nil)
	case "1B":
		return r.withBottomNav(siklus.BerandaScreen(r, r.state.Engine, r.state.Role), 0)
	case "1C":
		return siklus.KeluhanSheet(func(keluhan []string) {
			log.Printf("Keluhan disimpan: %v", keluhan)
			r.GoTo("1B")
		}, func() { r.GoTo("1B") })

	// --- UC-02: Lifestyle ---
	case "2A":
		return r.withBottomNav(lifestyle.NutrisiScreen(r, nil), 1)
	case "2B":
		return lifestyle.SleepModeScreen(r)
	case "2C":
		return r.withBottomNav(lifestyle.EvaluasiTidurScreen(r, 462), 1)

	// --- UC-03: Fisik & Mood ---
	case "3A":
		return r.withBottomNav(fisik.FisikScreen(r), 2)
	case "3B":
		return r.withBottomNav(fisik.TrenScreen(r), 2)

	// --- UC-04: Prohamil ---
	case "4A":
		jumlahSiklus := r.state.Engine.JumlahSiklus()
		return r.withBottomNav(prohamil.BelumLayakScreen(r, jumlahSiklus), 3)
	case "4B":
		return r.withBottomNav(prohamil.PengenalanProhamilScreen(r), 3)
	case "4C":
		return r.withBottomNav(prohamil.InisialisasiScreen(r), 3)
	case "4D":
		return r.withBottomNav(prohamil.DashboardProhamilScreen(r, r.state.Engine), 3)
	case "4E":
		return prohamil.SelebrasiScreen(r)
	case "1B-hamil":
		r.state.Role = model.RoleHamil
		return r.withBottomNav(siklus.BerandaScreen(r, r.state.Engine, r.state.Role), 0)

	// --- UC-05: Privasi ---
	case "5A":
		return r.withBottomNav(privasi.PrivasiScreen(r), 4)
	case "5B":
		return privasi.OptInSheet(func() {
			r.GoTo("5A")
		}, func() {
			r.GoTo("5A")
		})

	// --- UC-06: Laporan ---
	case "6A":
		return r.withBottomNav(laporan.KonfigurasiEksporScreen(r), 4)
	case "6B":
		return r.withBottomNav(laporan.LaporanTerenkripsiScreen(r), 4)
	case "6C":
		return laporan.PortalNakesScreen(r)
	case "6D":
		return laporan.DashboardNakesScreen(r)
	case "6E":
		return r.withBottomNav(laporan.HasilKonsultasiScreen(r), 4)

	default:
		return r.buildScreen("A1")
	}
}

func (r *Router) withBottomNav(content fyne.CanvasObject, activeTab int) fyne.CanvasObject {
	prohamilTarget := "4A"
	if r.state.Engine.SudahCukupData() {
		prohamilTarget = "4D"
	}

	tabs := []comp.NavTabItem{
		{Label: "Siklus", Icon: assets.IconCalendar, ActiveIcon: assets.IconCalendarActive, OnTap: func() { r.GoTo("1B") }},
		{Label: "Gaya Hidup", Icon: assets.IconMoon, ActiveIcon: assets.IconMoonActive, OnTap: func() { r.GoTo("2A") }},
		{Label: "Fisik & Mood", Icon: assets.IconHeart, ActiveIcon: assets.IconHeartActive, OnTap: func() { r.GoTo("3A") }},
		{Label: "Prohamil", Icon: assets.IconSeedling, ActiveIcon: assets.IconSeedlingActive, OnTap: func() { r.GoTo(prohamilTarget) }},
		{Label: "Laporan", Icon: assets.IconDoc, ActiveIcon: assets.IconDocActive, OnTap: func() { r.GoTo("6A") }},
	}

	bottomNav := comp.BottomNavBar(tabs, activeTab)
	return container.NewBorder(nil, bottomNav, nil, nil, content)
}

func main() {
	siklusApp := app.NewWithID("com.siklus.app")
	siklusApp.Settings().SetTheme(siklustheme.New())

	window := siklusApp.NewWindow("SIKLUS")
	window.SetTitle("SIKLUS — Serene Minimalism")
	window.Resize(fyne.NewSize(390, 820))

	dataDir, err := dataDirectory()
	if err != nil {
		dataDir = "."
	}
	dbPath := filepath.Join(dataDir, "siklus.db")

	database, err := db.Open(dbPath)
	if err != nil {
		log.Printf("Warning: mode demo (%v)", err)
		database = nil
	} else {
		defer database.Close()
	}

	state := &AppState{
		DB:        database,
		Role:      model.RoleSiklus,
		Engine:    createDemoEngineFixed(),
		APIClient: api.NewClient(),
		Phone:     "812 3456 7890",
		Name:      "Nadia",
		DevOTP:    "246801",
	}

	router := &Router{
		window: window,
		state:  state,
	}

	window.SetContent(router.buildScreen("A1"))
	window.ShowAndRun()
}

func dataDirectory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".", err
	}
	dir := filepath.Join(home, ".siklus")
	return dir, os.MkdirAll(dir, 0700)
}

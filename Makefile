# Makefile untuk membangun SIKLUS Android App dengan Golang Fyne
# Prasyarat:
#   - Go 1.21+
#   - Android NDK r23+
#   - Android SDK (Build Tools 34)
#   - fyne CLI: go install fyne.io/fyne/v2/cmd/fyne@latest
#   - Set environment: ANDROID_NDK_HOME, ANDROID_HOME

APP_ID     = com.siklus.app
APP_NAME   = SIKLUS
VERSION    = 1.0.0
MAIN_PKG   = ./cmd/siklus

# Android settings
MIN_SDK    = 21
TARGET_SDK = 34
# KEYSTORE  = siklus-release.jks  # uncomment untuk release signing

.PHONY: all build-android build-desktop test clean tidy

## Default: build untuk desktop (dev mode)
all: build-desktop

## Build APK untuk Android
build-android:
	@echo "🤖 Building SIKLUS Android APK..."
	@echo "Memastikan fyne CLI tersedia..."
	go install fyne.io/fyne/v2/cmd/fyne@latest
	@echo "Building..."
	fyne package \
		-os android \
		-appID $(APP_ID) \
		-name "$(APP_NAME)" \
		-appVersion $(VERSION) \
		-src $(MAIN_PKG)
	@echo "✅ APK berhasil dibuat: $(APP_NAME).apk"

## Build AAB (Android App Bundle) untuk Play Store
build-aab:
	@echo "📦 Building SIKLUS Android App Bundle..."
	fyne package \
		-os android \
		-appID $(APP_ID) \
		-name "$(APP_NAME)" \
		-appVersion $(VERSION) \
		-src $(MAIN_PKG) \
		-tags release

## Install ke device yang terhubung (via ADB)
install:
	@echo "📱 Installing SIKLUS ke Android device..."
	fyne package \
		-os android \
		-appID $(APP_ID) \
		-name "$(APP_NAME)" \
		-src $(MAIN_PKG)
	adb install -r $(APP_NAME).apk
	@echo "✅ Terinstall! Menjalankan app..."
	adb shell am start -n $(APP_ID)/.GoNativeActivity

## Build untuk desktop (Windows/Linux/macOS) — untuk development
build-desktop:
	@echo "🖥️  Building SIKLUS Desktop (dev mode)..."
	go build -v -o siklus_dev $(MAIN_PKG)
	@echo "✅ Binary: ./siklus_dev"

## Jalankan di desktop untuk testing cepat
run:
	go run $(MAIN_PKG)/...

## Jalankan unit tests
test:
	@echo "🧪 Running tests..."
	go test ./... -v -cover

## Test hanya analysis engine
test-analysis:
	go test ./internal/analysis/... -v -cover

## Update Go modules
tidy:
	go mod tidy
	go mod download

## Clean build artifacts
clean:
	rm -f siklus_dev *.apk *.aab
	go clean

## Generate dependency graph
deps:
	go list -m all

## Lint (opsional, butuh golangci-lint)
lint:
	golangci-lint run ./...

## Check fyne doctor (diagnosa environment)
doctor:
	fyne doctor

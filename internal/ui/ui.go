// Package ui builds the Fyne window and system tray icon.
package ui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"webspool/internal/printer"
	"webspool/internal/urlhandler"
)

// App wraps the Fyne application and main window.
type App struct {
	fyneApp fyne.App
	window  fyne.Window

	// Log entries shown in the job list.
	logData binding.StringList
	logMu   sync.Mutex

	// Settings fields (bound to printer.Config at save time).
	foxitEntry   *widget.Entry
	printerEntry *widget.Entry
}

// NewApp creates and configures the application but does not run it yet.
func NewApp() *App {
	fyneApp := app.NewWithID("com.yourcompany.webspool")
	w := fyneApp.NewWindow("WebSpool")
	w.Resize(fyne.NewSize(560, 400))
	w.SetFixedSize(false)

	ui := &App{
		fyneApp: fyneApp,
		window:  w,
		logData: binding.NewStringList(),
	}

	ui.build()

	// Handle URLs delivered via Apple Event (macOS) or protocol launch (Windows)
	urlhandler.Register(func(u string) {
		ui.HandleURL(u)
	})

	return ui
}

// Run shows the window and starts the Fyne event loop. Blocks until quit.
func (a *App) Run() {
	a.window.ShowAndRun()
}

// HandleURL is called (from any goroutine) when a webspool:// URL arrives.
func (a *App) HandleURL(rawURL string) {
	a.appendLog("→ Received: " + rawURL)

	go func() {
		fileURL := strings.TrimPrefix(rawURL, "webspool://")
		if !strings.HasPrefix(fileURL, "http") {
			fileURL = "https://" + fileURL
		}

		// Import here to avoid circular dependency — call through main package.
		// We use a small inline approach: import downloader + printer directly.
		processURL(rawURL, a.appendLog)
	}()
}

func (a *App) appendLog(msg string) {
	a.logMu.Lock()
	defer a.logMu.Unlock()
	ts := time.Now().Format("15:04:05")
	_ = a.logData.Append(fmt.Sprintf("[%s] %s", ts, msg))
}

// build constructs all widgets and layouts.
func (a *App) build() {
	// --- Settings tab ---
	a.foxitEntry = widget.NewEntry()
	a.foxitEntry.SetPlaceHolder("Leave blank for platform default (SumatraPDF / lpr)")

	a.printerEntry = widget.NewEntry()
	a.printerEntry.SetPlaceHolder("Leave blank for system default printer")

	saveBtn := widget.NewButtonWithIcon("Save Settings", theme.DocumentSaveIcon(), func() {
		printer.SetConfig(printer.Config{
			FoxitPath:   strings.TrimSpace(a.foxitEntry.Text),
			PrinterName: strings.TrimSpace(a.printerEntry.Text),
		})
		a.appendLog("Settings saved.")
	})

	settingsTab := container.NewVBox(
		widget.NewLabel("Foxit Reader path (optional):"),
		a.foxitEntry,
		widget.NewLabel("Printer name (optional):"),
		a.printerEntry,
		layout.NewSpacer(),
		saveBtn,
	)

	// --- Log tab ---
	logList := widget.NewListWithData(
		a.logData,
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(i binding.DataItem, o fyne.CanvasObject) {
			s, _ := i.(binding.String).Get()
			o.(*widget.Label).SetText(s)
		},
	)

	clearBtn := widget.NewButtonWithIcon("Clear Log", theme.DeleteIcon(), func() {
		a.logMu.Lock()
		defer a.logMu.Unlock()
		_ = a.logData.Set([]string{})
	})

	logTab := container.NewBorder(nil, clearBtn, nil, nil, logList)

	// --- Tabs ---
	tabs := container.NewAppTabs(
		container.NewTabItem("Log", logTab),
		container.NewTabItem("Settings", container.NewPadded(settingsTab)),
	)

	a.window.SetContent(tabs)

	// Intercept close → hide to tray instead of quitting.
	a.window.SetCloseIntercept(func() {
		a.window.Hide()
	})

	// --- System tray (desktop only) ---
	if desk, ok := a.fyneApp.(desktop.App); ok {
		menu := fyne.NewMenu("Webspool",
			fyne.NewMenuItem("Open Webspool", func() {
				a.window.Show()
				a.window.RequestFocus()
			}),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", func() {
				a.fyneApp.Quit()
			}),
		)
		desk.SetSystemTrayMenu(menu)
		// Use Fyne's built-in document icon as a stand-in;
		// replace with your own 256×256 PNG via desk.SetSystemTrayIcon().
		desk.SetSystemTrayIcon(theme.DocumentIcon())
	}

	a.appendLog("Webspool started. Waiting for webspool:// links…")
}
package tray

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"copilot-quota-tray/internal/auth"
	"copilot-quota-tray/internal/github"
	"copilot-quota-tray/internal/icon"
	"copilot-quota-tray/internal/notify"
	"copilot-quota-tray/internal/popup"

	"github.com/energye/systray"
)

const (
	pollInterval       = 2 * time.Minute
	notifyThreshold25  = 25.0
	notifyThreshold50  = 50.0
	notifyThreshold75  = 75.0
	notifyThreshold90  = 90.0
	notifyThreshold100 = 100.0
)

// App is the main tray application
type App struct {
	authManager *auth.Manager
	ghClient    *github.Client
	username    string
	summary     *github.CopilotUsageSummary
	popup       *popup.Popup

	mu              sync.RWMutex
	authenticated   bool
	lastNotifyLevel float64
	lastNotifyMonth time.Month
	pollTicker      *time.Ticker
	stopChan        chan struct{}
	cleanupOnce     sync.Once
}

// New creates a new tray app
func New() *App {
	return &App{
		authManager:     auth.NewManager(),
		stopChan:        make(chan struct{}),
		lastNotifyLevel: 0,
		lastNotifyMonth: time.Now().UTC().Month(),
	}
}

// Run starts the tray application
func (a *App) Run() {
	systray.Run(a.onReady, a.onExit)
}

func (a *App) onReady() {
	systray.SetIcon(icon.CreateDefaultIcon())
	systray.SetTitle("Copilot Quota")
	systray.SetTooltip("GitHub Copilot Quota Monitor")

	// Minimal right-click menu
	mQuit := systray.AddMenuItem("Quit", "Quit the application")
	mQuit.Click(func() {
		a.cleanup()
		systray.Quit()
	})

	// Left-click: toggle the popup
	systray.SetOnClick(func(menu systray.IMenu) {
		if a.popup != nil {
			a.popup.Toggle()
		}
	})

	// Right-click: show context menu
	systray.SetOnRClick(func(menu systray.IMenu) {
		if menu != nil {
			menu.ShowMenu()
		}
	})

	// Create popup window
	log.Printf("[tray] Creating popup window...")
	a.popup = popup.New()
	log.Printf("[tray] Popup created")

	// Wire up callbacks
	a.popup.OnRefresh = func() { a.refreshData() }
	a.popup.OnLoginPAT = func(pat string) { a.loginWithPAT(pat) }
	a.popup.OnLogout = func() { a.logout() }
	a.popup.OnOpenGitHub = func() { openBrowser("https://github.com/settings/billing") }
	a.popup.OnOpenURL = func(url string) { openBrowser(url) }

	// Try to load existing token
	go a.tryAutoLogin()
}

func (a *App) tryAutoLogin() {
	token, err := a.authManager.LoadToken()
	if err != nil {
		log.Printf("No stored token found: %v", err)
		a.popup.SetAuthState("disconnected")
		systray.SetTooltip("Copilot Quota - Click to connect")
		return
	}

	username, err := a.authManager.ValidateToken(token)
	if err != nil {
		log.Printf("Stored token invalid: %v", err)
		a.authManager.DeleteToken()
		a.popup.SetAuthState("disconnected")
		a.popup.SetAuthError("Stored token expired or invalid")
		return
	}

	a.mu.Lock()
	a.authenticated = true
	a.username = username
	a.ghClient = github.NewClient(token.AccessToken)
	a.mu.Unlock()

	a.popup.SetAuthState("connected")
	a.refreshData()
	a.startPolling()
}

func (a *App) loginWithPAT(pat string) {
	token := auth.CreateTokenFromPAT(pat)

	username, err := a.authManager.ValidateToken(token)
	if err != nil {
		log.Printf("[tray] PAT validation failed: %v", err)
		a.popup.SetAuthState("disconnected")
		a.popup.SetAuthError(fmt.Sprintf("Invalid token: %v", err))
		return
	}

	if err := a.authManager.SaveToken(token); err != nil {
		log.Printf("[tray] Warning: failed to save token: %v", err)
	}

	a.mu.Lock()
	a.authenticated = true
	a.username = username
	a.ghClient = github.NewClient(token.AccessToken)
	a.mu.Unlock()

	a.popup.SetAuthError("")
	a.popup.SetAuthState("connected")
	a.refreshData()
	a.startPolling()

	notify.Send("Copilot Quota - Connected", fmt.Sprintf("Connected as %s", username))
}

func (a *App) logout() {
	a.stopPolling()

	a.mu.Lock()
	a.authenticated = false
	a.username = ""
	a.ghClient = nil
	a.summary = nil
	a.lastNotifyLevel = 0
	a.mu.Unlock()

	a.authManager.DeleteToken()

	a.popup.SetAuthError("")
	a.popup.SetAuthState("disconnected")
	a.popup.Update(nil)
	systray.SetIcon(icon.CreateDefaultIcon())
	systray.SetTooltip("Copilot Quota - Not Connected")
}

func (a *App) refreshData() {
	a.mu.RLock()
	client := a.ghClient
	a.mu.RUnlock()

	if client == nil {
		return
	}

	a.checkMonthReset()

	summary, err := client.GetCopilotUsageSummary()
	if err != nil {
		log.Printf("Failed to refresh data: %v", err)
		return
	}

	a.mu.Lock()
	a.summary = summary
	a.mu.Unlock()

	a.popup.Update(summary)

	systray.SetIcon(icon.CreateTrayIcon(summary.PremiumPercent))
	tooltip := fmt.Sprintf("Copilot: %.1f%% (%d/%d) | %d days left",
		summary.PremiumPercent, summary.PremiumUsed, summary.PremiumLimit, summary.DaysRemaining)
	if summary.IsOverage {
		tooltip += fmt.Sprintf(" | OVER by %d!", summary.Overage)
	}
	systray.SetTooltip(tooltip)

	a.checkAndNotify(summary)
}

func (a *App) checkMonthReset() {
	currentMonth := time.Now().UTC().Month()
	a.mu.Lock()
	if currentMonth != a.lastNotifyMonth {
		log.Printf("New month detected (%v -> %v), resetting notification levels", a.lastNotifyMonth, currentMonth)
		a.lastNotifyLevel = 0
		a.lastNotifyMonth = currentMonth
	}
	a.mu.Unlock()
}

func (a *App) checkAndNotify(s *github.CopilotUsageSummary) {
	a.mu.Lock()
	lastLevel := a.lastNotifyLevel
	a.mu.Unlock()

	pct := s.PremiumPercent
	var newLevel float64
	var shouldNotify bool
	var title, message string

	switch {
	case pct >= notifyThreshold100 && lastLevel < notifyThreshold100:
		newLevel = notifyThreshold100
		shouldNotify = true
		title = "Copilot Quota - LIMIT REACHED!"
		if s.IsOverage {
			message = fmt.Sprintf("You have used %d/%d premium requests (%.1f%%)!\n%d requests over your limit.\nOverage charges may apply.",
				s.PremiumUsed, s.PremiumLimit, pct, s.Overage)
		} else {
			message = fmt.Sprintf("You have used all %d premium requests.\nLimited to base models until reset.\nResets %s.",
				s.PremiumLimit, s.ResetDate.Format("Jan 2"))
		}
	case pct >= notifyThreshold90 && lastLevel < notifyThreshold90:
		newLevel = notifyThreshold90
		shouldNotify = true
		title = "Copilot Quota - 90% Used!"
		remaining := s.PremiumLimit - s.PremiumUsed
		message = fmt.Sprintf("Warning: %d/%d requests used (%.1f%%).\nOnly %d remaining! %d days until reset.",
			s.PremiumUsed, s.PremiumLimit, pct, remaining, s.DaysRemaining)
	case pct >= notifyThreshold75 && lastLevel < notifyThreshold75:
		newLevel = notifyThreshold75
		shouldNotify = true
		title = "Copilot Quota - 75% Used"
		remaining := s.PremiumLimit - s.PremiumUsed
		message = fmt.Sprintf("%d/%d requests (%.1f%%). %d left, ~%.0f/day budget. Resets %s.",
			s.PremiumUsed, s.PremiumLimit, pct, remaining, s.DailyBudget, s.ResetDate.Format("Jan 2"))
	case pct >= notifyThreshold50 && lastLevel < notifyThreshold50:
		newLevel = notifyThreshold50
		shouldNotify = true
		title = "Copilot Quota - 50% Used"
		message = fmt.Sprintf("Halfway: %d/%d requests. %d days remaining.",
			s.PremiumUsed, s.PremiumLimit, s.DaysRemaining)
	case pct >= notifyThreshold25 && lastLevel < notifyThreshold25:
		newLevel = notifyThreshold25
		shouldNotify = true
		title = "Copilot Quota Update"
		message = fmt.Sprintf("%d/%d requests used (%.1f%%). %d days remaining.",
			s.PremiumUsed, s.PremiumLimit, pct, s.DaysRemaining)
	}

	if shouldNotify {
		a.mu.Lock()
		a.lastNotifyLevel = newLevel
		a.mu.Unlock()

		if err := notify.Send(title, message); err != nil {
			log.Printf("Failed to send notification: %v", err)
		}
	}
}

func (a *App) startPolling() {
	a.mu.Lock()
	if a.pollTicker != nil {
		a.pollTicker.Stop()
	}
	ticker := time.NewTicker(pollInterval)
	a.pollTicker = ticker
	a.mu.Unlock()

	go func() {
		for {
			select {
			case <-ticker.C:
				a.refreshData()
			case <-a.stopChan:
				return
			}
		}
	}()

	log.Printf("Started polling every %v", pollInterval)
}

func (a *App) stopPolling() {
	a.mu.Lock()
	if a.pollTicker != nil {
		a.pollTicker.Stop()
		a.pollTicker = nil
	}
	a.mu.Unlock()
}

func (a *App) cleanup() {
	a.cleanupOnce.Do(func() {
		a.stopPolling()
		if a.popup != nil {
			a.popup.Destroy()
		}
		close(a.stopChan)
	})
}

func (a *App) onExit() {
	log.Println("Copilot Quota Tray exiting")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("Failed to open browser: %v", err)
	}
}

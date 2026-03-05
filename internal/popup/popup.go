package popup

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"copilot-quota-tray/internal/github"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	registerClassExW    = user32.NewProc("RegisterClassExW")
	createWindowExW     = user32.NewProc("CreateWindowExW")
	showWindow          = user32.NewProc("ShowWindow")
	defWindowProcW      = user32.NewProc("DefWindowProcW")
	getMessageW         = user32.NewProc("GetMessageW")
	translateMessage    = user32.NewProc("TranslateMessage")
	dispatchMessageW    = user32.NewProc("DispatchMessageW")
	postMessageW        = user32.NewProc("PostMessageW")
	setWindowPos        = user32.NewProc("SetWindowPos")
	getCursorPos        = user32.NewProc("GetCursorPos")
	monitorFromPoint    = user32.NewProc("MonitorFromPoint")
	getMonitorInfoW     = user32.NewProc("GetMonitorInfoW")
	beginPaint          = user32.NewProc("BeginPaint")
	endPaint            = user32.NewProc("EndPaint")
	invalidateRect      = user32.NewProc("InvalidateRect")
	setTimer            = user32.NewProc("SetTimer")
	killTimer           = user32.NewProc("KillTimer")
	loadCursorW         = user32.NewProc("LoadCursorW")
	setCursor           = user32.NewProc("SetCursor")
	trackMouseEvent     = user32.NewProc("TrackMouseEvent")
	isWindowVisible     = user32.NewProc("IsWindowVisible")
	postQuitMessage     = user32.NewProc("PostQuitMessage")
	setFocus            = user32.NewProc("SetFocus")
	getWindowTextW      = user32.NewProc("GetWindowTextW")
	getWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	sendMessageW        = user32.NewProc("SendMessageW")
	setWindowTextW      = user32.NewProc("SetWindowTextW")
	getParent           = user32.NewProc("GetParent")
	setWindowLongPtrW   = user32.NewProc("SetWindowLongPtrW")
	getWindowLongPtrW   = user32.NewProc("GetWindowLongPtrW")

	createFontIndirectW = gdi32.NewProc("CreateFontIndirectW")
	selectObject        = gdi32.NewProc("SelectObject")
	deleteObject        = gdi32.NewProc("DeleteObject")
	setBkMode           = gdi32.NewProc("SetBkMode")
	setTextColor        = gdi32.NewProc("SetTextColor")
	createSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	fillRect            = user32.NewProc("FillRect")
	drawTextW           = user32.NewProc("DrawTextW")
	createPen           = gdi32.NewProc("CreatePen")
	roundRect           = gdi32.NewProc("RoundRect")
	createRoundRectRgn  = gdi32.NewProc("CreateRoundRectRgn")
	setWindowRgn        = user32.NewProc("SetWindowRgn")
	getStockObject      = gdi32.NewProc("GetStockObject")
	setBkColor          = gdi32.NewProc("SetBkColor")
)

const (
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExNoActivate = 0x08000000
	wsPopup        = 0x80000000
	wsClipChildren = 0x02000000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsBorder       = 0x00800000
	wsTabStop      = 0x00010000

	esLeft        = 0x0000
	esAutoHScroll = 0x0080
	esPassword    = 0x0020

	swHide = 0
	swShow = 5

	swpNoActivate = 0x0010
	swpShowWindow = 0x0040

	hwndTopMost = ^uintptr(0) // -1

	wmPaint        = 0x000F
	wmDestroy      = 0x0002
	wmTimer        = 0x0113
	wmLButtonDown  = 0x0201
	wmMouseMove    = 0x0200
	wmMouseLeave   = 0x02A3
	wmUser         = 0x0400
	wmCommand      = 0x0111
	wmCtlColorEdit = 0x0133
	wmSetFont      = 0x0030

	wmShowPopup = wmUser + 1
	wmHidePopup = wmUser + 2
	wmDoLogin   = wmUser + 3

	idAutoHideTimer = 1
	idEditControl   = 100

	transparent  = 1
	dtCenter     = 0x01
	dtVCenter    = 0x04
	dtSingleLine = 0x20
	dtLeft       = 0x00
	dtWordBreak  = 0x10
	dtNoPrefix   = 0x00000800

	monitorDefaultToNearest = 2

	psSolid   = 0
	nullBrush = 5

	gwlStyle = -16
)

func rgb(r, g, b byte) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16
}

type POINT struct {
	X, Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type MONITORINFO struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type LOGFONT struct {
	LfHeight         int32
	LfWidth          int32
	LfEscapement     int32
	LfOrientation    int32
	LfWeight         int32
	LfItalic         byte
	LfUnderline      byte
	LfStrikeOut      byte
	LfCharSet        byte
	LfOutPrecision   byte
	LfClipPrecision  byte
	LfQuality        byte
	LfPitchAndFamily byte
	LfFaceName       [32]uint16
}

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

// Button represents a clickable button in the popup
type Button struct {
	Label   string
	Rect    RECT
	Hover   bool
	Visible bool
}

// Popup is the stats popup window
type Popup struct {
	hwnd     uintptr
	hwndEdit uintptr // Win32 Edit control for PAT input
	ready    chan struct{}
	mu       sync.RWMutex

	// Content
	summary   *github.CopilotUsageSummary
	authState string // "disconnected", "validating", "connected"
	authError string // error message to display

	// Buttons
	buttons    []*Button
	btnRefresh *Button
	btnLogin   *Button
	btnLogout  *Button
	btnOpenGH  *Button
	btnLink    *Button // clickable link to create PAT
	btnClose   *Button // close button (hides popup)

	// Callbacks
	OnRefresh    func()
	OnLoginPAT   func(pat string)
	OnLogout     func()
	OnOpenGitHub func()
	OnOpenURL    func(url string)

	// Fonts (created on popup thread)
	fontTitle  uintptr
	fontNormal uintptr
	fontSmall  uintptr
	fontBold   uintptr
	fontEdit   uintptr

	// Brushes for edit control
	editBgBrush uintptr

	// Window dimensions
	width  int32
	height int32
}

const patCreateURL = "https://github.com/settings/personal-access-tokens/new"

// New creates a new popup and starts its message loop on a dedicated OS thread.
func New() *Popup {
	log.Printf("[popup] New() called")
	p := &Popup{
		width:     360,
		height:    500,
		authState: "disconnected",
		ready:     make(chan struct{}),
	}

	p.btnRefresh = &Button{Label: "Refresh"}
	p.btnLogin = &Button{Label: "Sign In"}
	p.btnLogout = &Button{Label: "Sign Out"}
	p.btnOpenGH = &Button{Label: "Open Billing"}
	p.btnLink = &Button{Label: "Create token on GitHub ->"}
	p.btnClose = &Button{Label: "\u00D7"} // × symbol

	p.buttons = []*Button{
		p.btnClose, p.btnRefresh, p.btnLogin, p.btnLogout, p.btnOpenGH, p.btnLink,
	}

	log.Printf("[popup] Launching popup thread goroutine...")
	go p.runThread()
	return p
}

// runThread is the dedicated OS thread for the popup window.
func (p *Popup) runThread() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	log.Printf("[popup] runThread: OS thread locked, creating window...")

	if err := p.createWindow(); err != nil {
		log.Printf("[popup] runThread: FAILED to create window: %v", err)
		close(p.ready)
		return
	}

	log.Printf("[popup] runThread: window created, hwnd=0x%X", p.hwnd)

	p.createFonts()
	p.editBgBrush, _, _ = createSolidBrush.Call(uintptr(rgb(50, 50, 60)))
	close(p.ready)
	log.Printf("[popup] runThread: ready channel closed, entering message loop")

	// Message loop
	var msg MSG
	for {
		ret, _, _ := getMessageW.Call(
			uintptr(unsafe.Pointer(&msg)),
			0, 0, 0,
		)
		if ret == 0 || ret == ^uintptr(0) {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	log.Printf("[popup] runThread: message loop ended")
}

func (p *Popup) createWindow() error {
	className, _ := syscall.UTF16PtrFromString("CopilotQuotaPopup")

	wndProc := syscall.NewCallback(p.wndProc)

	wcx := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         0x0003, // CS_HREDRAW | CS_VREDRAW
		LpfnWndProc:   wndProc,
		LpszClassName: className,
	}

	brush, _, _ := createSolidBrush.Call(uintptr(rgb(30, 30, 35)))
	wcx.HbrBackground = brush

	r, _, err := registerClassExW.Call(uintptr(unsafe.Pointer(&wcx)))
	if r == 0 {
		return fmt.Errorf("RegisterClassExW failed: %v", err)
	}

	hwnd, _, err := createWindowExW.Call(
		uintptr(wsExTopmost|wsExToolWindow|wsExNoActivate),
		uintptr(unsafe.Pointer(className)),
		0,
		uintptr(wsPopup|wsClipChildren),
		0, 0, uintptr(p.width), uintptr(p.height),
		0, 0, 0, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %v", err)
	}
	p.hwnd = hwnd

	rgn, _, _ := createRoundRectRgn.Call(0, 0, uintptr(p.width), uintptr(p.height), 12, 12)
	if rgn != 0 {
		setWindowRgn.Call(hwnd, rgn, 1)
	}

	// Create the Edit control for PAT input (hidden initially, positioned later)
	editClass, _ := syscall.UTF16PtrFromString("EDIT")
	editStyle := uintptr(wsChild | wsBorder | esLeft | esAutoHScroll | esPassword | wsTabStop)
	hwndEdit, _, _ := createWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(editClass)),
		0,
		editStyle,
		20, 240, uintptr(p.width-40), 28,
		hwnd,
		idEditControl,
		0, 0,
	)
	p.hwndEdit = hwndEdit
	log.Printf("[popup] createWindow: edit control hwnd=0x%X", hwndEdit)

	return nil
}

func (p *Popup) createFonts() {
	p.fontTitle = p.makeFont("Segoe UI", -18, 700)
	p.fontNormal = p.makeFont("Segoe UI", -14, 400)
	p.fontSmall = p.makeFont("Segoe UI", -12, 400)
	p.fontBold = p.makeFont("Segoe UI", -14, 600)
	p.fontEdit = p.makeFont("Consolas", -14, 400)

	// Set font on edit control
	if p.hwndEdit != 0 {
		sendMessageW.Call(p.hwndEdit, wmSetFont, p.fontEdit, 1)
	}
}

func (p *Popup) makeFont(face string, height, weight int32) uintptr {
	lf := LOGFONT{LfHeight: height, LfWeight: weight, LfQuality: 5}
	faceUTF16, _ := syscall.UTF16FromString(face)
	copy(lf.LfFaceName[:], faceUTF16)
	h, _, _ := createFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

// Show positions and shows the popup near the system tray.
func (p *Popup) Show() {
	<-p.ready
	if p.hwnd == 0 {
		return
	}
	postMessageW.Call(p.hwnd, wmShowPopup, 0, 0)
}

// Hide hides the popup.
func (p *Popup) Hide() {
	<-p.ready
	if p.hwnd == 0 {
		return
	}
	postMessageW.Call(p.hwnd, wmHidePopup, 0, 0)
}

// Toggle shows or hides the popup.
func (p *Popup) Toggle() {
	<-p.ready
	if p.hwnd == 0 {
		return
	}
	r, _, _ := isWindowVisible.Call(p.hwnd)
	if r != 0 {
		postMessageW.Call(p.hwnd, wmHidePopup, 0, 0)
	} else {
		postMessageW.Call(p.hwnd, wmShowPopup, 0, 0)
	}
}

// Update refreshes the popup content with new data.
func (p *Popup) Update(summary *github.CopilotUsageSummary) {
	p.mu.Lock()
	p.summary = summary
	p.mu.Unlock()
	<-p.ready
	if p.hwnd != 0 {
		invalidateRect.Call(p.hwnd, 0, 1)
	}
}

// SetAuthState sets the authentication state for display.
func (p *Popup) SetAuthState(state string) {
	p.mu.Lock()
	p.authState = state
	p.mu.Unlock()
	<-p.ready
	if p.hwnd != 0 {
		invalidateRect.Call(p.hwnd, 0, 1)
	}
}

// SetAuthError sets an error message to display on the login screen.
func (p *Popup) SetAuthError(errMsg string) {
	p.mu.Lock()
	p.authError = errMsg
	p.mu.Unlock()
	<-p.ready
	if p.hwnd != 0 {
		invalidateRect.Call(p.hwnd, 0, 1)
	}
}

// Destroy cleans up the popup window.
func (p *Popup) Destroy() {
	<-p.ready
	if p.hwnd != 0 {
		postMessageW.Call(p.hwnd, 0x0010, 0, 0) // WM_CLOSE
	}
	for _, f := range []uintptr{p.fontTitle, p.fontNormal, p.fontSmall, p.fontBold, p.fontEdit} {
		if f != 0 {
			deleteObject.Call(f)
		}
	}
	if p.editBgBrush != 0 {
		deleteObject.Call(p.editBgBrush)
	}
}

// getEditText reads the text from the Edit control.
func (p *Popup) getEditText() string {
	if p.hwndEdit == 0 {
		return ""
	}
	length, _, _ := getWindowTextLength.Call(p.hwndEdit)
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	getWindowTextW.Call(p.hwndEdit, uintptr(unsafe.Pointer(&buf[0])), uintptr(length+1))
	return syscall.UTF16ToString(buf)
}

// clearEditText empties the Edit control.
func (p *Popup) clearEditText() {
	if p.hwndEdit == 0 {
		return
	}
	empty, _ := syscall.UTF16PtrFromString("")
	setWindowTextW.Call(p.hwndEdit, uintptr(unsafe.Pointer(empty)))
}

// -----------------------------------------------------------------------
// Window procedure (runs on the popup's dedicated OS thread)
// -----------------------------------------------------------------------

func (p *Popup) wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmPaint:
		p.onPaint(hwnd)
		return 0

	case wmLButtonDown:
		x := int32(lParam & 0xFFFF)
		y := int32((lParam >> 16) & 0xFFFF)
		p.onMouseClick(x, y)
		setTimer.Call(p.hwnd, idAutoHideTimer, 30000, 0)
		return 0

	case wmMouseMove:
		x := int32(lParam & 0xFFFF)
		y := int32((lParam >> 16) & 0xFFFF)
		p.onMouseMove(x, y)
		tme := TRACKMOUSEEVENT{
			CbSize:    uint32(unsafe.Sizeof(TRACKMOUSEEVENT{})),
			DwFlags:   0x02, // TME_LEAVE
			HwndTrack: hwnd,
		}
		trackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
		setTimer.Call(p.hwnd, idAutoHideTimer, 30000, 0)
		return 0

	case wmMouseLeave:
		p.clearHover()
		return 0

	case wmTimer:
		if wParam == idAutoHideTimer {
			// Don't auto-hide if the edit control has focus or text
			if p.getEditText() != "" {
				return 0
			}
			p.hideNow()
		}
		return 0

	case wmCtlColorEdit:
		// Dark theme for the edit control
		hdc := wParam
		setTextColor.Call(hdc, uintptr(rgb(230, 230, 235)))
		setBkColor.Call(hdc, uintptr(rgb(50, 50, 60)))
		return p.editBgBrush

	case wmCommand:
		// Handle edit control notifications if needed
		return 0

	case wmShowPopup:
		p.showNow()
		return 0

	case wmHidePopup:
		p.hideNow()
		return 0

	case wmDoLogin:
		p.doLogin()
		return 0

	case wmDestroy:
		postQuitMessage.Call(0)
		return 0
	}

	r, _, _ := defWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (p *Popup) showNow() {
	var pt POINT
	getCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

	hMon, _, _ := monitorFromPoint.Call(uintptr(pt.X), uintptr(pt.Y), monitorDefaultToNearest)
	mi := MONITORINFO{CbSize: uint32(unsafe.Sizeof(MONITORINFO{}))}
	getMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	workArea := mi.RcWork

	// Fallback if workArea is zero
	if workArea.Right == 0 && workArea.Bottom == 0 {
		spi := user32.NewProc("SystemParametersInfoW")
		var fallbackRect RECT
		r, _, _ := spi.Call(0x0030, 0, uintptr(unsafe.Pointer(&fallbackRect)), 0)
		if r != 0 && (fallbackRect.Right > 0 || fallbackRect.Bottom > 0) {
			workArea = fallbackRect
		} else {
			workArea = RECT{0, 0, 1920, 1040}
		}
	}

	x := workArea.Right - p.width - 12
	y := workArea.Bottom - p.height - 12

	setWindowPos.Call(p.hwnd, hwndTopMost,
		uintptr(x), uintptr(y), uintptr(p.width), uintptr(p.height),
		swpNoActivate|swpShowWindow)
	showWindow.Call(p.hwnd, swShow)
	invalidateRect.Call(p.hwnd, 0, 1)

	// Show/hide edit control based on auth state
	p.mu.RLock()
	state := p.authState
	p.mu.RUnlock()
	if state == "disconnected" {
		showWindow.Call(p.hwndEdit, swShow)
	}

	setTimer.Call(p.hwnd, idAutoHideTimer, 30000, 0)
}

func (p *Popup) hideNow() {
	killTimer.Call(p.hwnd, idAutoHideTimer)
	showWindow.Call(p.hwnd, swHide)
	showWindow.Call(p.hwndEdit, swHide)
}

// doLogin reads the PAT from the edit control and triggers the login callback.
// This runs on the popup's OS thread.
func (p *Popup) doLogin() {
	pat := p.getEditText()
	if pat == "" {
		p.mu.Lock()
		p.authError = "Please enter a token"
		p.mu.Unlock()
		invalidateRect.Call(p.hwnd, 0, 1)
		return
	}

	// Trim whitespace
	pat = trimSpace(pat)
	if pat == "" {
		p.mu.Lock()
		p.authError = "Please enter a token"
		p.mu.Unlock()
		invalidateRect.Call(p.hwnd, 0, 1)
		return
	}

	// Hide edit, clear error, show validating
	showWindow.Call(p.hwndEdit, swHide)
	p.mu.Lock()
	p.authState = "validating"
	p.authError = ""
	p.mu.Unlock()
	invalidateRect.Call(p.hwnd, 0, 1)

	if p.OnLoginPAT != nil {
		go p.OnLoginPAT(pat)
	}
}

// -----------------------------------------------------------------------
// Painting
// -----------------------------------------------------------------------

func (p *Popup) onPaint(hwnd uintptr) {
	var ps PAINTSTRUCT
	hdc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer endPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	setBkMode.Call(hdc, transparent)

	p.mu.RLock()
	summary := p.summary
	authState := p.authState
	authError := p.authError
	p.mu.RUnlock()

	// Background
	bgRect := RECT{0, 0, p.width, p.height}
	bgBrush, _, _ := createSolidBrush.Call(uintptr(rgb(30, 30, 35)))
	fillRect.Call(hdc, uintptr(unsafe.Pointer(&bgRect)), bgBrush)
	deleteObject.Call(bgBrush)

	y := int32(0)

	// Header
	headerRect := RECT{0, 0, p.width, 44}
	headerBrush, _, _ := createSolidBrush.Call(uintptr(rgb(40, 40, 50)))
	fillRect.Call(hdc, uintptr(unsafe.Pointer(&headerRect)), headerBrush)
	deleteObject.Call(headerBrush)

	p.drawText(hdc, "Copilot Quota Monitor", RECT{16, 10, p.width - 40, 40},
		p.fontTitle, rgb(230, 230, 235), dtLeft|dtSingleLine|dtNoPrefix)
	y = 44

	p.drawSep(hdc, y)
	y++

	// Reset button visibility
	for _, b := range p.buttons {
		b.Visible = false
	}

	// Close button (top-right corner of header, always visible)
	p.btnClose.Visible = true
	p.btnClose.Rect = RECT{p.width - 36, 4, p.width - 4, 40}
	closeColor := rgb(160, 160, 170)
	if p.btnClose.Hover {
		closeColor = rgb(255, 255, 255)
	}
	p.drawText(hdc, p.btnClose.Label, p.btnClose.Rect,
		p.fontTitle, closeColor, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)

	switch authState {
	case "connected":
		y = p.paintConnected(hdc, y, summary)
	case "validating":
		y = p.paintValidating(hdc, y)
	default:
		y = p.paintDisconnected(hdc, y, authError)
	}
}

func (p *Popup) paintConnected(hdc uintptr, y int32, s *github.CopilotUsageSummary) int32 {
	if s == nil {
		p.drawText(hdc, "Loading...", RECT{16, y + 16, p.width - 16, y + 36},
			p.fontNormal, rgb(160, 160, 170), dtLeft|dtSingleLine|dtNoPrefix)
		return y + 50
	}

	// Hide the edit control when connected
	showWindow.Call(p.hwndEdit, swHide)

	y += 12

	// Username + plan
	p.drawText(hdc, s.Username, RECT{16, y, p.width - 16, y + 22},
		p.fontBold, rgb(88, 166, 255), dtLeft|dtSingleLine|dtNoPrefix)
	y += 22
	p.drawText(hdc, fmtPlan(s.PlanType), RECT{16, y, p.width - 16, y + 18},
		p.fontSmall, rgb(160, 160, 170), dtLeft|dtSingleLine|dtNoPrefix)
	y += 26

	// Warning if billing data unavailable
	if s.Error != "" {
		p.drawText(hdc, s.Error,
			RECT{16, y, p.width - 16, y + 54},
			p.fontSmall, rgb(255, 193, 7), dtLeft|dtWordBreak|dtNoPrefix)
		y += 58
	} else if (s.PlanType == "unknown" || s.PlanType == "") && s.PremiumUsed == 0 {
		p.drawText(hdc, "Could not read billing data.\nSign out and re-enter a fine-grained\nPAT with \"Plan\" (read) permission.",
			RECT{16, y, p.width - 16, y + 54},
			p.fontSmall, rgb(255, 193, 7), dtLeft|dtWordBreak|dtNoPrefix)
		y += 58
	}

	// Usage bar
	pct := s.PremiumPercent
	if pct > 100 {
		pct = 100
	}
	barL, barR, barH := int32(16), p.width-16, int32(18)
	barBg := RECT{barL, y, barR, y + barH}
	br, _, _ := createSolidBrush.Call(uintptr(rgb(50, 50, 60)))
	fillRect.Call(hdc, uintptr(unsafe.Pointer(&barBg)), br)
	deleteObject.Call(br)

	fillW := int32(float64(barR-barL) * pct / 100)
	if fillW > 0 {
		barFill := RECT{barL, y, barL + fillW, y + barH}
		fc, _, _ := createSolidBrush.Call(uintptr(usageColor(s.PremiumPercent)))
		fillRect.Call(hdc, uintptr(unsafe.Pointer(&barFill)), fc)
		deleteObject.Call(fc)
	}

	p.drawText(hdc, fmt.Sprintf("%.1f%%", s.PremiumPercent),
		RECT{barL, y, barR, y + barH},
		p.fontSmall, rgb(255, 255, 255), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
	y += barH + 12

	// Stat rows
	y = p.statRow(hdc, y, "Premium Used", fmt.Sprintf("%d / %d", s.PremiumUsed, s.PremiumLimit), 0)
	rem := s.PremiumLimit - s.PremiumUsed
	if rem < 0 {
		rem = 0
	}
	y = p.statRow(hdc, y, "Remaining", fmt.Sprintf("%d requests", rem), 0)
	if s.IsOverage {
		y = p.statRow(hdc, y, "OVERAGE", fmt.Sprintf("%d over limit!", s.Overage), rgb(244, 67, 54))
	}
	y = p.statRow(hdc, y, "Daily Budget", fmt.Sprintf("~%.0f/day", s.DailyBudget), 0)
	y = p.statRow(hdc, y, "Resets", s.ResetDate.Format("Jan 2, 2006"), 0)
	y = p.statRow(hdc, y, "Days Left", fmt.Sprintf("%d days", s.DaysRemaining), 0)

	// Orgs
	if len(s.Organizations) > 0 {
		y += 6
		p.drawSep(hdc, y)
		y += 8
		p.drawText(hdc, "Organizations", RECT{16, y, p.width - 16, y + 18},
			p.fontBold, rgb(200, 200, 210), dtLeft|dtSingleLine|dtNoPrefix)
		y += 22
		for _, org := range s.Organizations {
			txt := fmt.Sprintf("%s  (%s, %d/%d seats)", org.Name, org.PlanType, org.ActiveSeats, org.TotalSeats)
			p.drawText(hdc, txt, RECT{24, y, p.width - 16, y + 18},
				p.fontSmall, rgb(160, 160, 170), dtLeft|dtSingleLine|dtNoPrefix)
			y += 20
		}
	}

	// Last updated
	y += 6
	p.drawSep(hdc, y)
	y += 8
	p.drawText(hdc, fmt.Sprintf("Updated %s", s.LastUpdated.Format("15:04:05")),
		RECT{16, y, p.width - 16, y + 16},
		p.fontSmall, rgb(100, 100, 115), dtLeft|dtSingleLine|dtNoPrefix)
	y += 24

	// Buttons row
	btnW, btnH, gap := int32(100), int32(30), int32(8)
	sx := int32(16)

	p.btnRefresh.Visible = true
	p.btnRefresh.Rect = RECT{sx, y, sx + btnW, y + btnH}
	p.drawBtn(hdc, p.btnRefresh, false)

	p.btnOpenGH.Visible = true
	p.btnOpenGH.Rect = RECT{sx + btnW + gap, y, sx + 2*btnW + gap, y + btnH}
	p.drawBtn(hdc, p.btnOpenGH, false)

	p.btnLogout.Visible = true
	p.btnLogout.Rect = RECT{sx + 2*btnW + 2*gap, y, sx + 3*btnW + 2*gap, y + btnH}
	p.drawBtn(hdc, p.btnLogout, false)

	return y + btnH + 8
}

func (p *Popup) paintValidating(hdc uintptr, y int32) int32 {
	y += 60
	p.drawText(hdc, "Validating token...", RECT{16, y, p.width - 16, y + 24},
		p.fontBold, rgb(230, 230, 235), dtCenter|dtSingleLine|dtNoPrefix)
	return y + 60
}

func (p *Popup) paintDisconnected(hdc uintptr, y int32, authError string) int32 {
	y += 20

	p.drawText(hdc, "Connect to GitHub", RECT{16, y, p.width - 16, y + 24},
		p.fontBold, rgb(230, 230, 235), dtCenter|dtSingleLine|dtNoPrefix)
	y += 30

	p.drawText(hdc, "A fine-grained Personal Access Token\nwith \"Plan\" (read) permission is required.",
		RECT{20, y, p.width - 20, y + 44},
		p.fontSmall, rgb(160, 160, 170), dtCenter|dtWordBreak|dtNoPrefix)
	y += 50

	// Steps
	p.drawText(hdc, "1.", RECT{20, y, 38, y + 18}, p.fontSmall, rgb(88, 166, 255), dtLeft|dtSingleLine|dtNoPrefix)
	p.drawText(hdc, "Create a fine-grained token:", RECT{38, y, p.width - 20, y + 18},
		p.fontSmall, rgb(200, 200, 210), dtLeft|dtSingleLine|dtNoPrefix)
	y += 20

	// Clickable link
	p.btnLink.Visible = true
	p.btnLink.Rect = RECT{38, y, p.width - 20, y + 18}
	linkColor := rgb(88, 166, 255)
	if p.btnLink.Hover {
		linkColor = rgb(130, 200, 255)
	}
	linkFont := p.makeFontUnderline("Segoe UI", -12, 400)
	p.drawText(hdc, patCreateURL, p.btnLink.Rect, linkFont, linkColor, dtLeft|dtSingleLine|dtNoPrefix)
	deleteObject.Call(linkFont)
	y += 24

	p.drawText(hdc, "2.", RECT{20, y, 38, y + 18}, p.fontSmall, rgb(88, 166, 255), dtLeft|dtSingleLine|dtNoPrefix)
	p.drawText(hdc, "Under Account permissions,", RECT{38, y, p.width - 20, y + 18},
		p.fontSmall, rgb(200, 200, 210), dtLeft|dtSingleLine|dtNoPrefix)
	y += 18
	p.drawText(hdc, "set \"Plan\" to Read", RECT{38, y, p.width - 20, y + 18},
		p.fontSmall, rgb(200, 200, 210), dtLeft|dtSingleLine|dtNoPrefix)
	y += 24

	p.drawText(hdc, "3.", RECT{20, y, 38, y + 18}, p.fontSmall, rgb(88, 166, 255), dtLeft|dtSingleLine|dtNoPrefix)
	p.drawText(hdc, "Paste the token below:", RECT{38, y, p.width - 20, y + 18},
		p.fontSmall, rgb(200, 200, 210), dtLeft|dtSingleLine|dtNoPrefix)
	y += 24

	// Position the Edit control
	editX, editW, editH := int32(20), p.width-40, int32(28)
	if p.hwndEdit != 0 {
		setWindowPos.Call(p.hwndEdit, 0, uintptr(editX), uintptr(y), uintptr(editW), uintptr(editH), 0)
		showWindow.Call(p.hwndEdit, swShow)
	}
	y += editH + 8

	// Error message
	if authError != "" {
		p.drawText(hdc, authError, RECT{20, y, p.width - 20, y + 18},
			p.fontSmall, rgb(244, 67, 54), dtLeft|dtSingleLine|dtNoPrefix)
		y += 22
	}

	// Sign In button
	btnW, btnH := int32(p.width-40), int32(34)
	sx := int32(20)

	p.btnLogin.Visible = true
	p.btnLogin.Rect = RECT{sx, y, sx + btnW, y + btnH}
	p.drawBtn(hdc, p.btnLogin, true)
	y += btnH + 16

	return y
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

func (p *Popup) makeFontUnderline(face string, height, weight int32) uintptr {
	lf := LOGFONT{LfHeight: height, LfWeight: weight, LfQuality: 5, LfUnderline: 1}
	faceUTF16, _ := syscall.UTF16FromString(face)
	copy(lf.LfFaceName[:], faceUTF16)
	h, _, _ := createFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

func (p *Popup) drawSep(hdc uintptr, y int32) {
	r := RECT{16, y, p.width - 16, y + 1}
	br, _, _ := createSolidBrush.Call(uintptr(rgb(50, 50, 60)))
	fillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), br)
	deleteObject.Call(br)
}

func (p *Popup) statRow(hdc uintptr, y int32, label, value string, clr uint32) int32 {
	if clr == 0 {
		clr = rgb(230, 230, 235)
	}
	p.drawText(hdc, label, RECT{16, y, 150, y + 20},
		p.fontSmall, rgb(130, 130, 145), dtLeft|dtSingleLine|dtNoPrefix)
	p.drawText(hdc, value, RECT{150, y, p.width - 16, y + 20},
		p.fontNormal, clr, dtLeft|dtSingleLine|dtNoPrefix)
	return y + 24
}

func (p *Popup) drawBtn(hdc uintptr, btn *Button, primary bool) {
	bg := rgb(55, 55, 65)
	if primary {
		bg = rgb(35, 80, 140)
	}
	if btn.Hover {
		if primary {
			bg = rgb(45, 100, 170)
		} else {
			bg = rgb(70, 70, 85)
		}
	}

	br, _, _ := createSolidBrush.Call(uintptr(bg))
	fillRect.Call(hdc, uintptr(unsafe.Pointer(&btn.Rect)), br)
	deleteObject.Call(br)

	pen, _, _ := createPen.Call(psSolid, 1, uintptr(rgb(80, 80, 95)))
	oldPen, _, _ := selectObject.Call(hdc, pen)
	nb, _, _ := getStockObject.Call(nullBrush)
	oldBr, _, _ := selectObject.Call(hdc, nb)
	roundRect.Call(hdc, uintptr(btn.Rect.Left), uintptr(btn.Rect.Top),
		uintptr(btn.Rect.Right), uintptr(btn.Rect.Bottom), 6, 6)
	selectObject.Call(hdc, oldPen)
	selectObject.Call(hdc, oldBr)
	deleteObject.Call(pen)

	p.drawText(hdc, btn.Label, btn.Rect,
		p.fontSmall, rgb(230, 230, 235), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
}

func (p *Popup) drawText(hdc uintptr, text string, rect RECT, font uintptr, color uint32, flags uint32) {
	utf16, _ := syscall.UTF16FromString(text)
	oldFont, _, _ := selectObject.Call(hdc, font)
	setTextColor.Call(hdc, uintptr(color))
	drawTextW.Call(hdc,
		uintptr(unsafe.Pointer(&utf16[0])),
		uintptr(len(utf16)-1),
		uintptr(unsafe.Pointer(&rect)),
		uintptr(flags))
	selectObject.Call(hdc, oldFont)
}

// -----------------------------------------------------------------------
// Mouse interaction
// -----------------------------------------------------------------------

func (p *Popup) onMouseClick(x, y int32) {
	for _, btn := range p.buttons {
		if !btn.Visible {
			continue
		}
		if x >= btn.Rect.Left && x <= btn.Rect.Right &&
			y >= btn.Rect.Top && y <= btn.Rect.Bottom {
			p.handleButton(btn)
			return
		}
	}
}

func (p *Popup) handleButton(btn *Button) {
	switch btn {
	case p.btnClose:
		postMessageW.Call(p.hwnd, wmHidePopup, 0, 0)
		return
	case p.btnRefresh:
		if p.OnRefresh != nil {
			go p.OnRefresh()
		}
	case p.btnLogin:
		// Trigger login on the popup thread so we can read the edit control
		postMessageW.Call(p.hwnd, wmDoLogin, 0, 0)
	case p.btnLogout:
		p.clearEditText()
		if p.OnLogout != nil {
			go p.OnLogout()
		}
	case p.btnOpenGH:
		if p.OnOpenGitHub != nil {
			go p.OnOpenGitHub()
		}
	case p.btnLink:
		if p.OnOpenURL != nil {
			go p.OnOpenURL(patCreateURL)
		}
	}
}

func (p *Popup) onMouseMove(x, y int32) {
	changed := false
	for _, btn := range p.buttons {
		if !btn.Visible {
			continue
		}
		hover := x >= btn.Rect.Left && x <= btn.Rect.Right &&
			y >= btn.Rect.Top && y <= btn.Rect.Bottom
		if hover != btn.Hover {
			btn.Hover = hover
			changed = true
		}
	}
	if changed {
		invalidateRect.Call(p.hwnd, 0, 1)
		for _, btn := range p.buttons {
			if btn.Hover {
				cursor, _, _ := loadCursorW.Call(0, 32649) // IDC_HAND
				setCursor.Call(cursor)
				return
			}
		}
	}
}

func (p *Popup) clearHover() {
	changed := false
	for _, btn := range p.buttons {
		if btn.Hover {
			btn.Hover = false
			changed = true
		}
	}
	if changed {
		invalidateRect.Call(p.hwnd, 0, 1)
	}
}

func usageColor(pct float64) uint32 {
	if pct < 50 {
		return rgb(76, 175, 80)
	} else if pct < 75 {
		return rgb(255, 193, 7)
	} else if pct < 90 {
		return rgb(255, 152, 0)
	}
	return rgb(244, 67, 54)
}

func fmtPlan(planType string) string {
	switch planType {
	case "free":
		return "Copilot Free  (50 premium/mo)"
	case "individual", "copilot_pro":
		return "Copilot Pro  (300 premium/mo)"
	case "copilot_pro_plus":
		return "Copilot Pro+  (1500 premium/mo)"
	case "business":
		return "Copilot Business  (300 premium/mo)"
	case "enterprise":
		return "Copilot Enterprise  (1000 premium/mo)"
	default:
		if planType == "" || planType == "unknown" {
			return "Unknown Plan"
		}
		return planType
	}
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

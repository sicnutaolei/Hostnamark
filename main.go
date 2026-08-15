// 计算机名称水印工具（Go 版）
// 在桌面右下角显示半透明置顶水印，内容为本计算机名称。
// 使用 Win32 API + GDI 实现，无第三方依赖。
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// ---------- Win32 常量 ----------
const (
	WS_POPUP = 0x80000000

	WS_EX_LAYERED    = 0x00080000
	WS_EX_TRANSPARENT = 0x00000020
	WS_EX_TOPMOST    = 0x00000008
	WS_EX_NOACTIVATE = 0x08000000
	WS_EX_TOOLWINDOW = 0x00000080

	WM_PAINT   = 0x000F
	WM_DESTROY = 0x0002

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOACTIVATE = 0x0010
	SW_SHOW        = 5

	HWND_TOPMOST = ^uintptr(0) // -1

	LWA_ALPHA = 0x2

	TRANSPARENT = 1
	FW_BOLD     = 700
	DEFAULT_CHARSET = 1

	// 与 Python 版一致的边距
	paddingX = 20
	paddingY = 8
	offsetX  = 40
	offsetY  = 80
)

// ---------- Win32 结构体 ----------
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

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct {
	X int32
	Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type SIZE struct {
	Cx int32
	Cy int32
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

// ---------- Win32 API ----------
var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procGetComputerNameW        = kernel32.NewProc("GetComputerNameW")
	procGetModuleHandleW        = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW        = user32.NewProc("RegisterClassExW")
	procCreateWindowExW         = user32.NewProc("CreateWindowExW")
	procDefWindowProcW          = user32.NewProc("DefWindowProcW")
	procGetMessageW             = user32.NewProc("GetMessageW")
	procTranslateMessage        = user32.NewProc("TranslateMessage")
	procDispatchMessageW        = user32.NewProc("DispatchMessageW")
	procGetSystemMetrics        = user32.NewProc("GetSystemMetrics")
	procSetLayeredWindowAttrs   = user32.NewProc("SetLayeredWindowAttributes")
	procGetDC                   = user32.NewProc("GetDC")
	procReleaseDC               = user32.NewProc("ReleaseDC")
	procBeginPaint              = user32.NewProc("BeginPaint")
	procEndPaint                = user32.NewProc("EndPaint")
	procSetWindowPos            = user32.NewProc("SetWindowPos")
	procShowWindow              = user32.NewProc("ShowWindow")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procGetClientRect           = user32.NewProc("GetClientRect")
	procFillRect                = user32.NewProc("FillRect")
	procSetBkMode               = gdi32.NewProc("SetBkMode")
	procSetTextColor            = gdi32.NewProc("SetTextColor")
	procCreateFontW             = gdi32.NewProc("CreateFontW")
	procSelectObject            = gdi32.NewProc("SelectObject")
	procDeleteObject            = gdi32.NewProc("DeleteObject")
	procTextOutW                = gdi32.NewProc("TextOutW")
	procGetTextExtentPoint32W   = gdi32.NewProc("GetTextExtentPoint32W")
	procCreateSolidBrush        = gdi32.NewProc("CreateSolidBrush")
)

// getComputerName 获取本机计算机名称
func getComputerName() string {
	var buf [256]uint16
	n := uint32(len(buf))
	ret, _, _ := procGetComputerNameW.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&n)),
	)
	if ret == 0 {
		return "COMPUTER"
	}
	return syscall.UTF16ToString(buf[:n])
}

// createFont 创建微软雅黑 16 号粗体字体
func createFont() uintptr {
	fontName, _ := syscall.UTF16PtrFromString("Microsoft YaHei")
	height := int32(-16) // nHeight（负值表示字符高度）
	hfont, _, _ := procCreateFontW.Call(
		uintptr(height),
		0,            // nWidth
		0,            // nEscapement
		0,            // nOrientation
		uintptr(FW_BOLD),
		0, // fdwItalic
		0, // fdwUnderline
		0, // fdwStrikeOut
		uintptr(DEFAULT_CHARSET),
		0, 0, 0, // 精度/裁剪/质量
		0, // fdwPitchAndFamily
		uintptr(unsafe.Pointer(fontName)),
	)
	return hfont
}

// measureText 测量文字尺寸（像素）
func measureText(text string) (int32, int32) {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return 0, 0
	}
	defer procReleaseDC.Call(0, hdc)

	font := createFont()
	oldFont, _, _ := procSelectObject.Call(hdc, font)
	defer procSelectObject.Call(hdc, oldFont)
	defer procDeleteObject.Call(font)

	var size SIZE
	textPtr, _ := syscall.UTF16PtrFromString(text)
	procGetTextExtentPoint32W.Call(
		hdc,
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(len(text)),
		uintptr(unsafe.Pointer(&size)),
	)
	return size.Cx, size.Cy
}

// wndProc 窗口过程
func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_PAINT:
		paint(hwnd)
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

// paint 绘制水印：黑色背景 + 白色文字
func paint(hwnd uintptr) {
	var ps PAINTSTRUCT
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	// 黑色背景
	var rc RECT
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	brush, _, _ := procCreateSolidBrush.Call(uintptr(0x000000)) // COLORREF 黑色
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
	procDeleteObject.Call(brush)

	// 白色文字
	text := getComputerName()
	textPtr, _ := syscall.UTF16PtrFromString(text)
	font := createFont()
	oldFont, _, _ := procSelectObject.Call(hdc, font)
	procSetBkMode.Call(hdc, uintptr(TRANSPARENT))
	procSetTextColor.Call(hdc, uintptr(0x00FFFFFF)) // COLORREF 白色
	procTextOutW.Call(
		hdc,
		uintptr(paddingX),
		uintptr(paddingY),
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(len(text)),
	)
	procSelectObject.Call(hdc, oldFont)
	procDeleteObject.Call(font)
}

// runWatermark 创建并运行水印窗口
func runWatermark() {
	text := getComputerName()

	// 测量文字尺寸，计算窗口大小
	tw, th := measureText(text)
	winW := int(tw) + 2*paddingX
	winH := int(th) + 2*paddingY

	// 屏幕尺寸
	screenW, _, _ := procGetSystemMetrics.Call(SM_CXSCREEN)
	screenH, _, _ := procGetSystemMetrics.Call(SM_CYSCREEN)

	// 定位右下角
	x := int(screenW) - winW - offsetX
	y := int(screenH) - winH - offsetY

	// 注册窗口类
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("WatermarkWindowClass")
	title, _ := syscall.UTF16PtrFromString("Watermark")

	var wc WNDCLASSEXW
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = syscall.NewCallback(wndProc)
	wc.HInstance = hInstance
	wc.LpszClassName = className
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// 创建窗口：无边框 + 分层 + 点击穿透 + 不抢焦点 + 不在任务栏
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(WS_EX_LAYERED|WS_EX_TRANSPARENT|WS_EX_NOACTIVATE|WS_EX_TOOLWINDOW),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		uintptr(WS_POPUP),
		uintptr(x), uintptr(y),
		uintptr(winW), uintptr(winH),
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		fmt.Fprintln(os.Stderr, "创建窗口失败")
		os.Exit(1)
	}

	// 半透明（约 45%）
	procSetLayeredWindowAttrs.Call(hwnd, 0, uintptr(115), uintptr(LWA_ALPHA))

	// 置顶显示
	procSetWindowPos.Call(hwnd, HWND_TOPMOST, 0, 0, 0, 0,
		uintptr(SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE))
	procShowWindow.Call(hwnd, uintptr(SW_SHOW))

	// 消息循环
	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 { // WM_QUIT
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-install":
			if err := install(); err != nil {
				fmt.Fprintln(os.Stderr, "安装失败:", err)
				os.Exit(1)
			}
			fmt.Println("安装完成")
			return
		case "-uninstall":
			if err := uninstall(); err != nil {
				fmt.Fprintln(os.Stderr, "卸载失败:", err)
				os.Exit(1)
			}
			fmt.Println("卸载完成")
			return
		}
	}
	runWatermark()
}

//go:build windows

package dialog

import (
	"fmt"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	coinitApartmentThreaded = 0x2

	ofnNoChangeDir   = 0x00000008
	ofnPathMustExist = 0x00000800
	ofnFileMustExist = 0x00001000
	ofnExplorer      = 0x00080000

	bifReturnOnlyFsDirs = 0x0001
	bifEditBox          = 0x0010
	bifNewDialogStyle   = 0x0040

	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	hwndTopmost      = ^uintptr(0) // (HWND)-1
	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpShowWindow    = 0x0040
	asfwAny          = ^uintptr(0)
)

var (
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")

	procGetOpenFileNameW      = comdlg32.NewProc("GetOpenFileNameW")
	procCommDlgExtendedError  = comdlg32.NewProc("CommDlgExtendedError")
	procSHBrowseForFolderW    = shell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW  = shell32.NewProc("SHGetPathFromIDListW")
	procCoInitializeEx        = ole32.NewProc("CoInitializeEx")
	procCoUninitialize        = ole32.NewProc("CoUninitialize")
	procCoTaskMemFree         = ole32.NewProc("CoTaskMemFree")
	procCreateWindowExW       = user32.NewProc("CreateWindowExW")
	procDestroyWindow         = user32.NewProc("DestroyWindow")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop      = user32.NewProc("BringWindowToTop")
	procAllowSetForegroundWin = user32.NewProc("AllowSetForegroundWindow")
)

// createTopmostOwner creates a tiny invisible topmost owner window so Windows opens
// file/folder dialogs in front of the browser instead of flashing minimized on the taskbar.
func createTopmostOwner() (uintptr, func()) {
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	empty, _ := syscall.UTF16PtrFromString("")
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(empty)),
		wsPopup,
		0, 0, 0, 0,
		0, 0, 0, 0,
	)
	runtime.KeepAlive(cls)
	runtime.KeepAlive(empty)
	if hwnd == 0 {
		return 0, func() {}
	}
	procAllowSetForegroundWin.Call(asfwAny)
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
	return hwnd, func() {
		procDestroyWindow.Call(hwnd)
	}
}

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

type browseInfoW struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

func pickFolder(title string) (string, error) {
	if title == "" {
		title = "Выберите папку с видео"
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded)
	if hr == 0 || hr == 1 {
		defer procCoUninitialize.Call()
	}

	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return "", err
	}
	owner, destroyOwner := createTopmostOwner()
	defer destroyOwner()

	var displayBuf [260]uint16
	bi := browseInfoW{
		hwndOwner:      owner,
		pszDisplayName: &displayBuf[0],
		lpszTitle:      titlePtr,
		ulFlags:        bifReturnOnlyFsDirs | bifNewDialogStyle | bifEditBox,
	}

	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	runtime.KeepAlive(titlePtr)
	if pidl == 0 {
		return "", nil
	}
	defer procCoTaskMemFree.Call(pidl)

	var pathBuf [32768]uint16
	ok, _, _ := procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&pathBuf[0])))
	if ok == 0 {
		return "", fmt.Errorf("не удалось получить путь выбранной папки")
	}
	return syscall.UTF16ToString(pathBuf[:]), nil
}

func pickFile(title string) (string, error) {
	if title == "" {
		title = "Выберите видеофайл"
	}
	return openFileDialog(title,
		"Видеофайлы (*.mp4, *.mov, *.mkv, *.avi, *.webm)", "*.mp4;*.mov;*.mkv;*.avi;*.webm",
		"Все файлы (*.*)", "*.*",
	)
}

func pickImage(title string) (string, error) {
	if title == "" {
		title = "Выберите изображение"
	}
	return openFileDialog(title,
		"Изображения (*.png, *.jpg, *.webp, *.bmp)", "*.png;*.jpg;*.jpeg;*.webp;*.bmp",
		"Все файлы (*.*)", "*.*",
	)
}

func openFileDialog(title string, filterPairs ...string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded)
	if hr == 0 || hr == 1 {
		defer procCoUninitialize.Call()
	}

	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return "", err
	}
	filterBuf := encodeNullSeparatedUTF16(filterPairs...)
	fileBuf := make([]uint16, 32768)

	owner, destroyOwner := createTopmostOwner()
	defer destroyOwner()

	ofn := openFileNameW{
		lStructSize:  uint32(unsafe.Sizeof(openFileNameW{})),
		hwndOwner:    owner,
		lpstrFilter:  &filterBuf[0],
		nFilterIndex: 1,
		lpstrFile:    &fileBuf[0],
		nMaxFile:     uint32(len(fileBuf)),
		lpstrTitle:   titlePtr,
		flags:        ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
	}

	ok, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(titlePtr)
	runtime.KeepAlive(filterBuf)

	if ok == 0 {
		cdErr, _, _ := procCommDlgExtendedError.Call()
		if cdErr == 0 {
			return "", nil
		}
		return "", fmt.Errorf("ошибка диалога выбора файла (код 0x%x)", cdErr)
	}
	return syscall.UTF16ToString(fileBuf), nil
}

func encodeNullSeparatedUTF16(parts ...string) []uint16 {
	var out []uint16
	for _, s := range parts {
		out = append(out, utf16.Encode([]rune(s))...)
		out = append(out, 0)
	}
	out = append(out, 0)
	return out
}

//go:build windows

// Native Open / Save As dialogs and file writes for the page. The browser's own "save" can only download into the
// Downloads folder, so the page asks the app instead: Save As shows the Windows dialog and remembers the full path,
// and Save writes straight back to that same file.
package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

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

const (
	ofnOverwritePrompt = 0x2
	ofnNoChangeDir     = 0x8
	ofnPathMustExist   = 0x800
	ofnFileMustExist   = 0x1000
	ofnExplorer        = 0x80000
)

var (
	comdlg32        = windows.NewLazySystemDLL("comdlg32.dll")
	pGetSaveFileNam = comdlg32.NewProc("GetSaveFileNameW")
	pGetOpenFileNam = comdlg32.NewProc("GetOpenFileNameW")
	pCoInit         = windows.NewLazySystemDLL("ole32.dll").NewProc("CoInitializeEx")
	lastDir         string
)

// filter builds "desc\0pattern\0...\0\0"
func filter(pairs ...string) *uint16 {
	var u []uint16
	for _, s := range pairs {
		u = append(u, syscall.StringToUTF16(s)...) // includes the terminating 0
	}
	u = append(u, 0)
	return &u[0]
}

func fileDialog(owner uintptr, save bool, suggested, dir string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	_, _, _ = pCoInit.Call(0, 2) // apartment-threaded, needed by the dialog
	buf := make([]uint16, 32768)
	if suggested != "" {
		copy(buf, syscall.StringToUTF16(suggested))
	}
	if dir == "" {
		dir = lastDir
	}
	o := openFileNameW{hwndOwner: owner, lpstrFile: &buf[0], nMaxFile: uint32(len(buf))}
	o.lStructSize = uint32(unsafe.Sizeof(o))
	if dir != "" {
		o.lpstrInitialDir, _ = syscall.UTF16PtrFromString(dir)
	}
	o.flags = ofnExplorer | ofnNoChangeDir | ofnPathMustExist
	var r uintptr
	if save {
		o.lpstrFilter = filter("NOVA 3D project (*.obj)", "*.obj", "All files", "*.*")
		o.lpstrDefExt, _ = syscall.UTF16PtrFromString("obj")
		o.lpstrTitle, _ = syscall.UTF16PtrFromString("Save As")
		o.flags |= ofnOverwritePrompt
		r, _, _ = pGetSaveFileNam.Call(uintptr(unsafe.Pointer(&o)))
	} else {
		o.lpstrFilter = filter("NOVA 3D project, OBJ or Maya (*.obj;*.json;*.mb)", "*.obj;*.json;*.mb", "All files", "*.*")
		o.lpstrTitle, _ = syscall.UTF16PtrFromString("Open")
		o.flags |= ofnFileMustExist
		r, _, _ = pGetOpenFileNam.Call(uintptr(unsafe.Pointer(&o)))
	}
	if r == 0 {
		return ""
	}
	p := syscall.UTF16ToString(buf)
	lastDir = filepath.Dir(p)
	return p
}

// bindFiles adds j3dSaveDlg, j3dOpenDlg, j3dWrite and j3dRead to the page.
// The dialogs run on their own thread and answer through window.__j3dCb(id, result), so the window keeps painting.
func bindFiles(wv webview2.WebView, appDir string) {
	// where auto-save keeps recovery copies of files that have not been saved anywhere yet
	_ = wv.Bind("j3dAppDir", func() string { return appDir })
	cb := func(id int, res interface{}) {
		wv.Dispatch(func() { wv.Eval("window.__j3dCb&&window.__j3dCb(" + jsJSON(id) + "," + jsJSON(res) + ")") })
	}
	_ = wv.Bind("j3dSaveDlg", func(id int, suggested, dir string) {
		owner := uintptr(wv.Window())
		go func() { cb(id, fileDialog(owner, true, suggested, dir)) }()
	})
	_ = wv.Bind("j3dOpenDlg", func(id int, dir string) {
		owner := uintptr(wv.Window())
		go func() { cb(id, fileDialog(owner, false, "", dir)) }()
	})
	// writes through a temporary file, so a failed save never leaves a half-written project behind
	_ = wv.Bind("j3dWrite", func(path, text string) string {
		if path == "" {
			return "no file name"
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		tmp := path + ".saving"
		if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
			return err.Error()
		}
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(tmp)
			return err.Error()
		}
		if !strings.HasPrefix(strings.ToLower(path), strings.ToLower(appDir)) {
			lastDir = filepath.Dir(path)
		}
		return ""
	})
	_ = wv.Bind("j3dRead", func(path string) map[string]string {
		data, err := os.ReadFile(path)
		if err != nil {
			return map[string]string{"err": err.Error()}
		}
		lastDir = filepath.Dir(path)
		out := map[string]string{"path": path, "name": filepath.Base(path)}
		if strings.EqualFold(filepath.Ext(path), ".mb") {
			out["b64"] = base64.StdEncoding.EncodeToString(data)
		} else {
			out["text"] = strings.ToValidUTF8(string(data), "�")
		}
		return out
	})
}

func jsJSON(v interface{}) string { b, _ := json.Marshal(v); return string(b) }

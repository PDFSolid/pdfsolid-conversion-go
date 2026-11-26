//go:build windows && amd64 && cgo

package pdfsolid

import (
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func hashDLL(t *testing.T, path string) [sha256.Size]byte {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sha := sha256.New()
	if _, err := io.Copy(sha, file); err != nil {
		t.Fatal(err)
	}
	var sum [sha256.Size]byte
	copy(sum[:], sha.Sum(nil))
	return sum
}

func requireCandidateWindowsDLLs(t *testing.T) {
	t.Helper()
	kernel := syscall.NewLazyDLL("kernel32.dll")
	getModule := kernel.NewProc("GetModuleHandleW")
	getPath := kernel.NewProc("GetModuleFileNameW")
	for _, name := range []string{"pdfsolidconversionsdk.dll", "DocumentAI.dll", "onnxruntime.dll", "opencv_world4100.dll"} {
		wideName, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			t.Fatal(err)
		}
		h, _, err := getModule.Call(uintptr(unsafe.Pointer(wideName)))
		if h == 0 {
			t.Fatalf("get loaded module %s: %v", name, err)
		}
		path := make([]uint16, 32768)
		n, _, err := getPath.Call(h, uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
		if n == 0 || n >= uintptr(len(path)) {
			t.Fatalf("get loaded module path %s: %v", name, err)
		}
		loadedPath := syscall.UTF16ToString(path[:n])
		loaded := hashDLL(t, loadedPath)
		candidate := hashDLL(t, filepath.Join("lib", "windows", "amd64", name))
		if loaded != candidate {
			t.Fatalf("%s loaded from %s has SHA-256 %x, want %x", name, loadedPath, loaded, candidate)
		}
		t.Logf("loaded %s SHA-256 %x", loadedPath, loaded)
	}
}

func TestWindowsReleaseSmoke(t *testing.T) {
	dir := os.Getenv("PDFSOLID_SMOKE_DIR")
	if dir == "" {
		t.Skip("set PDFSOLID_SMOKE_DIR to run the licensed conversion smoke test")
	}
	licenseFile := os.Getenv("PDFSOLID_SMOKE_LICENSE_FILE")
	if licenseFile == "" {
		t.Fatal("set PDFSOLID_SMOKE_LICENSE_FILE to a Windows SDK license file")
	}
	requireCandidateWindowsDLLs(t)
	if version := GetVersion(); version != "1.3.0" {
		t.Fatalf("native SDK version = %q, want 1.3.0", version)
	}
	if got := GetLicenseType(); got != LicenseUnknown {
		t.Fatalf("license type before verification = %d, want unknown", got)
	}
	if err := LicenseVerify(licenseFile, "", ""); err != nil {
		t.Fatalf("license verification: %v", err)
	}
	if got := GetLicenseType(); got != LicenseTrial && got != LicenseFormal {
		t.Fatalf("license type after verification = %d, want trial or formal", got)
	} else {
		t.Logf("native SDK 1.3.0; license verified (type %d)", got)
	}
	Initialize("")
	defer Release()
	SetLogger(false, false)

	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0700); err != nil {
		t.Fatal(err)
	}
	p2w := NewWordOptions()
	p2w.EnableAILayout, p2w.EnableAITableRecognition = false, false
	if err := StartPDFToWord(filepath.Join(dir, "input.pdf"), "", filepath.Join(out, "from-pdf.docx"), p2w, nil); err != nil {
		t.Fatalf("PDF to Word: %v", err)
	}
	w2p := NewWordToPDFOptions()
	w2p.PageRanges = "2"
	w2p.BookmarkMode = WordPDFBookmarkHeadings
	if diagnostics, err := StartWordToPDF(filepath.Join(dir, "input.docx"), filepath.Join(out, "from-word.pdf"), w2p, nil); err != nil {
		t.Fatalf("Word to PDF: %v; diagnostics: %q", err, diagnostics)
	} else {
		t.Logf("Word to PDF diagnostics: %q", diagnostics)
	}
	for _, name := range []string{"from-pdf.docx", "from-word.pdf"} {
		if info, err := os.Stat(filepath.Join(out, name)); err != nil || info.Size() == 0 {
			t.Fatalf("expected nonempty %s (stat error: %v)", name, err)
		}
	}
}

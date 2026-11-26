# PDFSolid Conversion SDK for Go

Version 1.3.0 of the Go SDK for converting PDF to Word, Excel, PowerPoint, HTML, Image, TXT, RTF, CSV, JSON, Markdown, Searchable PDF, and OFD, and Word documents to PDF. Includes AI-powered OCR, layout analysis, and table recognition.

## Features

- **PDF to Word** (.docx) — Flow and Box layout modes
- **Word to PDF** — page selection, PDF bookmarks from headings or Word bookmarks, and conversion diagnostics
- **PDF to Excel** (.xlsx) — per-table, per-page, or per-document worksheet options
- **PDF to PowerPoint** (.pptx)
- **PDF to HTML** (.html) — single/multi-page with optional bookmark navigation
- **PDF to Image** (.png, .jpg, .jpeg, .jpeg2000, .bmp, .tiff, .tga, .gif, .webp) — color/grayscale/binary, configurable scaling
- **PDF to Plain Text** (.txt) — optional table format preservation
- **PDF to RTF** (.rtf)
- **PDF to Searchable PDF** (.pdf) — OCR with transparent text layer
- **PDF to OFD** (.ofd) — OCR, page background preservation, transparent text layer
- **PDF to JSON** (.json) — structured data with table extraction
- **PDF to Markdown** (.md)

### AI-Powered Document Tools

- **OCR** — Optical Character Recognition for scanned documents and images
- **Layout Analysis** — AI-based document structure parsing
- **Table Recognition** — AI-based table structure reconstruction
- **Custom AI Models** — plug in your own OCR, layout, or table engine via callbacks

## Requirements

Go 1.21 or later with `CGO_ENABLED=1` and a C compiler targeting the same OS and architecture as Go. Use a Go version that supports your host OS.

| Target | Native prerequisites | C toolchain |
| ------ | -------------------- | ----------- |
| `windows/amd64` | Windows 10/11 (64-bit); Microsoft Visual C++ x64 Redistributable | MinGW-w64 GCC |
| `linux/amd64` | glibc 2.31+, libstdc++, fontconfig and zlib | GCC or Clang |
| `darwin/amd64`, `darwin/arm64` | macOS 11.0+; both directories carry the same universal dylibs | Xcode Command Line Tools (Clang) |

Keep all native libraries for your target together. On Windows, put all the DLLs from `lib/windows/amd64` beside the built executable. Relying on `PATH` alone can pick up a same-named system DLL (such as ONNX Runtime) instead. On Linux, set `LD_LIBRARY_PATH` to `lib/linux/amd64` for local runs or deploy all shared libraries beside the executable (`$ORIGIN`). On macOS, the build adds the SDK library directory to its run paths; for deployment, provide an `@rpath` to the directory containing the dylibs (e.g. `@executable_path` if they are beside the executable). The native dylibs resolve their siblings with `@loader_path`.

## Quick Start

### 1. Get a License

Contact [sales@pdfsolid.com](mailto:sales@pdfsolid.com) for a 30-day free trial or commercial license.

### 2. Apply License and Initialize

```go
// Import github.com/PDFSolid/pdfsolid-conversion-go, log, and os.
if err := pdfsolid.LicenseVerify(os.Getenv("PDFSOLID_LICENSE"), "", os.Getenv("PDFSOLID_APP_ID")); err != nil {
    log.Fatal(err)
}
log.Printf("SDK %s, license type %d", pdfsolid.GetVersion(), pdfsolid.GetLicenseType())
pdfsolid.Initialize("./resource")
defer pdfsolid.Release()
```

### 3. Convert

```go
opts := pdfsolid.NewWordOptions()
if err := pdfsolid.StartPDFToWord("input.pdf", "", "output.docx", opts, nil); err != nil {
    log.Fatal(err)
}
```

Stop new SDK calls and wait for active callers before changing model configuration or releasing SDK resources. The repository does not include a license or model packages. Use your own license and the matching resources from the 1.3.0 SDK distribution.

## Conversion Examples

### Word to PDF

```go
opts := pdfsolid.NewWordToPDFOptions()
opts.PageRanges = "1-2" // Empty means all pages.
opts.BookmarkMode = pdfsolid.WordPDFBookmarkHeadings
if diagnostics, err := pdfsolid.StartWordToPDF("input.docx", "output.pdf", opts, nil); err != nil {
    log.Printf("Word to PDF: %v\n%s", err, diagnostics)
}
```

The default generates no PDF bookmarks. `WordPDFBookmarkWordBookmarks` uses the bookmarks defined in the Word document instead. `ErrUnsupportedFeature` can mean fidelity was reduced even though a PDF was written. Check the first line of diagnostics (`output=produced` or `output=not_produced`) before using the result. Other errors do not imply that valid output exists.

### PDF to Excel

```go
opts := pdfsolid.NewExcelOptions()
opts.WorksheetOption = pdfsolid.ExcelForTable
if err := pdfsolid.StartPDFToExcel("input.pdf", "", "output.xlsx", opts, nil); err != nil {
    log.Fatal(err)
}
```

### PDF to Image

```go
opts := pdfsolid.NewImageOptions()
opts.ImageType = pdfsolid.ImagePNG
opts.ImageScaling = 2.0
if err := pdfsolid.StartPDFToImage("input.pdf", "", "output", opts, nil); err != nil {
    log.Fatal(err)
}
```

### PDF to Searchable PDF (OCR)

```go
if err := pdfsolid.SetDocumentAIModel("path/to/documentai.model", -1); err != nil {
    log.Fatal(err)
}

opts := pdfsolid.NewSearchablePdfOptions()
opts.EnableOCR = true
opts.Languages = []pdfsolid.OCRLanguage{pdfsolid.OCRLangEnglish}
opts.TransparentText = true
if err := pdfsolid.StartPDFToSearchablePdf("scan.pdf", "", "output.pdf", opts, nil); err != nil {
    log.Fatal(err)
}
```

### PDF to JSON with Table Extraction

```go
opts := pdfsolid.NewJsonOptions()
opts.ContainTable = true
if err := pdfsolid.StartPDFToJson("input.pdf", "", "output.json", opts, nil); err != nil {
    log.Fatal(err)
}
```

### Custom AI Engine

```go
type myCallback struct {
    pdfsolid.BaseCallback
}

func (c *myCallback) OnOCR(imagePath string) bool {
    return runMyOCRModel(imagePath)
}

func (c *myCallback) GetOCRResult() string {
    return ocrJSONResult
}

opts := pdfsolid.NewWordOptions()
opts.EnableOCR = true
opts.Languages = []pdfsolid.OCRLanguage{pdfsolid.OCRLangEnglish}
if err := pdfsolid.StartPDFToWord("input.pdf", "", "output.docx", opts, &myCallback{}); err != nil {
    log.Fatal(err)
}
```

## Upgrading from 1.2.0

- Use the new headers and native libraries together; `CConvertOption` changed and is passed by value. Do not mix this Go package with older native binaries. Existing PDF conversion function signatures are unchanged. Use the option constructors or keyed struct literals; unkeyed literals of the expanded types need updating.
- Where supported, `EnableAutoPageSize` sizes image input using its resolution and a standard paper size. `CustomPageWidth` and `CustomPageHeight` (both in points) take precedence when both are positive. These fields do not change PDF input page sizes.
- `New*Options` use the balanced built-in table model where applicable. Set `TableRecognitionAccuracy` to `TableRecognitionHighAccuracy` (the enum's zero value) and load the matching `table_legacy.model` to request the high-accuracy profile used by 1.2.0. When the requested model is missing, the SDK falls back to rule-based table recognition. `SetDocumentAIModel` merges package capabilities rather than replacing previous ones.

## Tests

On Linux and macOS, run `go test ./...` from the repository with the native library setup described above. On Windows amd64, build the test binary and copy the candidate DLLs beside it before running it from the repository root:

```powershell
New-Item -ItemType Directory -Force .\build | Out-Null
go test -c -o .\build\pdfsolid.test.exe
Copy-Item .\lib\windows\amd64\*.dll .\build\
.\build\pdfsolid.test.exe -test.v
```

To enable the licensed smoke test, first set `PDFSOLID_SMOKE_DIR` to an absolute directory containing a text `input.pdf` and a two-page `input.docx` with a heading on page 2. Set `PDFSOLID_SMOKE_LICENSE_FILE` to the absolute path of a valid Windows license XML. Then run the test executable with `-test.run '^TestWindowsReleaseSmoke$' -test.v`. Use a fresh directory without an `out` subdirectory. The smoke test compares the loaded DLL SHA-256s with this checkout, verifies the license and version, and emits `out/from-pdf.docx` and `out/from-word.pdf` (page 2 with heading bookmarks) for inspection. Do not commit credentials or generated files.

## Contact

- Website: [https://www.pdfsolid.com](https://www.pdfsolid.com/)
- Sales: [sales@pdfsolid.com](mailto:sales@pdfsolid.com)
- Support: [support@pdfsolid.com](mailto:support@pdfsolid.com)

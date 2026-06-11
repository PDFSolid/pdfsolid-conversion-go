# PDFSolid Conversion SDK for Go

High-performance Go SDK for converting PDF to Word, Excel, PowerPoint, HTML, Image, TXT, RTF, CSV, JSON, Markdown, Searchable PDF, and OFD with AI-powered OCR, layout analysis, and table recognition.

## Features

- **PDF to Word** (.docx) — Flow and Box layout modes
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

| Platform | System Requirements | Development Environment |
| -------- | ------------------- | ----------------------- |
| Windows | Windows 7, 8, 10, 11 (64-bit) | Go 1.21+ |
| Linux | Linux x64, GLIBC 2.31+ | Go 1.21+ |
| macOS | macOS 10.14+ (Intel, Apple Silicon) | Go 1.21+ |

## Quick Start

### 1. Get a License

Contact [sales@pdfsolid.com](mailto:sales@pdfsolid.com) for a 30-day free trial or commercial license.

### 2. Apply License and Initialize

```go
import "github.com/PDFSolid/pdfsolid-conversion-go"

if err := pdfsolid.LicenseVerify("LICENSE_KEY", "device_id", "app_id"); err != nil {
    log.Fatal(err)
}
pdfsolid.Initialize("PDFSolid_Conversion_SDK/resource")
```

### 3. Convert

```go
opts := pdfsolid.NewWordOptions()
if err := pdfsolid.StartPDFToWord("input.pdf", "", "output.docx", opts, nil); err != nil {
    log.Fatal(err)
}
```

### Release Resources

```go
pdfsolid.ReleaseDocumentAIModel()
pdfsolid.Release()
```

## Conversion Examples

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
if err := pdfsolid.SetDocumentAIModel("path/model", -1); err != nil {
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

## Documentation

- [Developer Guide](doc/developer_guide_go.md)
- [API Reference](doc/api_reference_go.html)

## Contact

- Website: [https://www.pdfsolid.com](https://www.pdfsolid.com/)
- Sales: [sales@pdfsolid.com](mailto:sales@pdfsolid.com)
- Support: [support@pdfsolid.com](mailto:support@pdfsolid.com)

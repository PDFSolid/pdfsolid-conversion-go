package pdfsolid

// convertOptions is the internal aggregate that maps 1:1 onto CConvertOption
// in the native conversion SDK header. It is populated from a per-format Options struct
// by the corresponding Start* function. End users do not construct this type
// directly.
type convertOptions struct {
	EnableAILayout             bool
	EnableAITableRecognition   bool
	ContainImage               bool
	ContainPageBackgroundImage bool
	JSONContainTable           bool
	ContainAnnotation          bool
	ExcelAllContent            bool
	ExcelCSVFormat             bool
	EnableOCR                  bool
	TransparentText            bool
	TxtTableFormat             bool
	ImagePathEnhance           bool
	FormulaToImage             bool
	AutoCreateFolder           bool
	OutputDocumentPerPage      bool
	ImageScaling               float32
	PageLayoutMode             PageLayoutMode
	ExcelWorksheetOption       ExcelWorksheetOption
	HtmlPageOption             HtmlPageOption
	OCROption                  OCROption
	ImageColorMode             ImageColorMode
	ImageType                  ImageType
	FontName                   string
	PageRanges                 string
	Languages                  []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool
	EnableAutoPageSize                      bool
	CustomPageWidth                         float32
	CustomPageHeight                        float32
	TableRecognitionAccuracy                TableRecognitionAccuracy
	WordPDFBookmarkMode                     WordPDFBookmarkMode
}

func defaultConvertOptions() convertOptions {
	return convertOptions{
		EnableAILayout:             true,
		EnableAITableRecognition:   true,
		ContainImage:               true,
		ContainPageBackgroundImage: true,
		JSONContainTable:           true,
		ContainAnnotation:          true,
		TxtTableFormat:             true,
		AutoCreateFolder:           true,
		TransparentText:            true,
		FormulaToImage:             true,
		ImageScaling:               4.0,
		PageLayoutMode:             PageLayoutFlow,
		ExcelWorksheetOption:       ExcelForTable,
		HtmlPageOption:             HtmlSinglePage,
		OCROption:                  OCRAll,
		ImageColorMode:             ImageColor,
		ImageType:                  ImageJPG,
		TableRecognitionAccuracy:   TableRecognitionBalanced,
	}
}

// WordOptions configures PDF->Word conversion.
type WordOptions struct {
	ContainImage               bool
	ContainAnnotation          bool
	EnableAILayout             bool
	EnableAITableRecognition   bool
	FormulaToImage             bool
	EnableOCR                  bool
	LayoutMode                 PageLayoutMode
	PageRanges                 string
	ContainPageBackgroundImage bool
	OutputDocumentPerPage      bool
	OCROption                  OCROption
	Languages                  []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewWordOptions returns WordOptions initialized with SDK defaults.
func NewWordOptions() WordOptions {
	return WordOptions{
		TableRecognitionAccuracy:   TableRecognitionBalanced,
		ContainImage:               true,
		ContainAnnotation:          true,
		EnableAILayout:             true,
		EnableAITableRecognition:   true,
		FormulaToImage:             true,
		LayoutMode:                 PageLayoutFlow,
		ContainPageBackgroundImage: true,
		OCROption:                  OCRAll,
	}
}

func (o WordOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.FormulaToImage = o.FormulaToImage
	c.EnableOCR = o.EnableOCR
	c.PageLayoutMode = o.LayoutMode
	c.PageRanges = o.PageRanges
	c.ContainPageBackgroundImage = o.ContainPageBackgroundImage
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// ExcelOptions configures PDF->Excel conversion.
type ExcelOptions struct {
	ContainImage             bool
	ContainAnnotation        bool
	EnableAILayout           bool
	EnableAITableRecognition bool
	FormulaToImage           bool
	EnableOCR                bool
	PageRanges               string
	AllContent               bool
	CSVFormat                bool
	WorksheetOption          ExcelWorksheetOption
	AutoCreateFolder         bool
	OutputDocumentPerPage    bool
	OCROption                OCROption
	Languages                []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewExcelOptions returns ExcelOptions initialized with SDK defaults.
func NewExcelOptions() ExcelOptions {
	return ExcelOptions{
		TableRecognitionAccuracy: TableRecognitionBalanced,
		ContainImage:             true,
		ContainAnnotation:        true,
		EnableAILayout:           true,
		EnableAITableRecognition: true,
		FormulaToImage:           true,
		WorksheetOption:          ExcelForTable,
		AutoCreateFolder:         true,
		OCROption:                OCRAll,
	}
}

func (o ExcelOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.FormulaToImage = o.FormulaToImage
	c.EnableOCR = o.EnableOCR
	c.ExcelAllContent = o.AllContent
	c.ExcelCSVFormat = o.CSVFormat
	c.PageRanges = o.PageRanges
	c.ExcelWorksheetOption = o.WorksheetOption
	c.AutoCreateFolder = o.AutoCreateFolder
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// PptOptions configures PDF->PPT conversion.
type PptOptions struct {
	ContainImage               bool
	ContainAnnotation          bool
	EnableAILayout             bool
	EnableAITableRecognition   bool
	FormulaToImage             bool
	EnableOCR                  bool
	PageRanges                 string
	ContainPageBackgroundImage bool
	OutputDocumentPerPage      bool
	OCROption                  OCROption
	Languages                  []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewPptOptions returns PptOptions initialized with SDK defaults.
func NewPptOptions() PptOptions {
	return PptOptions{
		TableRecognitionAccuracy:   TableRecognitionBalanced,
		ContainImage:               true,
		ContainAnnotation:          true,
		EnableAILayout:             true,
		EnableAITableRecognition:   true,
		FormulaToImage:             true,
		ContainPageBackgroundImage: true,
		OCROption:                  OCRAll,
	}
}

func (o PptOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.FormulaToImage = o.FormulaToImage
	c.EnableOCR = o.EnableOCR
	c.PageRanges = o.PageRanges
	c.ContainPageBackgroundImage = o.ContainPageBackgroundImage
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// HtmlOptions configures PDF->HTML conversion.
type HtmlOptions struct {
	ContainImage               bool
	ContainAnnotation          bool
	EnableAILayout             bool
	EnableAITableRecognition   bool
	FormulaToImage             bool
	EnableOCR                  bool
	LayoutMode                 PageLayoutMode
	PageRanges                 string
	PageOption                 HtmlPageOption
	ContainPageBackgroundImage bool
	OutputDocumentPerPage      bool
	OCROption                  OCROption
	Languages                  []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewHtmlOptions returns HtmlOptions initialized with SDK defaults.
func NewHtmlOptions() HtmlOptions {
	return HtmlOptions{
		TableRecognitionAccuracy:   TableRecognitionBalanced,
		ContainImage:               true,
		ContainAnnotation:          true,
		EnableAILayout:             true,
		EnableAITableRecognition:   true,
		FormulaToImage:             true,
		LayoutMode:                 PageLayoutFlow,
		PageOption:                 HtmlSinglePage,
		ContainPageBackgroundImage: true,
		OCROption:                  OCRAll,
	}
}

func (o HtmlOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.FormulaToImage = o.FormulaToImage
	c.EnableOCR = o.EnableOCR
	c.PageLayoutMode = o.LayoutMode
	c.PageRanges = o.PageRanges
	c.HtmlPageOption = o.PageOption
	c.ContainPageBackgroundImage = o.ContainPageBackgroundImage
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// ImageOptions configures PDF->Image conversion.
type ImageOptions struct {
	ImageType      ImageType
	ImageColorMode ImageColorMode
	ImageScaling   float32
	PathEnhance    bool
	PageRanges     string

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32
}

// NewImageOptions returns ImageOptions initialized with SDK defaults.
func NewImageOptions() ImageOptions {
	return ImageOptions{
		ImageType:      ImageJPG,
		ImageColorMode: ImageColor,
		ImageScaling:   4.0,
	}
}

func (o ImageOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ImageType = o.ImageType
	c.ImageColorMode = o.ImageColorMode
	c.ImageScaling = o.ImageScaling
	c.ImagePathEnhance = o.PathEnhance
	c.PageRanges = o.PageRanges
	c.FormulaToImage = false
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	return c
}

// MarkdownOptions configures PDF->Markdown conversion.
type MarkdownOptions struct {
	ContainImage             bool
	ContainAnnotation        bool
	EnableAILayout           bool
	EnableAITableRecognition bool
	EnableOCR                bool
	PageRanges               string
	OutputDocumentPerPage    bool
	OCROption                OCROption
	Languages                []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewMarkdownOptions returns MarkdownOptions initialized with SDK defaults.
func NewMarkdownOptions() MarkdownOptions {
	return MarkdownOptions{
		TableRecognitionAccuracy: TableRecognitionBalanced,
		ContainImage:             true,
		ContainAnnotation:        true,
		EnableAILayout:           true,
		EnableAITableRecognition: true,
		OCROption:                OCRAll,
	}
}

func (o MarkdownOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.EnableOCR = o.EnableOCR
	c.PageRanges = o.PageRanges
	c.FormulaToImage = false
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// RtfOptions configures PDF->RTF conversion.
type RtfOptions struct {
	ContainImage               bool
	ContainAnnotation          bool
	EnableAILayout             bool
	EnableAITableRecognition   bool
	FormulaToImage             bool
	EnableOCR                  bool
	PageRanges                 string
	ContainPageBackgroundImage bool
	OutputDocumentPerPage      bool
	OCROption                  OCROption
	Languages                  []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewRtfOptions returns RtfOptions initialized with SDK defaults.
func NewRtfOptions() RtfOptions {
	return RtfOptions{
		TableRecognitionAccuracy:   TableRecognitionBalanced,
		ContainImage:               true,
		ContainAnnotation:          true,
		EnableAILayout:             true,
		EnableAITableRecognition:   true,
		FormulaToImage:             true,
		ContainPageBackgroundImage: true,
		OCROption:                  OCRAll,
	}
}

func (o RtfOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.FormulaToImage = o.FormulaToImage
	c.EnableOCR = o.EnableOCR
	c.PageRanges = o.PageRanges
	c.ContainPageBackgroundImage = o.ContainPageBackgroundImage
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// TxtOptions configures PDF->TXT conversion.
type TxtOptions struct {
	EnableAILayout           bool
	EnableAITableRecognition bool
	EnableOCR                bool
	PageRanges               string
	TableFormat              bool
	OutputDocumentPerPage    bool
	OCROption                OCROption
	Languages                []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewTxtOptions returns TxtOptions initialized with SDK defaults.
func NewTxtOptions() TxtOptions {
	return TxtOptions{
		TableRecognitionAccuracy: TableRecognitionBalanced,
		EnableAILayout:           true,
		EnableAITableRecognition: true,
		TableFormat:              true,
		OCROption:                OCRAll,
	}
}

func (o TxtOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.EnableOCR = o.EnableOCR
	c.TxtTableFormat = o.TableFormat
	c.PageRanges = o.PageRanges
	c.FormulaToImage = false
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// JsonOptions configures PDF->JSON conversion.
type JsonOptions struct {
	ContainImage             bool
	ContainAnnotation        bool
	EnableAILayout           bool
	EnableAITableRecognition bool
	EnableOCR                bool
	PageRanges               string
	ContainTable             bool
	OutputDocumentPerPage    bool
	OCROption                OCROption
	Languages                []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32

	// Profile for built-in AI table recognition. Use the constructor for the default.
	TableRecognitionAccuracy TableRecognitionAccuracy
}

// NewJsonOptions returns JsonOptions initialized with SDK defaults.
func NewJsonOptions() JsonOptions {
	return JsonOptions{
		TableRecognitionAccuracy: TableRecognitionBalanced,
		ContainImage:             true,
		ContainAnnotation:        true,
		EnableAILayout:           true,
		EnableAITableRecognition: true,
		ContainTable:             true,
		OCROption:                OCRAll,
	}
}

func (o JsonOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.ContainAnnotation = o.ContainAnnotation
	c.EnableAILayout = o.EnableAILayout
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.EnableOCR = o.EnableOCR
	c.JSONContainTable = o.ContainTable
	c.PageRanges = o.PageRanges
	c.FormulaToImage = false
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	c.TableRecognitionAccuracy = o.TableRecognitionAccuracy
	return c
}

// SearchablePdfOptions configures PDF->SearchablePDF conversion.
type SearchablePdfOptions struct {
	ContainImage               bool
	EnableOCR                  bool
	EnableAITableRecognition   bool
	FormulaToImage             bool
	PageRanges                 string
	ContainPageBackgroundImage bool
	OutputDocumentPerPage      bool
	OCROption                  OCROption
	Languages                  []OCRLanguage
	TransparentText            bool

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32
}

// NewSearchablePdfOptions returns SearchablePdfOptions initialized with SDK defaults.
func NewSearchablePdfOptions() SearchablePdfOptions {
	return SearchablePdfOptions{
		ContainImage:               true,
		EnableAITableRecognition:   true,
		FormulaToImage:             true,
		ContainPageBackgroundImage: true,
		OCROption:                  OCRAll,
		TransparentText:            true,
	}
}

func (o SearchablePdfOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.ContainImage = o.ContainImage
	c.EnableOCR = o.EnableOCR
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.TransparentText = o.TransparentText
	c.FormulaToImage = o.FormulaToImage
	c.PageRanges = o.PageRanges
	c.ContainPageBackgroundImage = o.ContainPageBackgroundImage
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	return c
}

// OfdOptions configures PDF->OFD conversion.
type OfdOptions struct {
	TransparentText          bool
	EnableOCR                bool
	EnableAITableRecognition bool
	PageRanges               string
	OutputDocumentPerPage    bool
	OCROption                OCROption
	Languages                []OCRLanguage

	EnableDocumentOrientationClassification bool
	EnableDocumentDewarp                    bool

	// Image input only: derive page size from resolution and match standard paper.
	EnableAutoPageSize bool
	// Set both dimensions in points to override automatic page sizing.
	CustomPageWidth  float32
	CustomPageHeight float32
}

// NewOfdOptions returns OfdOptions initialized with SDK defaults.
func NewOfdOptions() OfdOptions {
	return OfdOptions{
		EnableAITableRecognition: true,
		OCROption:                OCRAll,
		TransparentText:          true,
	}
}

func (o OfdOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.TransparentText = o.TransparentText
	c.EnableOCR = o.EnableOCR
	c.EnableAITableRecognition = o.EnableAITableRecognition
	c.PageRanges = o.PageRanges
	c.OutputDocumentPerPage = o.OutputDocumentPerPage
	c.OCROption = o.OCROption
	c.Languages = o.Languages
	c.EnableDocumentOrientationClassification = o.EnableDocumentOrientationClassification
	c.EnableDocumentDewarp = o.EnableDocumentDewarp
	c.EnableAutoPageSize = o.EnableAutoPageSize
	c.CustomPageWidth = o.CustomPageWidth
	c.CustomPageHeight = o.CustomPageHeight
	return c
}

// WordToPDFOptions configures Word-to-PDF conversion. The zero value converts
// all pages and does not generate PDF bookmarks.
type WordToPDFOptions struct {
	// PageRanges selects pages, e.g. "1-3,5". Empty selects all pages.
	PageRanges   string
	BookmarkMode WordPDFBookmarkMode
}

// NewWordToPDFOptions returns the SDK's default Word-to-PDF options.
func NewWordToPDFOptions() WordToPDFOptions { return WordToPDFOptions{} }

func (o WordToPDFOptions) toConvert() convertOptions {
	c := defaultConvertOptions()
	c.PageRanges = o.PageRanges
	c.WordPDFBookmarkMode = o.BookmarkMode
	return c
}

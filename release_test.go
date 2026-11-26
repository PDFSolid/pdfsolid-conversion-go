package pdfsolid

import "testing"

func TestNativeVersion(t *testing.T) {
	if got := GetVersion(); got != "1.3.0" {
		t.Fatalf("native SDK version = %q, want 1.3.0", got)
	}
}

func TestWordToPDFOptions(t *testing.T) {
	defaults := NewWordToPDFOptions().toConvert()
	if defaults.PageRanges != "" || defaults.WordPDFBookmarkMode != WordPDFBookmarkNone {
		t.Fatalf("Word to PDF defaults = (%q, %d), want all pages and no bookmarks", defaults.PageRanges, defaults.WordPDFBookmarkMode)
	}
	opts := WordToPDFOptions{PageRanges: "1-3,5", BookmarkMode: WordPDFBookmarkHeadings}.toConvert()
	if opts.PageRanges != "1-3,5" || opts.WordPDFBookmarkMode != WordPDFBookmarkHeadings {
		t.Fatalf("Word to PDF option mapping = (%q, %d)", opts.PageRanges, opts.WordPDFBookmarkMode)
	}
}

func TestImagePageAndTableOptions(t *testing.T) {
	opts := NewWordOptions()
	defaults := opts.toConvert()
	if defaults.EnableAutoPageSize || defaults.CustomPageWidth != 0 || defaults.CustomPageHeight != 0 || defaults.TableRecognitionAccuracy != TableRecognitionBalanced {
		t.Fatal("default image page sizing or table profile does not match the SDK")
	}
	opts.EnableAutoPageSize = true
	opts.CustomPageWidth, opts.CustomPageHeight = 595.28, 841.89
	opts.TableRecognitionAccuracy = TableRecognitionHighAccuracy
	got := opts.toConvert()
	if !got.EnableAutoPageSize || got.CustomPageWidth != 595.28 || got.CustomPageHeight != 841.89 || got.TableRecognitionAccuracy != TableRecognitionHighAccuracy {
		t.Fatal("image page sizing or table profile was not mapped")
	}
}

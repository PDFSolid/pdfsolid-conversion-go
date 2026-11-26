// Package pdfsolid provides Go language bindings for the PDFSolid Conversion SDK.
//
// It wraps the C SDK headers in include/ via cgo and exposes an idiomatic
// Go API mirroring the Java/Python bindings. It converts PDFs to formats
// such as Word and also converts DOCX to PDF via [StartWordToPDF].
//
// Typical usage:
//
//	if err := pdfsolid.LicenseVerify(license, "", appID); err != nil {
//	    log.Fatal(err)
//	}
//	pdfsolid.Initialize("./resource")
//	defer pdfsolid.Release()
//
//	opts := pdfsolid.NewWordOptions()
//	opts.EnableOCR = false
//	if err := pdfsolid.StartPDFToWord("in.pdf", "", "out.docx", opts, nil); err != nil {
//	    log.Fatal(err)
//	}
package pdfsolid

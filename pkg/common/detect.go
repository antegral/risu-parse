package common

import (
	"bytes"
	"path/filepath"
	"strings"
)

// FileType represents the detected file type
type FileType string

const (
	FileTypePNG      FileType = "png"
	FileTypeZIP      FileType = "zip"
	FileTypeJPEG     FileType = "jpeg"
	FileTypeRisum    FileType = "risum"
	FileTypeGzip     FileType = "gzip"
	FileTypeJSON     FileType = "json"
	FileTypeUnknown  FileType = "unknown"
)

// File signatures
var (
	PNGSignature  = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	ZIPSignature1 = []byte{0x50, 0x4B, 0x03, 0x04}
	ZIPSignature2 = []byte{0x50, 0x4B, 0x05, 0x06}
	JPEGSignature = []byte{0xFF, 0xD8, 0xFF}
	GzipSignature = []byte{0x1F, 0x8B}
)

// IsPNG checks if data starts with PNG signature
func IsPNG(data []byte) bool {
	return len(data) >= 8 && bytes.Equal(data[:8], PNGSignature)
}

// IsZIP checks if data starts with ZIP signature
func IsZIP(data []byte) bool {
	return len(data) >= 4 && (bytes.Equal(data[:4], ZIPSignature1) || bytes.Equal(data[:4], ZIPSignature2))
}

// FindZIPOffset finds the offset of ZIP signature in data (for hybrid files)
// Returns -1 if not found
func FindZIPOffset(data []byte) int {
	// Search for ZIP local file header signature
	for i := 0; i < len(data)-4; i++ {
		if bytes.Equal(data[i:i+4], ZIPSignature1) {
			return i
		}
	}
	return -1
}

// ContainsZIP checks if data contains ZIP signature anywhere (for hybrid JPEG+ZIP)
func ContainsZIP(data []byte) bool {
	return FindZIPOffset(data) >= 0
}

// IsJPEG checks if data starts with JPEG signature
func IsJPEG(data []byte) bool {
	return len(data) >= 3 && bytes.Equal(data[:3], JPEGSignature)
}

// IsRisum checks if data is a .risum file (magic number 111, version 0)
func IsRisum(data []byte) bool {
	return len(data) >= 2 && data[0] == 111 && data[1] == 0
}

// IsGzip checks if data starts with gzip signature
func IsGzip(data []byte) bool {
	return len(data) >= 2 && bytes.Equal(data[:2], GzipSignature)
}

// IsJSON checks if data starts with JSON object or array
func IsJSON(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	// Skip whitespace
	for i, b := range data {
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
			continue
		}
		// Check for JSON start
		return i < len(data) && (data[i] == '{' || data[i] == '[')
	}
	return false
}

// DetectFileType detects the file type based on content
func DetectFileType(data []byte) FileType {
	if IsPNG(data) {
		return FileTypePNG
	}
	if IsZIP(data) {
		return FileTypeZIP
	}
	if IsJPEG(data) {
		return FileTypeJPEG
	}
	if IsRisum(data) {
		return FileTypeRisum
	}
	if IsGzip(data) {
		return FileTypeGzip
	}
	if IsJSON(data) {
		return FileTypeJSON
	}
	return FileTypeUnknown
}

// RisuFileFormat represents the RisuAI file format
type RisuFileFormat string

const (
	FormatRisum        RisuFileFormat = "risum"         // .risum module
	FormatRisuPreset   RisuFileFormat = "risupreset"    // .risupreset preset
	FormatRisup        RisuFileFormat = "risup"         // .risup preset (RPack wrapped)
	FormatCharX        RisuFileFormat = "charx"         // .charx character (ZIP)
	FormatCharXJpeg    RisuFileFormat = "charx_jpeg"    // .jpg/.jpeg character (ZIP disguised)
	FormatPNGCard      RisuFileFormat = "png_card"      // PNG with tEXt chunks
	FormatJSONCard     RisuFileFormat = "json_card"     // JSON character card
	FormatJSONPreset   RisuFileFormat = "json_preset"   // JSON preset
	FormatJSONLorebook RisuFileFormat = "json_lorebook" // JSON lorebook
	FormatJSONRegex    RisuFileFormat = "json_regex"    // JSON regex
	FormatUnknown      RisuFileFormat = "unknown"
)

// DetectRisuFormat detects the RisuAI file format based on content and extension
func DetectRisuFormat(data []byte, filename string) RisuFileFormat {
	ext := strings.ToLower(filepath.Ext(filename))

	// Check by extension first
	switch ext {
	case ".risum":
		if IsRisum(data) {
			return FormatRisum
		}
	case ".risupreset":
		return FormatRisuPreset
	case ".risup":
		return FormatRisup
	case ".charx":
		if IsZIP(data) {
			return FormatCharX
		}
	case ".jpg", ".jpeg":
		// In RisuAI, .jpg/.jpeg can be:
		// 1. ZIP archives (CharX format) - starts with PK signature
		// 2. Hybrid JPEG+ZIP (actual JPEG with ZIP appended)
		if IsZIP(data) {
			return FormatCharXJpeg
		}
		// Check for hybrid format: JPEG with embedded ZIP
		if IsJPEG(data) && ContainsZIP(data) {
			return FormatCharXJpeg
		}
	case ".png":
		if IsPNG(data) {
			return FormatPNGCard
		}
	case ".json":
		if IsJSON(data) {
			// Need to parse JSON to determine exact type
			return FormatJSONCard // Default, will be refined during parsing
		}
	}

	// Fallback to content detection
	fileType := DetectFileType(data)
	switch fileType {
	case FileTypeRisum:
		return FormatRisum
	case FileTypeZIP:
		return FormatCharX
	case FileTypePNG:
		return FormatPNGCard
	case FileTypeJSON:
		return FormatJSONCard
	case FileTypeGzip:
		// Could be compressed preset
		return FormatRisuPreset
	}

	return FormatUnknown
}

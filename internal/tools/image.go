package tools

import (
	"encoding/base64"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"gitlab.com/bvgm/media-server/internal/env"
)

func Base64Picture(imagePath string) string {
	if imagePath == "" {
		return ""
	}

	var path, base64Encoding string
	path = env.GetConfig().General.AssetsPath

	bytes, err := os.ReadFile(filepath.Join(path, imagePath))
	if err != nil {
		slog.Warn("unable to read image file", "path", imagePath, "error", err)
		return base64Encoding
	}

	// Determine the content type of the image file
	mimeType := http.DetectContentType(bytes)

	switch mimeType {
	case "image/jpeg":
		base64Encoding += "data:image/jpeg;base64,"
	case "image/png":
		base64Encoding += "data:image/png;base64,"
	case "application/octet-stream":
		base64Encoding += "data:application/octet-stream;base64,"
	}

	base64Encoding += base64.StdEncoding.EncodeToString(bytes)
	return base64Encoding
}

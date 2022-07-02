package tools

import (
	"encoding/base64"
	"io/ioutil"
	"net/http"
	"path/filepath"

	log "github.com/sirupsen/logrus"
	"gitlab.com/bvgm/media-server/internal/env"
)

func Base64Picture(imagePath string) string {

	var path, base64Encoding string
	path = env.GetConfig().General.AssetsPath

	bytes, err := ioutil.ReadFile(filepath.Join(path, imagePath))
	if err != nil {
		log.Error("unable to read image file", err)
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

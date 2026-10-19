package upload

import (
	"bytes"
	"io"
	"mime/multipart"
	"os"
)

func BuildFileHeader(path, field, filename string) (*multipart.FileHeader, func(), error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile(field, filename)
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if _, err = io.Copy(part, file); err != nil {
		file.Close()
		return nil, nil, err
	}
	if err = writer.Close(); err != nil {
		file.Close()
		return nil, nil, err
	}
	reader := multipart.NewReader(bytes.NewReader(body.Bytes()), writer.Boundary())
	form, err := reader.ReadForm(64 << 20)
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	headers := form.File[field]
	if len(headers) == 0 {
		form.RemoveAll()
		file.Close()
		return nil, nil, io.ErrUnexpectedEOF
	}
	return headers[0], func() {
		form.RemoveAll()
		file.Close()
	}, nil
}

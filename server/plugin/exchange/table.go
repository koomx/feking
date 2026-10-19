package exchange

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func Write(format string, rows [][]string) ([]byte, string, error) {
	if format == "csv" {
		body, err := writeCSV(rows)
		return body, "text/csv; charset=utf-8", err
	}
	body, err := writeXLSX(rows)
	return body, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", err
}

func Read(filename string, src io.Reader) ([][]string, error) {
	raw, err := io.ReadAll(io.LimitReader(src, 8<<20))
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(strings.ToLower(filename), ".csv") || !bytes.HasPrefix(raw, []byte("PK")) {
		return readCSV(raw)
	}
	file, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.New("无法读取 Excel")
	}
	defer file.Close()
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel 没有工作表")
	}
	return file.GetRows(sheets[0])
}

func writeCSV(rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(&buf)
	if err := writer.WriteAll(rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeXLSX(rows [][]string) ([]byte, error) {
	file := excelize.NewFile()
	defer file.Close()
	sheet := file.GetSheetName(0)
	for i, row := range rows {
		for j, value := range row {
			cell, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				return nil, err
			}
			if err = file.SetCellValue(sheet, cell, value); err != nil {
				return nil, err
			}
		}
	}
	buf, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readCSV(raw []byte) ([][]string, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("CSV 需要 UTF-8 编码")
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, errors.New("无法读取 CSV")
	}
	return rows, nil
}

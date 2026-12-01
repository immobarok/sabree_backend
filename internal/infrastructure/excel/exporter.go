package excel

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

func ExportSheet(sheetName string, headers []string, rows [][]any) (*bytes.Buffer, error) {
	if sheetName == "" {
		sheetName = "Sheet1"
	}

	f := excelize.NewFile()
	defer f.Close()

	defaultSheet := f.GetSheetName(0)
	if defaultSheet != sheetName {
		if err := f.SetSheetName(defaultSheet, sheetName); err != nil {
			return nil, fmt.Errorf("rename sheet: %w", err)
		}
	}

	headerRow := make([]any, len(headers))
	for i, h := range headers {
		headerRow[i] = h
	}
	if err := f.SetSheetRow(sheetName, "A1", &headerRow); err != nil {
		return nil, fmt.Errorf("write header row: %w", err)
	}

	for idx, row := range rows {
		cell := fmt.Sprintf("A%d", idx+2)
		rowCopy := row
		if err := f.SetSheetRow(sheetName, cell, &rowCopy); err != nil {
			return nil, fmt.Errorf("write row %d: %w", idx+2, err)
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("encode xlsx: %w", err)
	}
	return buf, nil
}

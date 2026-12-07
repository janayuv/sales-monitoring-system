package spreadsheet

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	apperrors "salesmonitor/backend/internal/domain/errors"

	"github.com/shakinm/xlsReader/xls"
	"github.com/xuri/excelize/v2"
)

// ReadRows uniformly parses .xlsx, legacy .xls, or .csv files into [][]string rows.
func ReadRows(filePath string) ([][]string, error) {
	clean := filepath.Clean(filePath)
	ext := strings.ToLower(filepath.Ext(clean))
	switch ext {
	case ".xlsx", ".xlsm":
		f, err := excelize.OpenFile(clean)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeValidation, "failed to open XLSX workbook", err)
		}
		defer func() { _ = f.Close() }()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, apperrors.New(apperrors.CodeValidation, "workbook contains no worksheets")
		}
		rows, err := f.GetRows(sheets[0])
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeValidation, "failed reading worksheet rows", err)
		}
		return rows, nil

	case ".xls":
		wb, err := xls.OpenFile(clean)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeValidation, "failed to open legacy XLS workbook", err)
		}
		sheet, err := wb.GetSheet(0)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeValidation, "failed reading first worksheet from XLS", err)
		}
		numRows := sheet.GetNumberRows()
		rows := make([][]string, 0, numRows)
		for i := 0; i < numRows; i++ {
			r, err := sheet.GetRow(i)
			if err != nil || r == nil {
				rows = append(rows, []string{})
				continue
			}
			cols := r.GetCols()
			line := make([]string, len(cols))
			for j, cell := range cols {
				if cell != nil {
					line[j] = strings.TrimSpace(cell.GetString())
				}
			}
			rows = append(rows, line)
		}
		return rows, nil

	case ".csv":
		raw, err := os.ReadFile(clean)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeValidation, "failed reading CSV file", err)
		}
		raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
		reader := csv.NewReader(bytes.NewReader(raw))
		reader.FieldsPerRecord = -1
		var out [][]string
		for {
			rec, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, apperrors.Wrap(apperrors.CodeValidation, "CSV parse error", err)
			}
			for i := range rec {
				rec[i] = strings.TrimSpace(rec[i])
			}
			out = append(out, rec)
		}
		return out, nil

	default:
		return nil, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("unsupported spreadsheet format %q (allowed: .xlsx, .xls, .csv)", ext))
	}
}

// ParseDate normalizes Excel serial numbers and DD-MM-YYYY / DD/MM/YYYY / YYYY-MM-DD strings into YYYY-MM-DD.
func ParseDate(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", apperrors.New(apperrors.CodeValidation, "empty date")
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 20000 && f < 80000 {
		t, err := excelize.ExcelDateToTime(f, false)
		if err == nil {
			return t.Format("2006-01-02"), nil
		}
	}

	formats := []string{
		"2006-01-02",
		"02-01-2006",
		"02/01/2006",
		"2-1-2006",
		"2/1/2006",
		"02-Jan-2006",
		"02-Jan-06",
		"2006/01/02",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", apperrors.New(apperrors.CodeValidation, fmt.Sprintf("unrecognized date format: %q", s))
}

// ParseFixedE4 parses a numeric cell into integer 1e-4 units safely.
func ParseFixedE4(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, nil
	}
	s = strings.NewReplacer(",", "", "₹", "", "$", "", " ", "").Replace(s)
	val, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("invalid numeric value %q", raw))
	}
	return int64(math.Round(val * 10000.0)), nil
}

// ParsePaise parses a numeric currency cell into integer paise (1e-2 INR) safely.
func ParsePaise(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, nil
	}
	s = strings.NewReplacer(",", "", "₹", "", "$", "", " ", "").Replace(s)
	val, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("invalid amount %q", raw))
	}
	return int64(math.Round(val * 100.0)), nil
}

// ParseBps parses a GST rate cell (e.g. "18" or "18%" or "9.0") into basis points (1800, 900).
func ParseBps(raw string) (int64, error) {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	if s == "" {
		return 0, nil
	}
	val, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, apperrors.New(apperrors.CodeValidation, fmt.Sprintf("invalid GST rate %q", raw))
	}
	return int64(math.Round(val * 100.0)), nil
}

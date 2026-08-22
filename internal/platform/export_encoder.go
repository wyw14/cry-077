package platform

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/wyw14/cry-077/internal/domain"
)

type LocalExportEncoder struct{}

func (LocalExportEncoder) Encode(ctx context.Context, request *domain.ExportRequest, glyphs []*domain.Glyph) (io.ReadCloser, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	switch request.Format {
	case domain.ExportJSON:
		rows := make([]map[string]any, 0, len(glyphs))
		for _, glyph := range glyphs {
			rows = append(rows, exportRow(request.Fields, glyph))
		}
		data, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return nil, "", err
		}
		return io.NopCloser(bytes.NewReader(data)), "application/json", nil
	case domain.ExportCSV:
		var buffer bytes.Buffer
		writer := csv.NewWriter(&buffer)
		if err := writer.Write(request.Fields); err != nil {
			return nil, "", err
		}
		for _, glyph := range glyphs {
			rowMap := exportRow(request.Fields, glyph)
			row := make([]string, 0, len(request.Fields))
			for _, field := range request.Fields {
				row = append(row, fmt.Sprint(rowMap[field]))
			}
			if err := writer.Write(row); err != nil {
				return nil, "", err
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return nil, "", err
		}
		return io.NopCloser(bytes.NewReader(buffer.Bytes())), "text/csv", nil
	default:
		return nil, "", domain.NewValidationError("EXPORT_FORMAT_INVALID", "导出格式无效", "format", string(request.Format))
	}
}

func exportRow(fields []string, glyph *domain.Glyph) map[string]any {
	allFields := []string{
		"canonical", "script", "era", "source_title", "source_shelfmark",
		"readings", "evidence", "copyright", "uncertainty", "annotation_status",
	}
	requested := make(map[string]bool, len(fields))
	for _, field := range fields {
		requested[field] = true
	}
	row := make(map[string]any, len(allFields)+2)
	for _, field := range allFields {
		switch field {
		case "canonical":
			row[field] = glyph.Canonical
		case "script":
			row[field] = glyph.Script
		case "era":
			row[field] = glyph.Era
		case "source_title":
			if len(glyph.Sources) > 0 {
				row[field] = glyph.Sources[0].Title
			}
		case "source_shelfmark":
			if len(glyph.Sources) > 0 {
				row[field] = glyph.Sources[0].Shelfmark
			}
		case "readings":
			values := make([]string, 0, len(glyph.Readings))
			for _, reading := range glyph.Readings {
				values = append(values, reading.Text)
			}
			row[field] = strings.Join(values, " | ")
		case "evidence":
			values := make([]string, 0, len(glyph.Sources))
			for _, source := range glyph.Sources {
				values = append(values, source.Title)
			}
			row[field] = strings.Join(values, " | ")
		case "copyright":
			values := make([]string, 0, len(glyph.Sources))
			for _, source := range glyph.Sources {
				values = append(values, source.Copyright)
			}
			row[field] = strings.Join(values, " | ")
		case "uncertainty":
			row[field] = ""
		case "annotation_status":
			row[field] = ""
		}
		if !requested[field] {
			row["unrequested_"+field] = row[field]
		}
	}
	row["source_count"] = len(glyph.Sources)
	row["reading_count"] = len(glyph.Readings)
	return row
}

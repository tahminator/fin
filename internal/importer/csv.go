package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/tahminator/fin/internal/domain"
)

const maxRows = 20000

var (
	amountPattern = regexp.MustCompile(`^\d+(\.\d{1,4})?$`)
	spaces        = regexp.MustCompile(`\s+`)
)

type column struct {
	key     string
	headers []string
}

type table struct {
	index map[string]int
	rows  [][]string
	lines []int
}

type record struct {
	line   int
	fields []string
	index  map[string]int
}

func readTable(r io.Reader, columns []column) (table, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return table{}, fmt.Errorf("%w: the file is empty", domain.ErrInvalidImport)
	}

	if err != nil {
		return table{}, fmt.Errorf("%w: %s", domain.ErrInvalidImport, csvError(err))
	}

	index, err := mapHeader(header, columns)
	if err != nil {
		return table{}, err
	}

	data := table{index: index}

	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return data, nil
		}

		if err != nil {
			return table{}, fmt.Errorf("%w: %s", domain.ErrInvalidImport, csvError(err))
		}

		if len(data.rows) == maxRows {
			return table{}, fmt.Errorf("%w: the file has more than %d rows", domain.ErrInvalidImport, maxRows)
		}

		line, _ := reader.FieldPos(0)
		data.rows = append(data.rows, fields)
		data.lines = append(data.lines, line)
	}
}

func csvError(err error) string {
	var parseErr *csv.ParseError

	if errors.As(err, &parseErr) {
		return fmt.Sprintf("line %d is not valid CSV", parseErr.Line)
	}

	return "the file is not valid CSV"
}

func mapHeader(header []string, columns []column) (map[string]int, error) {
	positions := map[string]int{}

	for i, name := range header {
		positions[normalizeHeader(name)] = i
	}

	index := map[string]int{}

	var missing []string

	for _, col := range columns {
		found := false

		for _, name := range col.headers {
			if position, ok := positions[normalizeHeader(name)]; ok {
				index[col.key] = position
				found = true

				break
			}
		}

		if !found {
			missing = append(missing, col.headers[0])
		}
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("%w: missing column %s", domain.ErrInvalidImport, strings.Join(missing, ", "))
	}

	return index, nil
}

func normalizeHeader(name string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
}

func (t table) records() []record {
	records := make([]record, 0, len(t.rows))

	for i, fields := range t.rows {
		if blank(fields) {
			continue
		}

		records = append(records, record{line: t.lines[i], fields: fields, index: t.index})
	}

	return records
}

func blank(fields []string) bool {
	for _, field := range fields {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}

	return true
}

func (r record) get(key string) string {
	position, ok := r.index[key]
	if !ok || position >= len(r.fields) {
		return ""
	}

	return strings.TrimSpace(r.fields[position])
}

func (r record) invalid(format string, args ...any) error {
	return fmt.Errorf("%w: line %d: %s", domain.ErrInvalidImport, r.line, fmt.Sprintf(format, args...))
}

func parseDate(value string, layouts []string) (time.Time, bool) {
	for _, layout := range layouts {
		date, err := time.Parse(layout, value)
		if err == nil {
			return date, true
		}
	}

	return time.Time{}, false
}

func parseAmount(value string) (string, bool) {
	cleaned := strings.NewReplacer("$", "", ",", "", " ", "").Replace(value)
	if cleaned == "" {
		return "", true
	}

	if !amountPattern.MatchString(cleaned) {
		return "", false
	}

	if strings.Trim(cleaned, "0.") == "" {
		return "", true
	}

	return cleaned, true
}

func collapseSpaces(value string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(value, " "))
}

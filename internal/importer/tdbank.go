package importer

import (
	"io"
	"strings"
	"time"

	"github.com/tahminator/fin/internal/domain"
)

type TDBank struct{}

var (
	tdBankColumns = []column{
		{key: "date", headers: []string{"Date", "Posted Date", "Transaction Date"}},
		{key: "account", headers: []string{"Account Number"}},
		{key: "type", headers: []string{"Transaction Type"}},
		{key: "description", headers: []string{"Description"}},
		{key: "debit", headers: []string{"Debit"}},
		{key: "credit", headers: []string{"Credit"}},
	}

	tdBankDateLayouts = []string{time.DateOnly, "01/02/2006", "1/2/2006"}

	transferWords = []string{"ZELLE", "XFER", "TRANSFER", "VENMO"}
	paymentWords  = []string{"PYMT", "PAYMENT", "EPAY", "AUTOPAY"}
)

func (TDBank) Format() domain.ImportFormat {
	return domain.ImportFormatTDBank
}

func (TDBank) Institution() string {
	return "TD Bank"
}

func (TDBank) Supports(connection domain.Connection) bool {
	return matchesInstitution(connection, []string{"ins_14"}, []string{"TD Bank"})
}

func (TDBank) Parse(r io.Reader) ([]domain.ImportedRow, error) {
	data, err := readTable(r, tdBankColumns)
	if err != nil {
		return nil, err
	}

	records := data.records()
	rows := make([]domain.ImportedRow, 0, len(records))

	for _, rec := range records {
		row, err := tdBankRow(rec)
		if err != nil {
			return nil, err
		}

		rows = append(rows, row)
	}

	return rows, nil
}

func tdBankRow(rec record) (domain.ImportedRow, error) {
	date, ok := parseDate(rec.get("date"), tdBankDateLayouts)
	if !ok {
		return domain.ImportedRow{}, rec.invalid("%q is not a date", rec.get("date"))
	}

	debit, ok := parseAmount(rec.get("debit"))
	if !ok {
		return domain.ImportedRow{}, rec.invalid("debit %q is not an amount", rec.get("debit"))
	}

	credit, ok := parseAmount(rec.get("credit"))
	if !ok {
		return domain.ImportedRow{}, rec.invalid("credit %q is not an amount", rec.get("credit"))
	}

	if (debit == "") == (credit == "") {
		return domain.ImportedRow{}, rec.invalid("needs exactly one of debit or credit")
	}

	amount := credit
	if debit != "" {
		amount = "-" + debit
	}

	description := collapseSpaces(rec.get("description"))
	if description == "" {
		description = collapseSpaces(rec.get("type"))
	}

	if description == "" {
		return domain.ImportedRow{}, rec.invalid("has no description")
	}

	return domain.ImportedRow{
		Line:          rec.line,
		PostedOn:      date,
		Amount:        amount,
		Description:   description,
		AccountNumber: rec.get("account"),
		Category:      tdBankCategory(strings.ToUpper(rec.get("type")), strings.ToUpper(description), debit != ""),
	}, nil
}

func tdBankCategory(kind, description string, outflow bool) *string {
	var category string

	switch {
	case !outflow && (kind == "DIRECTDEP" || strings.Contains(description, "PAYROLL")):
		category = "INCOME"
	case containsAny(description, transferWords) && outflow:
		category = "TRANSFER_OUT"
	case containsAny(description, transferWords):
		category = "TRANSFER_IN"
	case outflow && containsAny(description, paymentWords):
		category = "LOAN_PAYMENTS"
	default:
		return nil
	}

	return &category
}

func containsAny(value string, words []string) bool {
	for _, word := range words {
		if strings.Contains(value, word) {
			return true
		}
	}

	return false
}

package importer

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tahminator/fin/internal/domain"
)

const tdBankExport = "\ufeffDate,Bank RTN,Account Number,Transaction Type,Description,Debit,Credit,Check Number,Account Running Balance\n" +
	"2024-01-29,011103093,4370299103,DIRECTDEP,E6XUNITED TECHNO DIRECT DEP ,,1249.54,,4135.32\n" +
	"2024-01-17,011103093,4370299103,CHECK,CHECK # 168,64,,168,3370.44\n" +
	"\n" +
	"01/17/2024,011103093,4370299103,DIRECTDEBIT,PLANET FIT       CLUB FEES ,\"1,010.00\",,,3675.07\n" +
	"2024-01-16,011103093,4370299103,DEBIT,TD ZELLE SENT 625400M0K2YJ Zelle ADA ,25,,,3685.07\n" +
	"2024-01-15,011103093,4370299103,DEBIT,CHASE CREDIT CRD EPAY ,400.10,,,3710.07\n"

func TestTDBankParse(t *testing.T) {
	rows, err := TDBank{}.Parse(strings.NewReader(tdBankExport))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := []struct {
		line        int
		date        string
		amount      string
		description string
		category    string
	}{
		{2, "2024-01-29", "1249.54", "E6XUNITED TECHNO DIRECT DEP", "INCOME"},
		{3, "2024-01-17", "-64", "CHECK # 168", ""},
		{5, "2024-01-17", "-1010.00", "PLANET FIT CLUB FEES", ""},
		{6, "2024-01-16", "-25", "TD ZELLE SENT 625400M0K2YJ Zelle ADA", "TRANSFER_OUT"},
		{7, "2024-01-15", "-400.10", "CHASE CREDIT CRD EPAY", "LOAN_PAYMENTS"},
	}

	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}

	for i, row := range rows {
		expected := want[i]
		category := ""

		if row.Category != nil {
			category = *row.Category
		}

		if row.Line != expected.line ||
			row.PostedOn.Format(time.DateOnly) != expected.date ||
			row.Amount != expected.amount ||
			row.Description != expected.description ||
			category != expected.category ||
			row.AccountNumber != "4370299103" {
			t.Errorf("row %d = %+v (category %q), want %+v", i, row, category, expected)
		}
	}
}

func TestTDBankParseRejects(t *testing.T) {
	header := "Date,Account Number,Transaction Type,Description,Debit,Credit\n"

	tests := []struct {
		name string
		file string
		want string
	}{
		{"empty", "", "the file is empty"},
		{"missing column", "Date,Description,Debit\n", "missing column Account Number, Transaction Type, Credit"},
		{"bad date", header + "Jan 5,1,DEBIT,X,1,\n", `line 2: "Jan 5" is not a date`},
		{"bad amount", header + "2024-01-05,1,DEBIT,X,abc,\n", `line 2: debit "abc" is not an amount`},
		{"both amounts", header + "2024-01-05,1,DEBIT,X,1,2\n", "line 2: needs exactly one of debit or credit"},
		{"no amount", header + "2024-01-05,1,DEBIT,X,0.00,\n", "line 2: needs exactly one of debit or credit"},
		{"broken csv", header + "2024-01-05,1,DEBIT,\"X,1,\n", "is not valid CSV"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := TDBank{}.Parse(strings.NewReader(tt.file))
			if !errors.Is(err, domain.ErrInvalidImport) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want ErrInvalidImport containing %q", err, tt.want)
			}
		})
	}
}

func TestRegistryFor(t *testing.T) {
	td := "TD Bank"
	tdID := "ins_14"
	chase := "Chase"

	tests := []struct {
		name       string
		connection domain.Connection
		want       bool
	}{
		{"by name", domain.Connection{InstitutionName: &td}, true},
		{"by id", domain.Connection{InstitutionID: &tdID, InstitutionName: &chase}, true},
		{"other bank", domain.Connection{InstitutionName: &chase}, false},
		{"unknown", domain.Connection{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser, ok := Default().For(tt.connection)
			if ok != tt.want {
				t.Fatalf("For = %v, want %v", ok, tt.want)
			}

			if ok && parser.Format() != domain.ImportFormatTDBank {
				t.Fatalf("Format = %q", parser.Format())
			}
		})
	}
}

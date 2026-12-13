package plaid

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	plaidsdk "github.com/plaid/plaid-go/v50"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/provider"
)

const (
	itemLoginRequired         = "ITEM_LOGIN_REQUIRED"
	additionalConsentRequired = "ADDITIONAL_CONSENT_REQUIRED"
	noInvestmentAccounts      = "NO_INVESTMENT_ACCOUNTS"
	productsNotSupported      = "PRODUCTS_NOT_SUPPORTED"
)

type plaidError interface {
	GetBody() *plaidsdk.PlaidError
}

type Error struct {
	Type    string
	Code    string
	Message string
	cause   error
}

func (e *Error) Error() string {
	return fmt.Sprintf("plaid %s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.cause
}

func mapError(err error) error {
	if err == nil {
		return nil
	}

	var plaidErr plaidError

	if !errors.As(err, &plaidErr) || plaidErr.GetBody() == nil {
		return fmt.Errorf("plaid: %w", err)
	}

	body := plaidErr.GetBody()

	switch body.ErrorCode {
	case itemLoginRequired, additionalConsentRequired:
		return fmt.Errorf("%w: %s", domain.ErrReauthRequired, body.ErrorMessage)
	case noInvestmentAccounts, productsNotSupported:
		return fmt.Errorf("%w: %s", domain.ErrUnsupported, body.ErrorMessage)
	}

	return &Error{Type: string(body.ErrorType), Code: body.ErrorCode, Message: body.ErrorMessage, cause: err}
}

func keysError(err error) error {
	if err == nil {
		return nil
	}

	var mapped *Error

	if !errors.As(err, &mapped) || isTransient(mapped.Type) {
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}

	return fmt.Errorf("%w: Plaid rejected these keys: %s", domain.ErrInvalidKeys, mapped.Message)
}

func isTransient(errorType string) bool {
	return errorType == string(plaidsdk.PlaidErrorTypeAPIError) ||
		errorType == string(plaidsdk.PlaidErrorTypeRateLimitExceeded) ||
		errorType == string(plaidsdk.PlaidErrorTypeInstitutionError)
}

func mapAccount(account *plaidsdk.AccountBase) provider.Account {
	mapped := provider.Account{
		ExternalID:   account.AccountID,
		Name:         account.Name,
		OfficialName: account.OfficialName,
		Mask:         account.Mask,
		Type:         mapAccountType(account.Type),
	}

	if account.Subtype != nil {
		subtype := string(*account.Subtype)
		mapped.Subtype = &subtype
	}

	if balances := account.Balances; balances != nil {
		mapped.CurrentBalance = formatBalance(balances.Current)
		mapped.AvailableBalance = formatBalance(balances.Available)
		mapped.Currency = currencyOf(balances.IsoCurrencyCode, balances.UnofficialCurrencyCode)
	}

	return mapped
}

func mapAccountType(accountType plaidsdk.AccountType) domain.AccountType {
	switch accountType {
	case plaidsdk.AccountTypeDepository:
		return domain.AccountTypeDepository
	case plaidsdk.AccountTypeCredit:
		return domain.AccountTypeCredit
	case plaidsdk.AccountTypeLoan:
		return domain.AccountTypeLoan
	case plaidsdk.AccountTypeInvestment, plaidsdk.AccountTypeBrokerage:
		return domain.AccountTypeInvestment
	case plaidsdk.AccountTypeOther:
		return domain.AccountTypeOther
	}

	return domain.AccountTypeOther
}

func mapTransactions(transactions []*plaidsdk.Transaction) []provider.Transaction {
	mapped := make([]provider.Transaction, 0, len(transactions))

	for _, transaction := range transactions {
		mapped = append(mapped, mapTransaction(transaction))
	}

	return mapped
}

func mapTransaction(transaction *plaidsdk.Transaction) provider.Transaction {
	mapped := provider.Transaction{
		ExternalID:        transaction.TransactionID,
		AccountExternalID: transaction.AccountID,
		Amount:            formatAmount(transaction.Amount),
		Currency:          currencyOf(transaction.IsoCurrencyCode, transaction.UnofficialCurrencyCode),
		PostedOn:          transaction.Date,
		AuthorizedOn:      transaction.AuthorizedDate,
		Name:              transaction.Name,
		MerchantName:      transaction.MerchantName,
		Pending:           transaction.Pending,
	}

	if pendingID := transaction.PendingTransactionID; pendingID != nil && *pendingID != "" {
		mapped.PendingExternalID = pendingID
	}

	if category := transaction.PersonalFinanceCategory; category != nil && category.Primary != "" {
		mapped.Category = &category.Primary
	}

	mapped.Location = mapLocation(transaction.Location)

	return mapped
}

func mapLocation(location *plaidsdk.Location) *provider.Location {
	if location == nil {
		return nil
	}

	mapped := provider.Location{
		Address:    nonEmpty(location.Address),
		City:       nonEmpty(location.City),
		Region:     nonEmpty(location.Region),
		PostalCode: nonEmpty(location.PostalCode),
		Country:    nonEmpty(location.Country),
	}

	if validCoordinates(location.Lat, location.Lon) {
		mapped.Latitude, mapped.Longitude = location.Lat, location.Lon
	}

	if mapped.Latitude == nil && mapped.City == nil {
		return nil
	}

	return &mapped
}

func validCoordinates(lat, lon *float64) bool {
	if lat == nil || lon == nil {
		return false
	}

	return !math.IsNaN(*lat) && !math.IsNaN(*lon) &&
		*lat >= -90 && *lat <= 90 && *lon >= -180 && *lon <= 180 &&
		(*lat != 0 || *lon != 0)
}

func nonEmpty(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}

	return value
}

func formatAmount(plaidAmount float64) string {
	if plaidAmount == 0 {
		return "0"
	}

	return strconv.FormatFloat(-plaidAmount, 'f', -1, 64)
}

func formatBalance(balance *float64) *string {
	if balance == nil {
		return nil
	}

	formatted := strconv.FormatFloat(*balance, 'f', -1, 64)

	return &formatted
}

func currencyOf(iso, unofficial *string) *string {
	if iso != nil {
		return iso
	}

	return unofficial
}

func mapInvestmentSecurities(securities []*plaidsdk.Security) []provider.InvestmentSecurity {
	mapped := make([]provider.InvestmentSecurity, 0, len(securities))
	for _, security := range securities {
		if security != nil {
			mapped = append(mapped, mapInvestmentSecurity(security))
		}
	}

	return mapped
}

func mapInvestmentSecurity(security *plaidsdk.Security) provider.InvestmentSecurity {
	return provider.InvestmentSecurity{
		ExternalID: security.SecurityID,
		Name:       security.Name,
		Ticker:     security.TickerSymbol,
		Type:       security.Type,
		Subtype:    security.Subtype,
		Currency:   currencyOf(security.IsoCurrencyCode, security.UnofficialCurrencyCode),
	}
}

func mapInvestmentHolding(holding *plaidsdk.Holding) provider.InvestmentHolding {
	mapped := provider.InvestmentHolding{
		AccountExternalID:    holding.AccountID,
		SecurityExternalID:   holding.SecurityID,
		InstitutionPrice:     formatInvestmentDecimal(holding.InstitutionPrice),
		InstitutionPriceAsOf: holding.InstitutionPriceAsOf,
		InstitutionValue:     formatInvestmentDecimal(holding.InstitutionValue),
		Quantity:             formatInvestmentDecimal(holding.Quantity),
		Currency:             currencyOf(holding.IsoCurrencyCode, holding.UnofficialCurrencyCode),
	}

	if holding.CostBasis != nil {
		costBasis := formatInvestmentDecimal(*holding.CostBasis)
		mapped.CostBasis = &costBasis
	}

	if holding.VestedQuantity != nil {
		vestedQuantity := formatInvestmentDecimal(*holding.VestedQuantity)
		mapped.VestedQuantity = &vestedQuantity
	}

	if holding.VestedValue != nil {
		vestedValue := formatInvestmentDecimal(*holding.VestedValue)
		mapped.VestedValue = &vestedValue
	}

	return mapped
}

func mapInvestmentTransaction(transaction *plaidsdk.InvestmentTransaction) provider.InvestmentTransaction {
	mapped := provider.InvestmentTransaction{
		ExternalID:          transaction.InvestmentTransactionID,
		CancelExternalID:    transaction.CancelTransactionID,
		AccountExternalID:   transaction.AccountID,
		SecurityExternalID:  transaction.SecurityID,
		PostedOn:            transaction.Date,
		TransactionDateTime: transaction.TransactionDatetime,
		Name:                transaction.Name,
		Quantity:            formatInvestmentDecimal(transaction.Quantity),
		Amount:              formatAmount(transaction.Amount),
		Price:               formatInvestmentDecimal(transaction.Price),
		Type:                string(transaction.Type),
		Subtype:             string(transaction.Subtype),
		Currency:            currencyOf(transaction.IsoCurrencyCode, transaction.UnofficialCurrencyCode),
	}

	if transaction.Fees != nil {
		fees := formatInvestmentDecimal(*transaction.Fees)
		mapped.Fees = &fees
	}

	return mapped
}

func formatInvestmentDecimal(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

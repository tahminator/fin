package postgres

import (
	"time"
	"uuid"

	"github.com/tahminator/fin/internal/domain"
)

type transactionColumns struct {
	accountIDs    []uuid.UUID
	externalIDs   []string
	amounts       []string
	currencies    []*string
	postedOn      []time.Time
	authorizedOn  []*time.Time
	names         []string
	merchantNames []*string
	categories    []*string
	pending       []bool
	pendingIDs    []*string
	latitudes     []*float64
	longitudes    []*float64
	addresses     []*string
	cities        []*string
	regions       []*string
	postalCodes   []*string
	countries     []*string
}

func newTransactionColumns(transactions []domain.Transaction) transactionColumns {
	var columns transactionColumns

	for _, transaction := range transactions {
		columns.accountIDs = append(columns.accountIDs, transaction.AccountID)
		columns.externalIDs = append(columns.externalIDs, transaction.ExternalID)
		columns.amounts = append(columns.amounts, transaction.Amount)
		columns.currencies = append(columns.currencies, transaction.Currency)
		columns.postedOn = append(columns.postedOn, transaction.PostedOn)
		columns.authorizedOn = append(columns.authorizedOn, transaction.AuthorizedOn)
		columns.names = append(columns.names, transaction.Name)
		columns.merchantNames = append(columns.merchantNames, transaction.MerchantName)
		columns.categories = append(columns.categories, transaction.Category)
		columns.pending = append(columns.pending, transaction.Pending)
		columns.pendingIDs = append(columns.pendingIDs, transaction.PendingExternalID)
		columns.appendLocation(transaction.Location)
	}

	return columns
}

func (c *transactionColumns) appendLocation(location *domain.TransactionLocation) {
	if location == nil {
		c.latitudes = append(c.latitudes, nil)
		c.longitudes = append(c.longitudes, nil)
		c.addresses = append(c.addresses, nil)
		c.cities = append(c.cities, nil)
		c.regions = append(c.regions, nil)
		c.postalCodes = append(c.postalCodes, nil)
		c.countries = append(c.countries, nil)

		return
	}

	c.latitudes = append(c.latitudes, location.Latitude)
	c.longitudes = append(c.longitudes, location.Longitude)
	c.addresses = append(c.addresses, location.Address)
	c.cities = append(c.cities, location.City)
	c.regions = append(c.regions, location.Region)
	c.postalCodes = append(c.postalCodes, location.PostalCode)
	c.countries = append(c.countries, location.Country)
}

package domain

import "time"

type CurrencyBalance struct {
	Currency    string `db:"currency"`
	Assets      string `db:"assets"`
	Liabilities string `db:"liabilities"`
	Net         string `db:"net"`
}

type SummaryCounts struct {
	Connections       int `db:"connections"`
	ConnectionsLinked int `db:"connections_linked"`
	Accounts          int `db:"accounts"`
}

type DailyCashFlow struct {
	Currency string    `db:"currency"`
	Day      time.Time `db:"day"`
	In       string    `db:"money_in"`
	Out      string    `db:"money_out"`
}

type DailyNetWorth struct {
	Currency string    `db:"currency"`
	Day      time.Time `db:"day"`
	Net      string    `db:"net"`
}

const UncategorizedSpending = "UNCATEGORIZED"

type CategorySpending struct {
	Currency string  `db:"currency"`
	Category *string `db:"category"`
	Spent    string  `db:"spent"`
}

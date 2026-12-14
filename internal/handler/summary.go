package handler

import (
	"context"
	"net/http"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/fin/internal/domain"
	"github.com/tahminator/fin/internal/repository"
)

type CurrencyBalance struct {
	Currency    string `json:"currency"`
	Assets      string `json:"assets" doc:"Decimal string"`
	Liabilities string `json:"liabilities" doc:"Decimal string"`
	Net         string `json:"net" doc:"Decimal string"`
}

func newCurrencyBalance(balance domain.CurrencyBalance) CurrencyBalance {
	return CurrencyBalance{
		Currency:    balance.Currency,
		Assets:      balance.Assets,
		Liabilities: balance.Liabilities,
		Net:         balance.Net,
	}
}

type Summary struct {
	Balances          []CurrencyBalance `json:"balances" nullable:"false"`
	ConnectionCount   int               `json:"connectionCount"`
	ConnectionsLinked int               `json:"connectionsLinked" doc:"Banks ever linked, including removed ones; counts toward the 10 on Plaid's Trial plan"`
	AccountCount      int               `json:"accountCount"`
}

type SummaryInput struct {
	ExcludeAccountID   []string             `query:"excludeAccountId,explode" format:"uuid" doc:"Account IDs to exclude from balances"`
	ExcludeAccountType []domain.AccountType `query:"excludeAccountType,explode" enum:"depository,credit,loan,investment,other" doc:"Account types to exclude from balances"`
}

type SummaryOutput struct {
	Body Summary
}

type CashFlowDay struct {
	Date string `json:"date" format:"date"`
	In   string `json:"in" doc:"Decimal string; money received"`
	Out  string `json:"out" doc:"Decimal string; money spent, as a positive amount"`
}

type CurrencyCashFlow struct {
	Currency string        `json:"currency"`
	Days     []CashFlowDay `json:"days" nullable:"false"`
}

type CashFlow struct {
	Currencies []CurrencyCashFlow `json:"currencies" nullable:"false"`
}

func newCashFlow(flows []domain.DailyCashFlow) CashFlow {
	currencies := []CurrencyCashFlow{}

	for _, flow := range flows {
		if len(currencies) == 0 || currencies[len(currencies)-1].Currency != flow.Currency {
			currencies = append(currencies, CurrencyCashFlow{Currency: flow.Currency, Days: []CashFlowDay{}})
		}

		current := &currencies[len(currencies)-1]
		current.Days = append(current.Days, CashFlowDay{Date: flow.Day.Format(dateLayout), In: flow.In, Out: flow.Out})
	}

	return CashFlow{Currencies: currencies}
}

type SummaryWindowInput struct {
	Days               int                  `query:"days" minimum:"1" maximum:"365" default:"30" doc:"Number of days, ending today"`
	All                bool                 `query:"all" doc:"Cover every transaction up to today; days is ignored"`
	ExcludeAccountID   []string             `query:"excludeAccountId,explode" format:"uuid" doc:"Account IDs to exclude"`
	ExcludeAccountType []domain.AccountType `query:"excludeAccountType,explode" enum:"depository,credit,loan,investment,other" doc:"Account types to exclude"`
}

func parseExcludeAccountIDs(raw []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))

	for _, value := range raw {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("excludeAccountId must be a UUID")
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func (input *SummaryWindowInput) window() *int {
	if input.All {
		return nil
	}

	return &input.Days
}

type CashFlowOutput struct {
	Body CashFlow
}

type NetWorthDay struct {
	Date string `json:"date" format:"date"`
	Net  string `json:"net" doc:"Decimal string; assets minus liabilities at the end of the day"`
}

type CurrencyNetWorth struct {
	Currency string        `json:"currency"`
	Days     []NetWorthDay `json:"days" nullable:"false" doc:"Oldest first, from the first recorded balance in the window through today"`
}

type NetWorthHistory struct {
	Currencies []CurrencyNetWorth `json:"currencies" nullable:"false"`
}

func newNetWorthHistory(points []domain.DailyNetWorth) NetWorthHistory {
	currencies := []CurrencyNetWorth{}

	for _, point := range points {
		if len(currencies) == 0 || currencies[len(currencies)-1].Currency != point.Currency {
			currencies = append(currencies, CurrencyNetWorth{Currency: point.Currency, Days: []NetWorthDay{}})
		}

		current := &currencies[len(currencies)-1]
		current.Days = append(current.Days, NetWorthDay{Date: point.Day.Format(dateLayout), Net: point.Net})
	}

	return NetWorthHistory{Currencies: currencies}
}

type NetWorthOutput struct {
	Body NetWorthHistory
}

type CategoryTotal struct {
	Category *string `json:"category" doc:"Plaid primary category, or null for uncategorized transactions"`
	Spent    string  `json:"spent" doc:"Decimal string; net money spent, as a positive amount"`
}

type CurrencyCategorySpending struct {
	Currency   string          `json:"currency"`
	Categories []CategoryTotal `json:"categories" nullable:"false" doc:"Largest spending first"`
}

type CategorySpending struct {
	Currencies []CurrencyCategorySpending `json:"currencies" nullable:"false"`
}

func newCategorySpending(rows []domain.CategorySpending) CategorySpending {
	currencies := []CurrencyCategorySpending{}

	for _, row := range rows {
		if len(currencies) == 0 || currencies[len(currencies)-1].Currency != row.Currency {
			currencies = append(currencies, CurrencyCategorySpending{Currency: row.Currency, Categories: []CategoryTotal{}})
		}

		current := &currencies[len(currencies)-1]
		current.Categories = append(current.Categories, CategoryTotal{Category: row.Category, Spent: row.Spent})
	}

	return CategorySpending{Currencies: currencies}
}

type CategorySpendingOutput struct {
	Body CategorySpending
}

type SummaryHandler struct {
	summary repository.SummaryRepository
}

func NewSummaryHandler(summary repository.SummaryRepository) *SummaryHandler {
	return &SummaryHandler{summary: summary}
}

func (h *SummaryHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-summary",
		Method:      http.MethodGet,
		Path:        "/summary",
		Summary:     "Per-currency balances and counts",
		Tags:        []string{"summary"},
		Security:    cookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "get-cash-flow",
		Method:      http.MethodGet,
		Path:        "/summary/cash-flow",
		Summary:     "Per-currency daily money in and out, excluding transfers and loan payments",
		Tags:        []string{"summary"},
		Security:    cookieAuth,
	}, h.cashFlow)

	huma.Register(api, huma.Operation{
		OperationID: "get-net-worth-history",
		Method:      http.MethodGet,
		Path:        "/summary/net-worth",
		Summary:     "Per-currency daily net worth from recorded account balances, from days ago through today",
		Tags:        []string{"summary"},
		Security:    cookieAuth,
	}, h.netWorth)

	huma.Register(api, huma.Operation{
		OperationID: "get-category-spending",
		Method:      http.MethodGet,
		Path:        "/summary/categories",
		Summary:     "Per-currency net spending by category, excluding income, transfers and loans",
		Tags:        []string{"summary"},
		Security:    cookieAuth,
	}, h.categories)
}

func (h *SummaryHandler) get(ctx context.Context, input *SummaryInput) (*SummaryOutput, error) {
	userID := UserFrom(ctx).ID

	excludeAccountIDs, err := parseExcludeAccountIDs(input.ExcludeAccountID)
	if err != nil {
		return nil, err
	}

	balances, err := h.summary.Balances(ctx, userID, excludeAccountIDs, input.ExcludeAccountType)
	if err != nil {
		return nil, problem(ctx, err)
	}

	counts, err := h.summary.Counts(ctx, userID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SummaryOutput{Body: Summary{
		Balances:          mapItems(balances, newCurrencyBalance),
		ConnectionCount:   counts.Connections,
		ConnectionsLinked: counts.ConnectionsLinked,
		AccountCount:      counts.Accounts,
	}}, nil
}

func (h *SummaryHandler) cashFlow(ctx context.Context, input *SummaryWindowInput) (*CashFlowOutput, error) {
	excludeAccountIDs, err := parseExcludeAccountIDs(input.ExcludeAccountID)
	if err != nil {
		return nil, err
	}

	flows, err := h.summary.CashFlow(ctx, UserFrom(ctx).ID, input.window(), excludeAccountIDs, input.ExcludeAccountType)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CashFlowOutput{Body: newCashFlow(flows)}, nil
}

func (h *SummaryHandler) netWorth(ctx context.Context, input *SummaryWindowInput) (*NetWorthOutput, error) {
	excludeAccountIDs, err := parseExcludeAccountIDs(input.ExcludeAccountID)
	if err != nil {
		return nil, err
	}

	points, err := h.summary.NetWorth(ctx, UserFrom(ctx).ID, input.window(), excludeAccountIDs, input.ExcludeAccountType)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &NetWorthOutput{Body: newNetWorthHistory(points)}, nil
}

func (h *SummaryHandler) categories(ctx context.Context, input *SummaryWindowInput) (*CategorySpendingOutput, error) {
	excludeAccountIDs, err := parseExcludeAccountIDs(input.ExcludeAccountID)
	if err != nil {
		return nil, err
	}

	rows, err := h.summary.SpendingByCategory(ctx, UserFrom(ctx).ID, input.window(), excludeAccountIDs, input.ExcludeAccountType)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CategorySpendingOutput{Body: newCategorySpending(rows)}, nil
}

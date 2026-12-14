# Budget history

A budget's page can step back through its past weeks or months: how much was spent in each period, a chart of recent periods against the budget, and the transactions behind any one of them. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [budget-transactions.md](budget-transactions.md) API: `GET /api/budgets/{budgetId}/transactions` takes an optional `period` date and lists the period containing it; without it, the current period.
- [budget-transactions.md](budget-transactions.md) Frontend: the summary card gains previous and next arrows, and a history chart sits between it and the transactions.
- [budgets.md](budgets.md) §4.1 Repositories: `BudgetRepository.ListTransactions` takes the day, and gains `History`.
- [budgets.md](budgets.md) §4.4 HTTP surface: `GET /api/budgets/{budgetId}/history`.

## API

- `GET /api/budgets/{budgetId}/history` returns `{ periods: BudgetPeriodSpending[] }`, oldest first, ending with the current period. Each has `periodStart`, `periodEnd` (the first day after), `spent`, `remaining` and `over`.
- It covers up to 156 weeks (three years) for a weekly budget and 36 months for a monthly one, starting no earlier than the period of the user's first transaction, so a new user sees no empty years.
- Spending in every period uses the same matching rule and period window as the current one (budgets.md §3); the window SQL takes the day as a parameter so the current period, past periods and the history cannot drift apart.
- Past periods are measured against the budget's current amount; budgets keep no history of their amount or category.
- Another user's budget is a 404. An invalid `period` is a 422.

## Frontend

- The selected period lives in the URL as `?period=YYYY-MM-DD` (its start); no parameter means the current period. Changing it replaces the history entry, so Back still leaves the budget in one step.
- The summary card reads `This week · Dec 14 – Dec 20`, `Last week · Dec 7 – Dec 13`, then the date range (with the year when it is not this year, also on the chart's week labels) or the month name, with arrows that stop at the oldest and current periods.
- Swiping left or right across the summary and history cards moves to the next or previous period, like the arrows. Touches that start within 32px of the left edge are left to swipe back. A horizontal swipe counts at 48px and only when it is clearly more horizontal than vertical, so scrolling is untouched.
- Tapping the period label opens a menu to jump straight to a month: **This week** (or month) first, then every month in the history, newest first, grouped by year. For a weekly budget, choosing a month selects the first week that starts in it.
- The history card charts up to 12 periods ending at the selected one: one bar per period, over-budget bars in the destructive color, the selected bar at full strength, and a dashed line at the budget amount. Tapping a bar selects its period; the tooltip names the period, the amount spent and "over budget". A line below gives the average per period and how many periods went over, so the overages are never color alone.
- The transactions list below follows the selected period.

## Verification

- Handler tests: the history passes through with the right number of periods for weekly and monthly budgets, another user gets 404, `period` reaches the repository, and an invalid `period` gets 422.
- Manual against Postgres: a weekly food budget with $20, $900, $45, $130, $99 and $64 in past weeks lists exactly those per week, flags the $900 and $130 weeks as over, and starts at the week of the first transaction.

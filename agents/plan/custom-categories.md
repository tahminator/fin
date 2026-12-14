# Custom categories

The 13 bank categories are broad. A person who wants a "Coffee" or "Groceries" budget used to have to budget all of Food and drink or put it under Other. A custom category is the person's own category inside one bank category: transactions join it by merchant keyword rules or by hand, and its spending counts toward its own budget and toward the parent's. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) §4 Database: migration `000034_create_custom_categories`.
- [init.md](init.md) §5.3 Repository interfaces: `CustomCategoryRepository`; `TransactionRepository.Upsert` reapplies keyword rules.
- [init.md](init.md) §5.6 HTTP surface: `/api/custom-categories` and `PUT /api/transactions/{transactionId}/custom-category`; `Transaction` gains `customCategoryId` and `customCategoryManual`.
- [budgets.md](budgets.md) §3: a budget targets all spending, a bank category, or a custom category; its alert names the custom category.
- [transaction-category.md](transaction-category.md): a transaction in a custom category takes the parent as its effective category unless the person chose a category.
- [budget-transactions.md](budget-transactions.md) and [budget-history.md](budget-history.md): a custom budget counts the transactions in its custom category.
- [mcp-write.md](mcp-write.md): `list_budgets` returns `custom_category`; editing a budget keeps its custom category.

## Data

`000034_create_custom_categories`:

- `custom_categories(id, user_id, name, parent, keywords text[], created_at, updated_at)`, unique on `(user_id, lower(name))`. `parent` is one of the 13 spending categories.
- `transactions.custom_category_id` (`ON DELETE SET NULL`) and `transactions.custom_category_manual`.
- `budgets.custom_category_id` (`ON DELETE CASCADE`). Budget uniqueness becomes `(user_id, category, custom_category_id, period, currency) NULLS NOT DISTINCT`, so a Coffee budget and a Food and drink budget coexist.

## Rules

- A keyword matches when the transaction's name or merchant contains it, ignoring case. The oldest matching custom category wins.
- Rules run after every sync upsert and after a custom category is created, edited or deleted, over all of the person's transactions. They never touch a transaction whose custom category was chosen by hand.
- A transaction's effective `category` is `COALESCE(category_override, custom category's parent, provider_category)`. Changing the parent moves its budgets and transactions with it.
- A pending transaction's custom category carries over to its posted transaction.
- Limits: 50 custom categories per person, names 1–40 characters, at most 20 keywords of up to 40 characters.

## API

- `GET /api/custom-categories` → `{items}`; `POST` (201), `PUT /{categoryId}`, `DELETE /{categoryId}` (204). 404 for another person's category, 409 for a duplicate name, 422 for invalid input.
- `PUT /api/transactions/{transactionId}/custom-category` with `{customCategoryId, automatic}`: an id picks that category by hand, `null` takes the transaction out of every custom category by hand, and `automatic: true` hands it back to the keyword rules.
- `BudgetBody.customCategoryId` makes a custom budget; its `category` is set to the parent by the server.

## Frontend

- The budget form's Category select lists **Your categories** above the bank categories, with a **+ New category** link that creates one without leaving the form.
- The Budgets tab has a **Your categories** section to add, edit and delete them. Deleting one deletes its budgets and returns its transactions to their bank category.
- A transaction's page shows a **My category** row once the person has a custom category, saying whether it was chosen by hand or by a keyword rule, with **Use keyword rules** to undo a manual choice.

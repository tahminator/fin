import type { components } from "@/lib/api/schema.gen";

type Schemas = components["schemas"];

export type User = Schemas["User"];

export type ProviderKeys = Schemas["ProviderKeys"];

export type PlaidKeyStatus = Schemas["PlaidKeyStatus"];

export type AlpacaKeyStatus = Schemas["AlpacaKeyStatus"];

export type PlaidEnvironment = Schemas["SavePlaidKeysBody"]["environment"];

export type AllowedUser = Schemas["AllowedUser"];

export type AllowedUserBody = Schemas["AllowedUserBody"];

export type UpdateAllowedUserBody = Schemas["UpdateAllowedUserBody"];

export type Summary = Schemas["Summary"];

export type CurrencyBalance = Schemas["CurrencyBalance"];

export type CurrencyCashFlow = Schemas["CurrencyCashFlow"];

export type CurrencyNetWorth = Schemas["CurrencyNetWorth"];

export type CurrencyCategorySpending = Schemas["CurrencyCategorySpending"];

export type CategoryTotal = Schemas["CategoryTotal"];

export type Connection = Schemas["Connection"];

export type ConnectionStatus = Connection["status"];

export type SyncSummary = Schemas["SyncSummary"];

export type Account = Schemas["Account"];

export type AccountImport = Schemas["AccountImport"];

export type ImportResult = Schemas["ImportResult"];

export type Transaction = Schemas["Transaction"];

export type TransactionDetail = Schemas["TransactionDetail"];

export type Subscription = Schemas["Subscription"];

export type SubscriptionFrequency = Subscription["frequency"];

export type CurrencySubscriptions = Schemas["CurrencySubscriptions"];

export type LocatedTransaction = Schemas["LocatedTransaction"];

export type InvestmentTransaction = Schemas["InvestmentTransaction"];

export type PortfolioPerformance = Schemas["PortfolioPerformance"];

export type PortfolioRange = PortfolioPerformance["range"];

export type PortfolioPoint = Schemas["PortfolioPoint"];

export type PositionPerformance = Schemas["PositionPerformance"];

export type AccountPerformance = Schemas["AccountPerformance"];

export type Notification = Schemas["Notification"];

export type ConsentRequest = Schemas["ConsentRequest"];

export type OAuthGrant = Schemas["OAuthGrant"];

export type OAuthScope = ConsentRequest["scopes"][number];

export type Budget = Schemas["Budget"];

export type BudgetBody = Schemas["BudgetBody"];

export type CustomCategory = Schemas["CustomCategory"];

export type CustomCategoryBody = Schemas["CustomCategoryBody"];

export type BudgetPeriodSpending = Schemas["BudgetPeriodSpending"];

export type BudgetCategory = NonNullable<Budget["category"]>;

export type BudgetPeriod = Budget["period"];

export type TransactionCategory = NonNullable<Schemas["TransactionCategoryBody"]["category"]>;

export type PushSubscriptionBody = Schemas["PutPushSubscriptionBody"];

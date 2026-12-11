package ledger

type AccountClass string

const (
	ClassAsset     AccountClass = "ASSET"
	ClassLiability AccountClass = "LIABILITY"
	ClassEquity    AccountClass = "EQUITY"
	ClassRevenue   AccountClass = "REVENUE"
	ClassExpense   AccountClass = "EXPENSE"
)

type ProjectionClass string

const (
	ProjectionSpendable ProjectionClass = "SPENDABLE" // atomic, updated in the posting tx
	ProjectionReporting ProjectionClass = "REPORTING" // async, xid8-watermarked
)

type AccountCode string

const (
	MerchantAvailable   AccountCode = "LIABILITY:MERCHANT_AVAILABLE"
	MerchantHeld        AccountCode = "LIABILITY:MERCHANT_HELD"
	MerchantUnsettled   AccountCode = "LIABILITY:MERCHANT_UNSETTLED"
	UnallocatedSuspense AccountCode = "LIABILITY:UNALLOCATED_SUSPENSE"

	HotWallet            AccountCode = "ASSET:HOT_WALLET"
	HotWalletUnfinalized AccountCode = "ASSET:HOT_WALLET_UNFINALIZED"
	GatewayTrapped       AccountCode = "ASSET:GATEWAY_TRAPPED"
	HotWalletGas         AccountCode = "ASSET:HOT_WALLET_GAS"
	MerchantReceivable   AccountCode = "ASSET:MERCHANT_RECEIVABLE"

	GasFunding AccountCode = "EQUITY:GAS_FUNDING"

	PlatformFee AccountCode = "REVENUE:PLATFORM_FEE"

	BlockchainGas AccountCode = "EXPENSE:BLOCKCHAIN_GAS"
	BadDebtLoss   AccountCode = "EXPENSE:BAD_DEBT_LOSS"
)

// MerchantAccountSet is opened per (merchant, active asset) when a merchant is created.
var MerchantAccountSet = []AccountCode{MerchantAvailable, MerchantUnsettled, MerchantHeld}

type AccountSpec struct {
	Class      AccountClass
	Projection ProjectionClass
}

var ChartOfAccounts = map[AccountCode]AccountSpec{
	MerchantAvailable:   {ClassLiability, ProjectionSpendable},
	MerchantHeld:        {ClassLiability, ProjectionSpendable},
	MerchantUnsettled:   {ClassLiability, ProjectionSpendable},
	UnallocatedSuspense: {ClassLiability, ProjectionSpendable},

	HotWallet:            {ClassAsset, ProjectionReporting},
	HotWalletUnfinalized: {ClassAsset, ProjectionReporting},
	GatewayTrapped:       {ClassAsset, ProjectionReporting},
	HotWalletGas:         {ClassAsset, ProjectionReporting},
	MerchantReceivable:   {ClassAsset, ProjectionReporting},

	GasFunding:    {ClassEquity, ProjectionReporting},
	PlatformFee:   {ClassRevenue, ProjectionReporting},
	BlockchainGas: {ClassExpense, ProjectionReporting},
	BadDebtLoss:   {ClassExpense, ProjectionReporting},
}

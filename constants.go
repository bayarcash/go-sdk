package bayarcash

// Payment channel identifiers. Pass one (or several) as the PaymentChannel of a
// PaymentIntentRequest. The ids mirror the gateway exactly, including the gap:
// there is no id 20, and ShopeePay is 21.
const (
	FPX             = 1  // FPX Online Banking
	ManualTransfer  = 2  // Manual Bank Transfer
	FpxDirectDebit  = 3  // FPX Direct Debit
	FpxLineOfCredit = 4  // FPX Line of Credit
	DuitNowDOBW     = 5  // DuitNow Online Banking / Wallet (DOBW)
	DuitNowQR       = 6  // DuitNow QR
	SPayLater       = 7  // ShopeePayLater
	BoostPayFlex    = 8  // Boost PayFlex
	QRISOB          = 9  // QRIS Online Banking
	QRISWallet      = 10 // QRIS Wallet
	NETS            = 11 // NETS
	CreditCard      = 12 // Credit Card
	Alipay          = 13 // Alipay
	WeChatPay       = 14 // WeChat Pay
	PromptPay       = 15 // PromptPay
	TouchNGo        = 16 // Touch 'n Go eWallet
	BoostWallet     = 17 // Boost Wallet
	GrabPay         = 18 // GrabPay
	GrabPL          = 19 // Grab PayLater
	ShopeePay       = 21 // ShopeePay (note: id 20 is intentionally unused)
)

// Payer ID types (FPX Direct Debit enrolment).
const (
	PayerIDTypeNRIC                 = 1 // New IC
	PayerIDTypeOldIC                = 2 // Old IC
	PayerIDTypePassport             = 3 // Passport
	PayerIDTypeBusinessRegistration = 4 // Business registration
	PayerIDTypeOthers               = 5 // Others
)

// Frequency modes (FPX Direct Debit).
const (
	FrequencyModeDaily   = "DL"
	FrequencyModeWeekly  = "WK"
	FrequencyModeMonthly = "MT"
	FrequencyModeYearly  = "YR"
)

// Application types (FPX Direct Debit).
const (
	ApplicationTypeEnrolment   = "01"
	ApplicationTypeMaintenance = "02"
	ApplicationTypeTermination = "03"
)

// DuitNow DOBW account types.
const (
	DobwCASA       = "01" // Current / savings account
	DobwCreditCard = "02" // Credit card
	DobwEWallet    = "03" // e-Wallet
)

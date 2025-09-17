package constants

import "time"

const (
	ConfigPath                        = "CONFIG_PATH"
	AppEnv                            = "APP_ENV"
	AppRootPath                       = "APP_ROOT"
	PROJECT_NAME_ENV                  = "PROJECT_NAME"
	Json                              = "json"
	GRPC                              = "GRPC"
	METHOD                            = "METHOD"
	NAME                              = "NAME"
	METADATA                          = "METADATA"
	REQUEST                           = "REQUEST"
	REPLY                             = "REPLY"
	TIME                              = "TIME"
	MaxHeaderBytes                    = 1 << 20
	StackSize                         = 1 << 10 // 1 KB
	BodyLimit                         = "2M"
	ReadTimeout                       = 15 * time.Second
	WriteTimeout                      = 15 * time.Second
	GzipLevel                         = 5
	WaitShotDownDuration              = 3 * time.Second
	SessionDuration                   = 3 * time.Minute
	RefreshTokenDuration              = 5 * 24 * time.Hour // Refresh token expiration
	AccessTokenDuration               = 60 * time.Minute   // Access token expiration
	IDTokenDuration                   = 60 * time.Minute   // ID token expiration
	AuthenticationContextTenantUidKey = "authentication_context_tenant_uid"
	AuthenticationContextUserUidKey   = "authentication_context_user_uid"
	AuthenticationApiKeyHeader        = "x-api-key"
	IntegrationContextKey             = "integration"
	SignatureKeyClientIDKey           = "x-clientid"
	SignatureKeyHeader                = "x-signature"
	SignatureTimestampHeader          = "x-timestamp"
	DateLayout                        = "2006-01-02"
	DateTimeLayout                    = "January 02, 2006 at 03:04 PM MST"
	MaxSignatureAge                   = time.Duration(60) * time.Minute

	// Object storage
	ImageBucket = "images"

	// Application fee
	ApplicationFee           = 0.025 // 2.5%
	ApplicationFeePercentStr = "2.5"

	// Withdrawal fee
	WithdrawalFee    = 2500 // IDR
	WithdrawalFeeTax = 11.0

	MidtransDateLayout = "2006-01-02 15:04:05 -0700"

	// Email from
	SenderEmail = "notification@davvel.com"

	// Email event
	ReservationCreated = "reservation_created"

	// TokenTypeRefreshToken is the refresh_token token type
	TokenTypeRefreshToken = "refresh_token"
	// TokenTypeAccessToken is the access_token token type
	TokenTypeAccessToken = "access_token"
	// TokenTypeIdentityToken is the identity_token token type
	TokenTypeIdentityToken = "id_token"
	// TokenTypeSessionToken is the session_token type used for browser session
	TokenTypeSessionToken = "session_token"

	// StripeSignature is the header send by the stripe webhook to verify authenticity
	StripeSignature = "Stripe-Signature"
	CalrySignature  = "x-calry-webhook-signature"
	Dev             = "development"
	Staging         = "staging"
	Test            = "test"
	Production      = "production"

	// Xendit
	XenditCallbackSignature = "x-callback-token"

	// constants
	InvoiceTransactionTypeSubscription = "subscription"
	InvoiceTransactionTypeOrder        = "order"

	KeyJWTToken        = "JWT_TOKEN"
	KeyJWTPayload      = "JWT_PAYLOAD"
	KeyCurrentUserUid  = "CURRENT_USER_UID"
	KeyCurrentUserRole = "CURRENT_USER_ROLE"
)

// Define an enum using iota transaction type invoice stripe
type InvoiceTransactionType int

const (
	Subscription InvoiceTransactionType = iota
	Order
)

func (r InvoiceTransactionType) String() string {
	return [...]string{"subscription", "order"}[r]
}

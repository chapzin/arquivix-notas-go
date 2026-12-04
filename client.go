package arquivixnfse

import (
	"net/http"
	"os"
	"time"
)

// Version is the SDK version.
const Version = "0.8.0"

// Options configures NewClient.
//
// Zero fields fall back to the environment (ARQUIVIX_API_KEY, ARQUIVIX_BASE_URL)
// and then to the public defaults: APIKey is required (no default), BaseURL
// defaults to https://api-notas.arquivix.com and Prefix to "v1".
type Options struct {
	// APIKey is sent as the X-API-Key header. Falls back to ARQUIVIX_API_KEY.
	APIKey string
	// BaseURL of the API. Falls back to ARQUIVIX_BASE_URL, then to
	// https://api-notas.arquivix.com.
	BaseURL string
	// Prefix of the API routes. Defaults to "v1".
	Prefix string
	// Timeout for each request. Defaults to 30s; negative disables it.
	// Ignored when HTTPClient is provided.
	Timeout time.Duration
	// AllowInsecureHTTP permits http:// base URLs on public hosts.
	// Loopback and private hosts are always allowed.
	AllowInsecureHTTP bool
	// HTTPClient overrides the underlying *http.Client (connection pooling,
	// proxies, instrumentation). Its own Timeout applies instead of Timeout.
	HTTPClient *http.Client
}

// Client is the Arquivix NFS-e API client. Create it with NewClient and use
// its resource fields (Companies, Invoices, ...) to call the API.
//
// Every operation returns (T, *ArquivixError): on failure err != nil and T is
// the zero value. The SDK never panics for API, network or timeout
// failures — only NewClient panics, and only on misconfiguration.
type Client struct {
	AccountantPackage      *AccountantPackage
	Billing                *Billing
	Certificates           *Certificates
	CNPJ                   *CNPJ
	Companies              *Companies
	Credits                *Credits
	Cte                    *Cte
	Customers              *Customers
	DPSSequence            *DPSSequence
	FiscalPortal           *FiscalPortal
	FiscalProfiles         *FiscalProfiles
	Health                 *Health
	Imports                *Imports
	IntegrationConnections *IntegrationConnections
	IntegrationOperations  *IntegrationOperations
	IntegrationPayments    *IntegrationPayments
	Integrations           *Integrations
	InvoicePackage         *InvoicePackage
	Invoices               *Invoices
	Plans                  *Plans
	Schedules              *Schedules
	ServiceCodes           *ServiceCodes
	EmailPreferences       *EmailPreferencesService
	ExternalInvoices       *ExternalInvoices
	// Devices and NotificationPreferences belong to a signed-in person: an
	// API key gets 403 ERROR_USER_REQUIRED.
	Devices                 *Devices
	NotificationPreferences *NotificationPreferencesService
	ServiceFavorites        *ServiceFavorites
	ServiceTaxProfiles      *ServiceTaxProfiles
	Webhooks                *Webhooks
}

// NewClient builds a Client from opts, falling back to the ARQUIVIX_API_KEY
// and ARQUIVIX_BASE_URL environment variables.
//
// It panics on misconfiguration — a missing API key, an invalid base URL,
// or a plain http:// URL pointing at a public host — since these are
// programmer errors detected at startup, not runtime API failures.
func NewClient(opts Options) *Client {
	apiKey := opts.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("ARQUIVIX_API_KEY")
	}
	if apiKey == "" {
		panic("Arquivix: apiKey is required — pass Options.APIKey or set ARQUIVIX_API_KEY")
	}

	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = os.Getenv("ARQUIVIX_BASE_URL")
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	prefix := opts.Prefix
	if prefix == "" {
		prefix = defaultPrefix
	}

	transport := newTransport(
		apiKey,
		baseURL,
		prefix,
		opts.Timeout,
		opts.AllowInsecureHTTP,
		opts.HTTPClient,
	)

	return &Client{
		AccountantPackage:       &AccountantPackage{t: transport},
		Billing:                 &Billing{t: transport},
		Certificates:            &Certificates{t: transport},
		CNPJ:                    &CNPJ{t: transport},
		Companies:               &Companies{t: transport},
		Credits:                 &Credits{t: transport},
		Cte:                     &Cte{t: transport},
		Customers:               &Customers{t: transport},
		DPSSequence:             &DPSSequence{t: transport},
		FiscalPortal:            &FiscalPortal{t: transport},
		FiscalProfiles:          &FiscalProfiles{t: transport},
		Health:                  &Health{t: transport},
		Imports:                 &Imports{t: transport},
		IntegrationConnections:  &IntegrationConnections{t: transport},
		IntegrationOperations:   &IntegrationOperations{t: transport},
		IntegrationPayments:     &IntegrationPayments{t: transport},
		Integrations:            &Integrations{t: transport},
		InvoicePackage:          &InvoicePackage{t: transport},
		Invoices:                &Invoices{t: transport},
		Plans:                   &Plans{t: transport},
		Schedules:               &Schedules{t: transport},
		ServiceCodes:            &ServiceCodes{t: transport},
		EmailPreferences:        &EmailPreferencesService{t: transport},
		ExternalInvoices:        &ExternalInvoices{t: transport},
		Devices:                 &Devices{t: transport},
		NotificationPreferences: &NotificationPreferencesService{t: transport},
		ServiceFavorites:        &ServiceFavorites{t: transport},
		ServiceTaxProfiles:      &ServiceTaxProfiles{t: transport},
		Webhooks:                newWebhooks(transport),
	}
}

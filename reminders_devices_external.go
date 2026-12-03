package arquivixnfse

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// PaymentReminder is the payment reminder of a company. Off by default. When
// on, the customer of each NFS-e issued after EnabledAt gets at most
// MaxReminders (2) e-mails with the Pix of the note, DaysAfterIssue days
// apart, while the note is authorized and not marked paid.
type PaymentReminder struct {
	Enabled        bool `json:"enabled"`
	DaysAfterIssue int  `json:"daysAfterIssue"`
	MaxReminders   int  `json:"maxReminders"`
	// ReplyTo is where the customer's reply goes; nil uses the e-mail of the
	// account owner.
	ReplyTo   *string `json:"replyTo"`
	EnabledAt *string `json:"enabledAt"`
	UpdatedAt *string `json:"updatedAt"`
}

// SetPaymentReminderParams is the body of Companies.SetPaymentReminder. Only
// the fields set change. DaysAfterIssue goes from 1 to 30; ReplyTo
// Null[string]() goes back to the e-mail of the account owner.
type SetPaymentReminderParams struct {
	Enabled        *bool             `json:"enabled,omitempty"`
	DaysAfterIssue *int              `json:"daysAfterIssue,omitempty"`
	ReplyTo        *Nullable[string] `json:"replyTo,omitempty"`
}

func paymentReminderPath(id string) string {
	return "/companies/" + url.PathEscape(id) + "/payment-reminder"
}

// GetPaymentReminder returns the payment reminder of a company.
// GET /companies/:id/payment-reminder — unwrap "data".
func (c *Companies) GetPaymentReminder(ctx context.Context, id string) (PaymentReminder, *ArquivixError) {
	return requestJSON[PaymentReminder](ctx, c.t, requestSpec{method: http.MethodGet, path: paymentReminderPath(id)})
}

// SetPaymentReminder turns the payment reminder on or off. Errors
// ERROR_PAYMENT_REMINDER_DAYS_INVALID and ERROR_PAYMENT_REMINDER_REPLY_TO_INVALID (422).
// PUT /companies/:id/payment-reminder — unwrap "data".
func (c *Companies) SetPaymentReminder(ctx context.Context, id string, params SetPaymentReminderParams) (PaymentReminder, *ArquivixError) {
	return requestJSON[PaymentReminder](ctx, c.t, requestSpec{method: http.MethodPut, path: paymentReminderPath(id), jsonBody: params})
}

// DevicePlatform is the platform of a phone that gets push notices.
type DevicePlatform string

const (
	DeviceAndroid DevicePlatform = "android"
	DeviceIOS     DevicePlatform = "ios"
)

// Device is a phone registered for push notices; the token is never shown
// back.
type Device struct {
	ID        string         `json:"id"`
	Platform  DevicePlatform `json:"platform"`
	CreatedAt string         `json:"createdAt"`
	UpdatedAt string         `json:"updatedAt"`
}

// RegisterDeviceParams is the body of Devices.Register: the FCM registration
// token the app got from Firebase.
type RegisterDeviceParams struct {
	Token    string         `json:"token"`
	Platform DevicePlatform `json:"platform"`
}

// Devices registers the phones that get push notices. They belong to a
// signed-in person: called with an API key the API answers 403 ERROR_USER_REQUIRED.
type Devices struct {
	t *Transport
}

// Register registers the token of the app; the same token again only
// refreshes it. POST /devices — unwrap "data".
func (d *Devices) Register(ctx context.Context, params RegisterDeviceParams) (Device, *ArquivixError) {
	return requestJSON[Device](ctx, d.t, requestSpec{method: http.MethodPost, path: "/devices", jsonBody: params})
}

// Delete removes a device (404 ERROR_DEVICE_NOT_FOUND). DELETE /devices/:id.
func (d *Devices) Delete(ctx context.Context, id string) *ArquivixError {
	_, err := requestJSON[any](ctx, d.t, requestSpec{method: http.MethodDelete, path: "/devices/" + url.PathEscape(id)})
	return err
}

// PushPreferences are the push notices a person wants.
type PushPreferences struct {
	InvoiceAuthorized bool `json:"invoiceAuthorized"`
	InvoiceRejected   bool `json:"invoiceRejected"`
	InvoiceViewed     bool `json:"invoiceViewed"`
	InvoicePaid       bool `json:"invoicePaid"`
	// DasMeiReminder is the push on the DAS-MEI due day.
	DasMeiReminder bool `json:"dasMeiReminder"`
}

// NotificationPreferences are the notification preferences of a person.
type NotificationPreferences struct {
	Push PushPreferences `json:"push"`
}

// PushPreferencesUpdate holds the push notices to change; nil ones stay as
// they are.
type PushPreferencesUpdate struct {
	InvoiceAuthorized *bool `json:"invoiceAuthorized,omitempty"`
	InvoiceRejected   *bool `json:"invoiceRejected,omitempty"`
	InvoiceViewed     *bool `json:"invoiceViewed,omitempty"`
	InvoicePaid       *bool `json:"invoicePaid,omitempty"`
	DasMeiReminder    *bool `json:"dasMeiReminder,omitempty"`
}

// UpdateNotificationPreferencesParams is the body of
// NotificationPreferencesService.Update.
type UpdateNotificationPreferencesParams struct {
	Push PushPreferencesUpdate `json:"push"`
}

// NotificationPreferencesService reads and changes the push preferences of a
// signed-in person; an API key gets 403 ERROR_USER_REQUIRED.
type NotificationPreferencesService struct {
	t *Transport
}

// Get returns the preferences. GET /notification-preferences — unwrap "data".
func (n *NotificationPreferencesService) Get(ctx context.Context) (NotificationPreferences, *ArquivixError) {
	return requestJSON[NotificationPreferences](ctx, n.t, requestSpec{method: http.MethodGet, path: "/notification-preferences"})
}

// Update changes the notices sent. PUT /notification-preferences — unwrap "data".
func (n *NotificationPreferencesService) Update(ctx context.Context, params UpdateNotificationPreferencesParams) (NotificationPreferences, *ArquivixError) {
	return requestJSON[NotificationPreferences](ctx, n.t, requestSpec{method: http.MethodPut, path: "/notification-preferences", jsonBody: params})
}

// ExternalInvoice is an NFS-e imported read only from the national portal:
// Direction "issued" when the company issued it outside Arquivix Notas,
// "received" when it is the taker (Notice says so). It never uses credits.
type ExternalInvoice struct {
	ID          string      `json:"id"`
	Type        string      `json:"type"`
	Source      string      `json:"source"`
	ReadOnly    bool        `json:"readOnly"`
	Notice      *string     `json:"notice"`
	CompanyID   string      `json:"companyId"`
	Environment Environment `json:"environment"`
	Direction   string      `json:"direction"`
	// Status is "authorized" or "cancelled".
	Status         string  `json:"status"`
	AccessKey      string  `json:"accessKey"`
	NFSENumber     string  `json:"nfseNumber"`
	IssuedAt       string  `json:"issuedAt"`
	CompetenceDate string  `json:"competenceDate"`
	Amount         float64 `json:"amount"`
	ProviderTaxID  *string `json:"providerTaxId"`
	ProviderName   *string `json:"providerName"`
	TakerTaxID     *string `json:"takerTaxId"`
	TakerName      *string `json:"takerName"`
	// ServiceCode is the national taxation code (cTribNac).
	ServiceCode        *string `json:"serviceCode"`
	ServiceDescription *string `json:"serviceDescription"`
	CancelledAt        *string `json:"cancelledAt"`
	ImportedAt         string  `json:"importedAt"`
}

// ExternalInvoiceListParams filters ExternalInvoices.List. Direction is
// "issued" or "received"; Year is the competence year.
type ExternalInvoiceListParams struct {
	CompanyID string
	Direction string
	Year      int
	Limit     int
	Cursor    string
}

func externalInvoiceListQuery(params *ExternalInvoiceListParams) url.Values {
	query := url.Values{}
	if params == nil {
		return query
	}
	queryAdd(query, "company_id", params.CompanyID)
	queryAdd(query, "direction", params.Direction)
	queryAddInt(query, "year", params.Year)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// ExternalInvoices lists the NFS-e imported read only from the national
// portal. Cancelling or replacing one with Invoices answers 409
// ERROR_EXTERNAL_INVOICE_READ_ONLY.
type ExternalInvoices struct {
	t *Transport
}

// List returns one page, newest first. GET /external-invoices.
func (e *ExternalInvoices) List(ctx context.Context, params *ExternalInvoiceListParams) ([]ExternalInvoice, Pagination, *ArquivixError) {
	return requestPage[ExternalInvoice](ctx, e.t, "/external-invoices", externalInvoiceListQuery(params))
}

// Iterate walks every page, calling fn per item until it returns false.
func (e *ExternalInvoices) Iterate(ctx context.Context, params *ExternalInvoiceListParams, fn func(ExternalInvoice) bool) *ArquivixError {
	return iteratePages[ExternalInvoice](ctx, e.t, "/external-invoices", externalInvoiceListQuery(params), fn)
}

// Get reads one external note. GET /external-invoices/:id — unwrap "data".
func (e *ExternalInvoices) Get(ctx context.Context, id string) (ExternalInvoice, *ArquivixError) {
	return requestJSON[ExternalInvoice](ctx, e.t, requestSpec{method: http.MethodGet, path: "/external-invoices/" + url.PathEscape(id)})
}

// InvoiceOverviewSource picks which notes Invoices.Overview counts.
type InvoiceOverviewSource string

const (
	// OverviewSourceArquivix is the default: only the notes issued here.
	OverviewSourceArquivix InvoiceOverviewSource = "arquivix"
	// OverviewSourceAll also brings the NFS-e imported from the national portal.
	OverviewSourceAll InvoiceOverviewSource = "all"
	// OverviewSourceExternal brings only the imported NFS-e.
	OverviewSourceExternal InvoiceOverviewSource = "external"
)

// OverviewShortLine is a recent note that is not a whole NFS-e: an NF-e or
// NFC-e (Type "nfe"/"nfce") or an NFS-e imported from the national portal
// (Source "external", ReadOnly). Amount is a decimal text.
type OverviewShortLine struct {
	ID            string      `json:"id"`
	Type          string      `json:"type"`
	Source        string      `json:"source,omitempty"`
	ReadOnly      bool        `json:"readOnly,omitempty"`
	CompanyID     string      `json:"companyId"`
	Environment   Environment `json:"environment"`
	Status        string      `json:"status"`
	Number        *int64      `json:"number"`
	AccessKey     *string     `json:"accessKey"`
	Amount        *string     `json:"amount"`
	RecipientName *string     `json:"recipientName"`
	ExternalID    *string     `json:"externalId,omitempty"`
	AuthorizedAt  *string     `json:"authorizedAt"`
	CreatedAt     string      `json:"createdAt"`
}

// OverviewRecentInvoice is one of the 5 newest notes of the overview. A whole
// NFS-e fills the embedded Invoice; an NF-e, NFC-e or imported NFS-e fills
// Short, and the embedded Invoice carries only ID, CompanyID, Environment,
// Status, AuthorizedAt and CreatedAt.
type OverviewRecentInvoice struct {
	Invoice
	Short *OverviewShortLine `json:"-"`
}

// UnmarshalJSON tells the whole NFS-e from the short lines by type and source.
func (o *OverviewRecentInvoice) UnmarshalJSON(data []byte) error {
	var head struct {
		Type   string `json:"type"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	if (head.Type == "" || head.Type == "nfse") && head.Source != "external" {
		o.Short = nil
		return json.Unmarshal(data, &o.Invoice)
	}
	var short OverviewShortLine
	if err := json.Unmarshal(data, &short); err != nil {
		return err
	}
	o.Short = &short
	o.Invoice = Invoice{
		ID:          short.ID,
		CompanyID:   short.CompanyID,
		Environment: short.Environment,
		Status:      InvoiceStatus(short.Status),
		CreatedAt:   short.CreatedAt,
	}
	if short.AuthorizedAt != nil {
		o.Invoice.AuthorizedAt = *short.AuthorizedAt
	}
	return nil
}

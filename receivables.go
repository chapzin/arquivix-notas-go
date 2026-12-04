package arquivixnfse

import (
	"context"
	"net/http"
	"net/url"
)

// The Pix of a note is static: the key of the company plus what the customer
// pays according to the authorized NFS-e. There is no automatic reconciliation; the issuer marks the note
// paid by hand (Invoices.MarkPaid).

// PixKeyType is the kind of a Pix key.
type PixKeyType string

const (
	PixKeyCPF    PixKeyType = "cpf"
	PixKeyCNPJ   PixKeyType = "cnpj"
	PixKeyEmail  PixKeyType = "email"
	PixKeyPhone  PixKeyType = "phone"
	PixKeyRandom PixKeyType = "random"
)

// PixKey is the Pix key of a company. A CPF and a phone come masked.
type PixKey struct {
	Type                PixKeyType `json:"type"`
	Key                 string     `json:"key"`
	DeclaredByOwner     bool       `json:"declaredByOwner"`
	MatchesCompanyTaxID bool       `json:"matchesCompanyTaxId"`
	// Warning (Portuguese) is set when the key is not the CNPJ of the company.
	Warning   *string `json:"warning"`
	UpdatedAt string  `json:"updatedAt"`
}

// SetPixKeyParams is the body of Companies.SetPixKey. DeclaredByOwner must be
// true when the key is not the CNPJ of the company.
type SetPixKeyParams struct {
	Type            PixKeyType `json:"type"`
	Key             string     `json:"key"`
	DeclaredByOwner *bool      `json:"declaredByOwner,omitempty"`
}

// InvoicePix is the static Pix BR Code of what the customer pays according to
// the authorized NFS-e. CopiaECola and Amount are nil when the company has no
// key, the note is not authorized, it is already marked paid, or the amount is
// in doubt (Unavailable).
type InvoicePix struct {
	InvoiceID   string                 `json:"invoiceId"`
	CopiaECola  *string                `json:"copiaECola"`
	Amount      *float64               `json:"amount"`
	Unavailable *InvoicePixUnavailable `json:"unavailable"`
}

// InvoicePixUnavailable says why a note goes without a Pix. Code is one of
// WITHHOLDING_NOT_ALLOWED_FOR_REGIME, UNKNOWN_REGIME_WITH_WITHHOLDING,
// ISS_WITHHELD_WITHOUT_AMOUNT, ISS_WITHHELD_BY_INTERMEDIARY,
// CALCULATION_INCONSISTENT, NET_DIFFERS_FROM_NFSE or AMOUNT_NOT_POSITIVE;
// Message is in Portuguese, for the issuer.
type InvoicePixUnavailable struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PaymentTermsParams is the body of Invoices.SetPaymentTerms. Both keys are
// always sent: a nil DueDate removes the date (YYYY-MM-DD, from the issue up to
// a year ahead); Reminder true sends the reminder even with the company one
// off, false never sends it, nil follows the company setting.
type PaymentTermsParams struct {
	DueDate  *string `json:"dueDate"`
	Reminder *bool   `json:"reminder"`
}

// EmailPreferences are the e-mail preferences of the account.
type EmailPreferences struct {
	// DasMeiReminder is the monthly DAS-MEI reminder (from day 15).
	DasMeiReminder bool `json:"dasMeiReminder"`
}

// EmailPreferencesService reads and changes the e-mail preferences.
type EmailPreferencesService struct {
	t *Transport
}

// Get returns the preferences. GET /email-preferences — unwrap "data".
func (e *EmailPreferencesService) Get(ctx context.Context) (EmailPreferences, *ArquivixError) {
	return requestJSON[EmailPreferences](ctx, e.t, requestSpec{method: http.MethodGet, path: "/email-preferences"})
}

// Update saves the preferences. PUT /email-preferences — unwrap "data".
func (e *EmailPreferencesService) Update(ctx context.Context, prefs EmailPreferences) (EmailPreferences, *ArquivixError) {
	return requestJSON[EmailPreferences](ctx, e.t, requestSpec{method: http.MethodPut, path: "/email-preferences", jsonBody: prefs})
}

func pixKeyPath(id string) string { return "/companies/" + url.PathEscape(id) + "/pix-key" }

// GetPixKey returns the Pix key of the company, or nil when it has none.
// GET /companies/:id/pix-key — unwrap "data".
func (c *Companies) GetPixKey(ctx context.Context, id string) (*PixKey, *ArquivixError) {
	return requestJSON[*PixKey](ctx, c.t, requestSpec{method: http.MethodGet, path: pixKeyPath(id)})
}

// SetPixKey saves the key printed on the notes as a static Pix.
// PUT /companies/:id/pix-key — unwrap "data".
func (c *Companies) SetPixKey(ctx context.Context, id string, params SetPixKeyParams) (PixKey, *ArquivixError) {
	return requestJSON[PixKey](ctx, c.t, requestSpec{method: http.MethodPut, path: pixKeyPath(id), jsonBody: params})
}

// DeletePixKey removes the Pix key. DELETE /companies/:id/pix-key.
func (c *Companies) DeletePixKey(ctx context.Context, id string) *ArquivixError {
	_, err := requestJSON[any](ctx, c.t, requestSpec{method: http.MethodDelete, path: pixKeyPath(id)})
	return err
}

// Pix returns the static Pix of an authorized note. GET /invoices/:id/pix.
func (i *Invoices) Pix(ctx context.Context, id string) (InvoicePix, *ArquivixError) {
	return requestJSON[InvoicePix](ctx, i.t, requestSpec{method: http.MethodGet, path: invoicePath(id) + "/pix"})
}

// SetPaymentTerms sets the due date and the reminder of one NFS-e.
// PUT /invoices/:id/payment-terms. Errors: 409 ERROR_INVOICE_NOT_PAYABLE,
// 422 ERROR_PAYMENT_DUE_DATE_INVALID.
func (i *Invoices) SetPaymentTerms(ctx context.Context, id string, params PaymentTermsParams) (Invoice, *ArquivixError) {
	return requestJSON[Invoice](ctx, i.t, requestSpec{method: http.MethodPut, path: invoicePath(id) + "/payment-terms", jsonBody: params})
}

// MarkPaid marks the note paid by hand (PaidAt). POST /invoices/:id/paid.
func (i *Invoices) MarkPaid(ctx context.Context, id string) (Invoice, *ArquivixError) {
	return requestJSON[Invoice](ctx, i.t, requestSpec{method: http.MethodPost, path: invoicePath(id) + "/paid"})
}

// UnmarkPaid undoes MarkPaid. DELETE /invoices/:id/paid.
func (i *Invoices) UnmarkPaid(ctx context.Context, id string) (Invoice, *ArquivixError) {
	return requestJSON[Invoice](ctx, i.t, requestSpec{method: http.MethodDelete, path: invoicePath(id) + "/paid"})
}

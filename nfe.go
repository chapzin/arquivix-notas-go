package arquivixnfse

import (
	"context"
	"net/http"
	"net/url"
)

func invoicePath(id string) string {
	return "/invoices/" + url.PathEscape(id)
}

// CreateNfe issues an NF-e or a NFC-e (body with "type": "nfe" or "nfce").
// Homologação (test) only for now: a live key gets NFE_PRODUCTION_DISABLED.
// POST /invoices — unwrap "data".
func (i *Invoices) CreateNfe(ctx context.Context, params Document, idempotencyKey string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{
		method:         http.MethodPost,
		path:           "/invoices",
		jsonBody:       params,
		idempotencyKey: idempotencyKey,
	})
}

// Validate checks an NF-e or NFC-e body without issuing it.
// POST /invoices/validate — unwrap "data".
func (i *Invoices) Validate(ctx context.Context, params Document, opts *NfeValidateParams) (Document, *ArquivixError) {
	query := url.Values{}
	if opts != nil && opts.IncludeXML {
		query.Set("includeXml", "true")
	}
	return requestJSON[Document](ctx, i.t, requestSpec{
		method:   http.MethodPost,
		path:     "/invoices/validate",
		query:    query,
		jsonBody: params,
	})
}

// GetByExternalID returns the invoice with the given externalId.
// GET /invoices/external/:externalId — unwrap "data".
func (i *Invoices) GetByExternalID(ctx context.Context, externalID string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{
		method: http.MethodGet,
		path:   "/invoices/external/" + url.PathEscape(externalID),
	})
}

// Resubmit sends the corrected NF-e or NFC-e of a rejected note.
// PUT /invoices/:id — unwrap "data".
func (i *Invoices) Resubmit(ctx context.Context, id string, params Document) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{method: http.MethodPut, path: invoicePath(id), jsonBody: params})
}

// Correct sends a correction letter (NF-e only, 15 to 1000 characters).
// POST /invoices/:id/corrections — unwrap "data".
func (i *Invoices) Correct(ctx context.Context, id string, correction string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{
		method:   http.MethodPost,
		path:     invoicePath(id) + "/corrections",
		jsonBody: map[string]string{"correction": correction},
	})
}

// Discard gives up on a rejected NF-e or NFC-e.
// POST /invoices/:id/discard — unwrap "data".
func (i *Invoices) Discard(ctx context.Context, id string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{method: http.MethodPost, path: invoicePath(id) + "/discard"})
}

// Sync asks the SEFAZ for the final answer of an NF-e or NFC-e.
// POST /invoices/:id/sync — unwrap "data".
func (i *Invoices) Sync(ctx context.Context, id string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{method: http.MethodPost, path: invoicePath(id) + "/sync"})
}

// EventXML downloads the XML of an event (cancellation, correction).
// GET /invoices/:id/events/:eventId/xml — raw binary.
func (i *Invoices) EventXML(ctx context.Context, id string, eventID string) (DownloadedFile, *ArquivixError) {
	return requestFile(ctx, i.t, http.MethodGet, invoicePath(id)+"/events/"+url.PathEscape(eventID)+"/xml")
}

// PDFWithLayout downloads the DANFE of an NF-e or NFC-e in the given layout.
// GET /invoices/:id/pdf?layout= — raw binary.
func (i *Invoices) PDFWithLayout(ctx context.Context, id string, layout PDFLayout) (DownloadedFile, *ArquivixError) {
	query := url.Values{}
	queryAdd(query, "layout", string(layout))
	return requestFileQuery(ctx, i.t, http.MethodGet, invoicePath(id)+"/pdf", query)
}

func numberingQuery(params NfeNumberingParams) url.Values {
	query := url.Values{}
	queryAdd(query, "type", string(params.Type))
	queryAdd(query, "companyId", params.CompanyID)
	return query
}

// Numbering returns the last number of each series.
// GET /invoices/numbering — unwrap "data".
func (i *Invoices) Numbering(ctx context.Context, params NfeNumberingParams) ([]NfeLastNumber, *ArquivixError) {
	return requestJSON[[]NfeLastNumber](ctx, i.t, requestSpec{method: http.MethodGet, path: "/invoices/numbering", query: numberingQuery(params)})
}

// NumberGaps returns the unused number ranges of each series.
// GET /invoices/number-gaps — unwrap "data".
func (i *Invoices) NumberGaps(ctx context.Context, params NfeNumberingParams) ([]NfeNumberGap, *ArquivixError) {
	return requestJSON[[]NfeNumberGap](ctx, i.t, requestSpec{method: http.MethodGet, path: "/invoices/number-gaps", query: numberingQuery(params)})
}

func inutilizationQuery(params NfeInutilizationListParams) url.Values {
	query := url.Values{}
	queryAdd(query, "type", string(params.Type))
	queryAdd(query, "companyId", params.CompanyID)
	queryAdd(query, "status", params.Status)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// CreateInutilization inutilizes a range of NF-e or NFC-e numbers.
// POST /invoices/inutilizations — unwrap "data".
func (i *Invoices) CreateInutilization(ctx context.Context, params NfeInutilizationCreateParams, idempotencyKey string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, i.t, requestSpec{
		method:         http.MethodPost,
		path:           "/invoices/inutilizations",
		jsonBody:       params,
		idempotencyKey: idempotencyKey,
	})
}

// ListInutilizations returns one page of inutilizations.
// GET /invoices/inutilizations — unwrap "none".
func (i *Invoices) ListInutilizations(ctx context.Context, params NfeInutilizationListParams) ([]Document, Pagination, *ArquivixError) {
	return requestPage[Document](ctx, i.t, "/invoices/inutilizations", inutilizationQuery(params))
}

// InutilizationXML downloads the XML of an inutilization.
// GET /invoices/inutilizations/:id/xml?type= — raw binary.
func (i *Invoices) InutilizationXML(ctx context.Context, id string, typ NfeType) (DownloadedFile, *ArquivixError) {
	query := url.Values{}
	queryAdd(query, "type", string(typ))
	return requestFileQuery(ctx, i.t, http.MethodGet, "/invoices/inutilizations/"+url.PathEscape(id)+"/xml", query)
}

// RevenueSummary returns the revenue of the year against the MEI or Simples
// Nacional limit. A nil params uses the current year.
// GET /companies/:id/revenue-summary — unwrap "data".
func (c *Companies) RevenueSummary(ctx context.Context, id string, params *RevenueSummaryParams) (RevenueSummary, *ArquivixError) {
	query := url.Values{}
	if params != nil {
		queryAddInt(query, "year", params.Year)
		queryAdd(query, "origem", params.Origem)
	}
	return requestJSON[RevenueSummary](ctx, c.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(id) + "/revenue-summary",
		query:  query,
	})
}

// GetNfeSettings returns the NF-e and NFC-e settings of a company.
// GET /companies/:id/nfe-settings — unwrap "data".
func (c *Companies) GetNfeSettings(ctx context.Context, id string, params *NfeSettingsParams) (Document, *ArquivixError) {
	query := url.Values{}
	if params != nil {
		queryAdd(query, "check", params.Check)
	}
	return requestJSON[Document](ctx, c.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(id) + "/nfe-settings",
		query:  query,
	})
}

// UpdateNfeSettings changes the NF-e and NFC-e settings of a company.
// PUT /companies/:id/nfe-settings — unwrap "data".
func (c *Companies) UpdateNfeSettings(ctx context.Context, id string, params Document) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{
		method:   http.MethodPut,
		path:     "/companies/" + url.PathEscape(id) + "/nfe-settings",
		jsonBody: params,
	})
}

// Check asks the government which DPS numbers are already used.
// POST /companies/:id/dps-sequence/check — unwrap "data".
func (d *DPSSequence) Check(ctx context.Context, companyID string) (DPSNumberingCheck, *ArquivixError) {
	return requestJSON[DPSNumberingCheck](ctx, d.t, requestSpec{
		method: http.MethodPost,
		path:   "/companies/" + url.PathEscape(companyID) + "/dps-sequence/check",
	})
}

// Confirm confirms the DPS numbering, optionally from LastNumber.
// POST /companies/:id/dps-sequence/confirm — unwrap "data".
func (d *DPSSequence) Confirm(ctx context.Context, companyID string, params DPSConfirmParams) (DPSSequenceInfo, *ArquivixError) {
	return requestJSON[DPSSequenceInfo](ctx, d.t, requestSpec{
		method:   http.MethodPost,
		path:     "/companies/" + url.PathEscape(companyID) + "/dps-sequence/confirm",
		jsonBody: params,
	})
}

// Procurador says whether a procurador certificate can sign for the company.
// GET /companies/:companyId/certificates/procurador — unwrap "data".
func (c *Certificates) Procurador(ctx context.Context, companyID string) (ProcuradorCertificate, *ArquivixError) {
	return requestJSON[ProcuradorCertificate](ctx, c.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(companyID) + "/certificates/procurador",
	})
}

func operationPath(id string) string {
	return "/integrations/operations/" + url.PathEscape(id)
}

// ListPending returns the operations waiting for a decision.
// GET /integrations/operations — unwrap "data".
func (o *IntegrationOperations) ListPending(ctx context.Context, params *IntegrationOperationListParams) ([]IntegrationOperation, *ArquivixError) {
	query := url.Values{}
	if params != nil {
		queryAdd(query, "environment", string(params.Environment))
		queryAddInt(query, "limit", params.Limit)
	}
	return requestJSON[[]IntegrationOperation](ctx, o.t, requestSpec{method: http.MethodGet, path: "/integrations/operations", query: query})
}

// Get returns an operation with its sale.
// GET /integrations/operations/:id — unwrap "data".
func (o *IntegrationOperations) Get(ctx context.Context, id string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, o.t, requestSpec{method: http.MethodGet, path: operationPath(id)})
}

// Ignore drops an operation, with a reason (up to 200 characters).
// POST /integrations/operations/:id/ignore — unwrap "data".
func (o *IntegrationOperations) Ignore(ctx context.Context, id string, reason string) (IntegrationOperation, *ArquivixError) {
	return requestJSON[IntegrationOperation](ctx, o.t, requestSpec{
		method:   http.MethodPost,
		path:     operationPath(id) + "/ignore",
		jsonBody: map[string]string{"reason": reason},
	})
}

// Resolve completes an operation and issues its invoice.
// POST /integrations/operations/:id/resolve — unwrap "data".
func (o *IntegrationOperations) Resolve(ctx context.Context, id string, params IntegrationOperationResolveParams) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, o.t, requestSpec{method: http.MethodPost, path: operationPath(id) + "/resolve", jsonBody: params})
}

// ListKind returns the favorites of one kind ("service" or "product").
// GET /companies/:id/service-favorites?kind= — unwrap "data".
func (s *ServiceFavorites) ListKind(ctx context.Context, companyID string, kind string) ([]ServiceFavorite, *ArquivixError) {
	query := url.Values{}
	queryAdd(query, "kind", kind)
	return requestJSON[[]ServiceFavorite](ctx, s.t, requestSpec{
		method: http.MethodGet,
		path:   "/companies/" + url.PathEscape(companyID) + "/service-favorites",
		query:  query,
	})
}

// ListRunsOfType returns one page of runs of a schedule of the given type
// ("nfse" or "nfe").
// GET /schedules/:id/runs?type= — unwrap "none".
func (s *Schedules) ListRunsOfType(ctx context.Context, id string, typ string, params *ListParams) ([]ScheduleRun, Pagination, *ArquivixError) {
	query := listQuery(params)
	queryAdd(query, "type", typ)
	return requestPage[ScheduleRun](ctx, s.t, schedulePath(id)+"/runs", query)
}

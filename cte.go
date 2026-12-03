package arquivixnfse

import (
	"context"
	"net/http"
	"net/url"
)

// Cte issues and follows CT-e (road freight, model 57). Homologação (test)
// only for now: a live key gets NFE_PRODUCTION_DISABLED.
type Cte struct {
	t *Transport
}

func ctePath(id string) string {
	return "/cte/" + url.PathEscape(id)
}

func cteListQuery(params *CteListParams) url.Values {
	query := url.Values{}
	if params == nil {
		return query
	}
	queryAdd(query, "companyId", params.CompanyID)
	queryAdd(query, "status", params.Status)
	queryAddInt(query, "limit", params.Limit)
	queryAdd(query, "cursor", params.Cursor)
	return query
}

// Readiness says whether the carrier is credentialed at the SVRS.
// GET /cte/readiness?companyId= — unwrap "data".
func (c *Cte) Readiness(ctx context.Context, companyID string) (CteReadiness, *ArquivixError) {
	query := url.Values{}
	queryAdd(query, "companyId", companyID)
	return requestJSON[CteReadiness](ctx, c.t, requestSpec{method: http.MethodGet, path: "/cte/readiness", query: query})
}

// Create issues a CT-e. POST /cte — unwrap "data".
func (c *Cte) Create(ctx context.Context, params Document, idempotencyKey string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{method: http.MethodPost, path: "/cte", jsonBody: params, idempotencyKey: idempotencyKey})
}

// List returns one page of CT-e. GET /cte — unwrap "none".
func (c *Cte) List(ctx context.Context, params *CteListParams) ([]Document, Pagination, *ArquivixError) {
	return requestPage[Document](ctx, c.t, "/cte", cteListQuery(params))
}

// Iterate walks every page of CT-e, calling fn per item until it returns
// false.
func (c *Cte) Iterate(ctx context.Context, params *CteListParams, fn func(Document) bool) *ArquivixError {
	return iteratePages[Document](ctx, c.t, "/cte", cteListQuery(params), fn)
}

// Get returns a CT-e. GET /cte/:id — unwrap "data".
func (c *Cte) Get(ctx context.Context, id string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{method: http.MethodGet, path: ctePath(id)})
}

// Resubmit sends the corrected body of a rejected CT-e. PUT /cte/:id.
func (c *Cte) Resubmit(ctx context.Context, id string, params Document) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{method: http.MethodPut, path: ctePath(id), jsonBody: params})
}

// Cancel cancels an authorized CT-e (justification of 15 to 255 characters).
// POST /cte/:id/cancel.
func (c *Cte) Cancel(ctx context.Context, id string, justification string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{
		method:   http.MethodPost,
		path:     ctePath(id) + "/cancel",
		jsonBody: map[string]string{"justification": justification},
	})
}

// Correct sends a correction letter. corrections are the CteCorrection items
// of the contract. POST /cte/:id/correction.
func (c *Cte) Correct(ctx context.Context, id string, corrections []Document) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{
		method:   http.MethodPost,
		path:     ctePath(id) + "/correction",
		jsonBody: map[string]any{"corrections": corrections},
	})
}

// Discard gives up on a rejected CT-e. POST /cte/:id/discard.
func (c *Cte) Discard(ctx context.Context, id string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{method: http.MethodPost, path: ctePath(id) + "/discard"})
}

// Sync asks the SEFAZ for the final answer. POST /cte/:id/sync.
func (c *Cte) Sync(ctx context.Context, id string) (Document, *ArquivixError) {
	return requestJSON[Document](ctx, c.t, requestSpec{method: http.MethodPost, path: ctePath(id) + "/sync"})
}

// Events returns the events of a CT-e. GET /cte/:id/events — unwrap "data".
func (c *Cte) Events(ctx context.Context, id string) ([]Document, *ArquivixError) {
	return requestJSON[[]Document](ctx, c.t, requestSpec{method: http.MethodGet, path: ctePath(id) + "/events"})
}

// EventXML downloads the XML of an event. GET /cte/:id/events/:eventId/xml.
func (c *Cte) EventXML(ctx context.Context, id string, eventID string) (DownloadedFile, *ArquivixError) {
	return requestFile(ctx, c.t, http.MethodGet, ctePath(id)+"/events/"+url.PathEscape(eventID)+"/xml")
}

// PDF downloads the DACTE. GET /cte/:id/pdf.
func (c *Cte) PDF(ctx context.Context, id string) (DownloadedFile, *ArquivixError) {
	return requestFile(ctx, c.t, http.MethodGet, ctePath(id)+"/pdf")
}

// XML downloads the CT-e XML. GET /cte/:id/xml.
func (c *Cte) XML(ctx context.Context, id string) (DownloadedFile, *ArquivixError) {
	return requestFile(ctx, c.t, http.MethodGet, ctePath(id)+"/xml")
}

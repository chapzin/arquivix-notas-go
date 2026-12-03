package arquivixnfse

import (
	"context"
	"net/http"
	"net/url"
)

// ServiceCodes suggests national service codes for a description.
//
// Preview: GET /service-codes/suggest is not in the published contract yet;
// until it is, the API may answer 404.
type ServiceCodes struct {
	t *Transport
}

// Suggest returns up to 5 candidate codes for q (1 to 200 characters).
// GET /service-codes/suggest — unwrap "data".
func (s *ServiceCodes) Suggest(ctx context.Context, q string, params *ServiceCodeSuggestParams) (ServiceCodeSuggestion, *ArquivixError) {
	query := url.Values{}
	query.Set("q", q)
	if params != nil {
		queryAdd(query, "company_id", params.CompanyID)
	}
	return requestJSON[ServiceCodeSuggestion](ctx, s.t, requestSpec{method: http.MethodGet, path: "/service-codes/suggest", query: query})
}

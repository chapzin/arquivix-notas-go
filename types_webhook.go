package arquivixnfse

// WebhookEvent is an event type a webhook can subscribe to. The accepted
// values are listed in WebhookEvents.
type WebhookEvent string

// WebhookEvents are the event types accepted when creating a webhook
// (NFS-e, NF-e, NFC-e and CT-e). The webhook.test event is only sent by
// Webhooks.Test and cannot be subscribed.
var WebhookEvents = [...]WebhookEvent{
	"nfse.invoice.authorized",
	"nfse.invoice.rejected",
	"nfse.invoice.failed",
	"nfse.invoice.reconciliation_required",
	"nfse.invoice.manual_review",
	"nfse.invoice.documents_ready",
	"nfse.invoice.email_sent",
	"nfse.invoice.email_failed",
	"nfse.invoice.fiscal_discrepancy",
	"nfse.invoice.cancelled",
	"nfse.invoice.cancellation_rejected",
	"nfse.invoice.taker_rejected",
	"nfe.document.authorized",
	"nfe.document.rejected",
	"nfe.document.denied",
	"nfe.document.failed",
	"nfe.document.reconciliation_required",
	"nfe.document.manual_review",
	"nfe.document.documents_ready",
	"nfe.document.email_sent",
	"nfe.document.email_failed",
	"nfe.document.cancelled",
	"nfe.document.cancellation_rejected",
	"nfe.document.corrected",
	"nfe.inutilization.completed",
	"nfe.inutilization.rejected",
	"nfce.document.authorized",
	"nfce.document.rejected",
	"nfce.document.denied",
	"nfce.document.failed",
	"nfce.document.reconciliation_required",
	"nfce.document.manual_review",
	"nfce.document.documents_ready",
	"nfce.document.email_sent",
	"nfce.document.email_failed",
	"nfce.document.cancelled",
	"nfce.document.cancellation_rejected",
	"nfce.inutilization.completed",
	"nfce.inutilization.rejected",
	"nfce.contingency.deadline_near",
	"nfe.contingency.entered",
	"nfe.contingency.exited",
	"cte.document.authorized",
	"cte.document.rejected",
	"cte.document.denied",
	"cte.document.reconciliation_required",
	"cte.document.manual_review",
	"cte.document.cancelled",
	"cte.document.cancellation_rejected",
	"cte.document.corrected",
	"nfse.invoice.viewed",
}

// WebhookCreateParams are the fields accepted by Webhooks.Create.
type WebhookCreateParams struct {
	URL    string         `json:"url"`
	Events []WebhookEvent `json:"events"`
}

// Webhook is a registered webhook endpoint.
type Webhook struct {
	ID     string         `json:"id"`
	URL    string         `json:"url"`
	Events []WebhookEvent `json:"events"`
	Active bool           `json:"active"`
	// Environment is "test" or "live": a webhook created with an API key is
	// tied to that key's environment and only receives its events.
	Environment Environment `json:"environment"`
	CreatedAt   string      `json:"createdAt"`
	UpdatedAt   string      `json:"updatedAt"`
}

// WebhookWithSecret is returned by Webhooks.Create only — the signing
// secret is shown once and cannot be retrieved again.
type WebhookWithSecret struct {
	ID     string         `json:"id"`
	URL    string         `json:"url"`
	Events []WebhookEvent `json:"events"`
	Active bool           `json:"active"`
	// Environment is "test" or "live".
	Environment Environment `json:"environment"`
	CreatedAt   string      `json:"createdAt"`
	UpdatedAt   string      `json:"updatedAt"`
	Secret      string      `json:"secret"`
}

// DeliveryListParams are the filters accepted by Deliveries.List and
// Deliveries.Iterate. A nil *DeliveryListParams is treated as the zero
// value.
type DeliveryListParams struct {
	// Hours limits the window to the last N hours. Zero means no window.
	Hours int
	// Environment filters by EnvironmentTest or EnvironmentLive.
	Environment Environment
	InvoiceID   string
	DocumentID  string
	EventType   WebhookEvent
	// Status is "pending", "sent", "delayed", "failed" or "manual_retry".
	Status string
	Limit  int
	Cursor string
}

// WebhookDelivery is one delivery attempt of a webhook event.
type WebhookDelivery struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenantId"`
	WebhookConfigID string         `json:"webhookConfigId"`
	EventType       string         `json:"eventType"`
	Environment     Environment    `json:"environment"`
	URL             string         `json:"url"`
	Payload         map[string]any `json:"payload"`
	StatusCode      int            `json:"statusCode"`
	ResponseBody    string         `json:"responseBody"`
	ErrorMessage    string         `json:"errorMessage"`
	Status          string         `json:"status"`
	DurationMS      int            `json:"durationMs"`
	RetryCount      int            `json:"retryCount"`
	NextRetryAt     string         `json:"nextRetryAt"`
	LastError       string         `json:"lastError"`
	CreatedAt       string         `json:"createdAt"`
}

// WebhookDeliveryStats are the delivery counters for a time window.
type WebhookDeliveryStats struct {
	Total   int `json:"total"`
	Sent    int `json:"sent"`
	Failed  int `json:"failed"`
	Pending int `json:"pending"`
	Delayed int `json:"delayed"`
}

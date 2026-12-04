package arquivixnfse

// Document is a JSON object returned or accepted by the API as is. The large
// NF-e, NFC-e and CT-e payloads use it; see spec/openapi.json for the fields.
type Document = map[string]any

// NfeType says which goods invoice an operation targets: NF-e (model 55) or
// NFC-e (model 65). Both are available in homologação (test) only for now.
type NfeType string

const (
	NfeTypeNFe  NfeType = "nfe"
	NfeTypeNFCe NfeType = "nfce"
)

// RevenueSummary is the revenue of a company in a year against the limit of
// its regime (MEI or Simples Nacional). Amounts are in reais.
type RevenueSummary struct {
	CompanyID string  `json:"company_id"`
	Year      int     `json:"year"`
	Regime    *string `json:"regime"`
	// Origem is the origin asked: "todas", "arquivix" or "externa".
	Origem      string  `json:"origem"`
	FaturadoAno float64 `json:"faturado_ano"`
	// LimiteBase is "producao": the limit fields count only production notes.
	LimiteBase string `json:"limite_base"`
	// FaturadoPorOrigem is the year total of each origin, whatever Origem is.
	FaturadoPorOrigem RevenueByOrigin `json:"faturado_por_origem"`
	PorMes            []float64       `json:"por_mes"`
	LimiteVigente     *float64        `json:"limite_vigente"`
	LimiteRegra       string          `json:"limite_regra"`
	PercentualUsado   *float64        `json:"percentual_usado"`
	ProjecaoAno       *float64        `json:"projecao_ano"`
	// Faixa is "ok", "atencao" (from 80% of the limit) or "passou"; nil
	// without a limit.
	Faixa *string `json:"faixa"`
	// Excesso is "ate_20" (up to 20% over the limit) or "acima_20" when a
	// MEI went above its limit (LC 123/2006, art. 18-A, §7º); nil otherwise.
	Excesso *string `json:"excesso"`
	// ExcessoEfeito says in Portuguese what the excess means for the MEI,
	// with the provision; nil when there is no excess.
	ExcessoEfeito *string `json:"excesso_efeito"`
	// AvisoAnoAnterior warns in Portuguese that the previous year went above
	// its own limit, so the company may no longer be MEI; nil otherwise.
	AvisoAnoAnterior *string `json:"aviso_ano_anterior"`
	// ProximoDas is the next DAS-MEI of a MEI; nil for any other regime.
	ProximoDas  *RevenueNextDAS      `json:"proximo_das"`
	TopClientes []RevenueTopCustomer `json:"top_clientes"`
	TopServicos []RevenueTopService  `json:"top_servicos"`
}

// RevenueNextDAS is the next DAS-MEI seen from today (Brasília time).
type RevenueNextDAS struct {
	// Vencimento is the due date, YYYY-MM-DD: day 20, or the next business
	// day when the 20th falls on a Saturday, Sunday or national holiday.
	Vencimento string `json:"vencimento"`
	// Competencia is the month this DAS pays, YYYY-MM.
	Competencia string `json:"competencia"`
	// AdiadoPor says why the due date left the 20th: "sábado", "domingo" or
	// "feriado nacional"; nil when it did not.
	AdiadoPor *string `json:"adiado_por"`
}

// RevenueTopCustomer is one of the customers that billed the most in the year.
type RevenueTopCustomer struct {
	Nome  string  `json:"nome"`
	Total float64 `json:"total"`
}

// RevenueTopService is one of the services that billed the most in the year.
type RevenueTopService struct {
	Codigo    *string `json:"codigo"`
	Descricao string  `json:"descricao"`
	Total     float64 `json:"total"`
}

// RevenueByOrigin splits the revenue of the year by origin.
type RevenueByOrigin struct {
	Arquivix float64 `json:"arquivix"`
	Externa  float64 `json:"externa"`
}

// RevenueSummaryParams are the options of Companies.RevenueSummary. Year 0
// uses the current year. Origem ("todas" by default, "arquivix", "externa")
// filters FaturadoAno, PorMes and the tops; the limit fields always add both
// origins.
type RevenueSummaryParams struct {
	Year   int
	Origem string
}

// DPSNumberingCheck is the answer of DPSSequence.Check: which numbers from
// NextNumber on the government already has.
type DPSNumberingCheck struct {
	Series        string  `json:"series"`
	NextNumber    int64   `json:"nextNumber"`
	UsedNumbers   []int64 `json:"usedNumbers"`
	SuggestedNext int64   `json:"suggestedNext"`
	MoreMayBeUsed bool    `json:"moreMayBeUsed"`
	CheckedAt     *string `json:"checkedAt"`
}

// DPSConfirmParams are the fields of DPSSequence.Confirm. A nil LastNumber
// keeps the numbering as it is.
type DPSConfirmParams struct {
	LastNumber *int64 `json:"lastNumber,omitempty"`
}

// ProcuradorCertificate says whether a procurador certificate can sign for
// the company.
type ProcuradorCertificate struct {
	Available    bool    `json:"available"`
	TaxID        *string `json:"taxId"`
	CompanyProxy bool    `json:"companyProxy"`
}

// NfeLastNumber is the last number taken in an NF-e or NFC-e series.
type NfeLastNumber struct {
	CompanyID  string `json:"companyId"`
	Series     int    `json:"series"`
	LastNumber int    `json:"lastNumber"`
}

// NfeNumberGap is a range of unused numbers in a series (End inclusive).
type NfeNumberGap struct {
	CompanyID string `json:"companyId"`
	Series    int    `json:"series"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
}

// NfeNumberingParams are the filters of Invoices.Numbering and
// Invoices.NumberGaps.
type NfeNumberingParams struct {
	Type      NfeType
	CompanyID string
}

// NfeInutilizationListParams are the filters of Invoices.ListInutilizations.
type NfeInutilizationListParams struct {
	Type      NfeType
	CompanyID string
	// Status is "pending", "homologada" or "rejected".
	Status string
	Limit  int
	Cursor string
}

// NfeInutilizationCreateParams are the fields of Invoices.CreateInutilization.
type NfeInutilizationCreateParams struct {
	Type          NfeType `json:"type"`
	CompanyID     string  `json:"companyId"`
	Series        int     `json:"series"`
	Start         int     `json:"start"`
	End           int     `json:"end"`
	Justification string  `json:"justification"`
}

// NfeValidateParams are the options of Invoices.Validate.
type NfeValidateParams struct {
	// IncludeXML asks for the signed XML the SEFAZ would receive.
	IncludeXML bool
}

// NfeSettingsParams are the options of Companies.GetNfeSettings. Check
// "sefaz" asks the SEFAZ for the state registration.
type NfeSettingsParams struct {
	Check string
}

// PDFLayout is the DANFE layout of a goods invoice PDF.
type PDFLayout string

const (
	PDFLayout80mm PDFLayout = "80mm"
	PDFLayoutA4   PDFLayout = "a4"
)

// CteListParams are the filters of Cte.List and Cte.Iterate.
type CteListParams struct {
	CompanyID string
	Status    string
	Limit     int
	Cursor    string
}

// CteReadiness says whether the carrier is credentialed to issue CT-e.
type CteReadiness struct {
	Status     string  `json:"status"`
	Message    string  `json:"message"`
	Credential *string `json:"credential"`
	CheckedAt  string  `json:"checkedAt"`
}

// IntegrationOperationListParams are the filters of
// IntegrationOperations.ListPending.
type IntegrationOperationListParams struct {
	Environment Environment
	Limit       int
}

// IntegrationOperationResolveParams are the fields of
// IntegrationOperations.Resolve.
type IntegrationOperationResolveParams struct {
	Customer  Document `json:"customer,omitempty"`
	SendEmail *bool    `json:"sendEmail,omitempty"`
	Service   Document `json:"service,omitempty"`
}

// ServiceCodeConfidence is how sure a service code suggestion is.
type ServiceCodeConfidence string

// ServiceCodeCandidate is one suggested national service code.
type ServiceCodeCandidate struct {
	CTribNac  string                `json:"cTribNac"`
	ItemLC116 string                `json:"item_lc116"`
	Descricao string                `json:"descricao"`
	Motivo    string                `json:"motivo"`
	Confianca ServiceCodeConfidence `json:"confianca"`
}

// ServiceCodeMEIWarning warns that the activity may not fit a MEI.
type ServiceCodeMEIWarning struct {
	Ocupacao string `json:"ocupacao"`
	Mensagem string `json:"mensagem"`
	Fonte    string `json:"fonte"`
}

// ServiceCodeSuggestion is the answer of ServiceCodes.Suggest.
type ServiceCodeSuggestion struct {
	Candidatos []ServiceCodeCandidate `json:"candidatos"`
	AvisoMEI   *ServiceCodeMEIWarning `json:"aviso_mei"`
}

// ServiceCodeSuggestParams are the options of ServiceCodes.Suggest.
type ServiceCodeSuggestParams struct {
	CompanyID string
}

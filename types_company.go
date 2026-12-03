package arquivixnfse

// TaxRegime is one of the Brazilian corporate tax regimes accepted when
// creating a company. Arquivix serves only MEI and Simples Nacional: any other
// value is rejected with 422 ERROR_TAX_REGIME_NOT_SUPPORTED.
type TaxRegime string

const (
	TaxRegimeMEI             TaxRegime = "MEI"
	TaxRegimeSimplesNacional TaxRegime = "Simples Nacional"
	// TaxRegimeLucroPresumido and TaxRegimeLucroReal are in the contract's
	// enum, but Arquivix only issues for MEI and Simples Nacional.
	TaxRegimeLucroPresumido TaxRegime = "Lucro Presumido"
	TaxRegimeLucroReal      TaxRegime = "Lucro Real"
)

// CompanyAddressInput is the address supplied when creating or updating a
// company. All fields are optional. State is the two-letter UF and Zip the CEP
// (8 digits, with or without punctuation).
type CompanyAddressInput struct {
	Street     string `json:"street,omitempty"`
	Number     string `json:"number,omitempty"`
	Complement string `json:"complement,omitempty"`
	District   string `json:"district,omitempty"`
	City       string `json:"city,omitempty"`
	State      string `json:"state,omitempty"`
	Zip        string `json:"zip,omitempty"`
}

// CompanyCreateParams are the fields accepted by Companies.Create.
type CompanyCreateParams struct {
	LegalName string `json:"legalName"`
	// TaxID is the CNPJ.
	TaxID     string    `json:"taxId"`
	TaxRegime TaxRegime `json:"taxRegime"`
	// MunicipalityCode is the IBGE code of the company's city (7 digits).
	MunicipalityCode string `json:"municipalityCode"`
	TradeName        string `json:"tradeName,omitempty"`
	// MunicipalReg is stored, but only sent on the invoice when
	// SendMunicipalReg is true.
	MunicipalReg string `json:"municipalReg,omitempty"`
	// SendMunicipalReg defaults to false: turn it on only if the city
	// registered the company in the national registry.
	SendMunicipalReg *bool `json:"sendMunicipalReg,omitempty"`
	// DefaultServiceCode is the national service code (6 digits) used when an
	// invoice omits service.code.
	DefaultServiceCode string `json:"defaultServiceCode,omitempty"`
	SimpleNational     *bool  `json:"simpleNational,omitempty"`
	SpecialRegime      string `json:"specialRegime,omitempty"`
	// SimplesRate is required for Simples Nacional and ignored for MEI: the
	// effective total rate (%) of your DAS, as in the PGDAS-D, e.g. "6.54"
	// (0 to 100, at most 2 decimals).
	SimplesRate string `json:"simplesRate,omitempty"`
	// SimplesIssRate (Simples Nacional only) is the effective ISS rate (%) of
	// your bracket (1.80 to 5.00), needed when a customer withholds ISS.
	SimplesIssRate string               `json:"simplesIssRate,omitempty"`
	Address        *CompanyAddressInput `json:"address,omitempty"`
}

// CompanyUpdateParams are the fields accepted by Companies.Update. Fields
// left at their zero value are omitted from the request, leaving the
// server-side value unchanged.
type CompanyUpdateParams struct {
	// The CNPJ (taxId) cannot be changed, so it is not accepted here.
	LegalName          string    `json:"legalName,omitempty"`
	TradeName          string    `json:"tradeName,omitempty"`
	MunicipalReg       string    `json:"municipalReg,omitempty"`
	SendMunicipalReg   *bool     `json:"sendMunicipalReg,omitempty"`
	MunicipalityCode   string    `json:"municipalityCode,omitempty"`
	DefaultServiceCode string    `json:"defaultServiceCode,omitempty"`
	TaxRegime          TaxRegime `json:"taxRegime,omitempty"`
	SimpleNational     *bool     `json:"simpleNational,omitempty"`
	SpecialRegime      string    `json:"specialRegime,omitempty"`
	// SimplesRate updates the Simples rate (%), e.g. "6.54", for example every
	// month. Leave empty to keep the current value. Ignored for MEI.
	SimplesRate string `json:"simplesRate,omitempty"`
	// SimplesIssRate updates the ISS rate (%) of the Simples bracket.
	SimplesIssRate string               `json:"simplesIssRate,omitempty"`
	Address        *CompanyAddressInput `json:"address,omitempty"`
}

// Company is a fiscal company (emitente) registered with the API. Optional
// fields are absent from the JSON when unset and map to their zero value.
// SetupGaps lists what is still pending (municipality_code, certificate).
type Company struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenantId"`
	LegalName           string    `json:"legalName"`
	TradeName           string    `json:"tradeName"`
	TaxID               string    `json:"taxId"`
	MunicipalReg        string    `json:"municipalReg"`
	SendMunicipalReg    bool      `json:"sendMunicipalReg"`
	DefaultServiceCode  string    `json:"defaultServiceCode"`
	MunicipalityCode    string    `json:"municipalityCode"`
	TaxRegime           TaxRegime `json:"taxRegime"`
	SimpleNational      bool      `json:"simpleNational"`
	SpecialRegime       string    `json:"specialRegime"`
	AddressStreet       string    `json:"addressStreet"`
	AddressNumber       string    `json:"addressNumber"`
	AddressComplement   string    `json:"addressComplement"`
	AddressDistrict     string    `json:"addressDistrict"`
	AddressCity         string    `json:"addressCity"`
	AddressState        string    `json:"addressState"`
	AddressZip          string    `json:"addressZip"`
	FiscalSchemaVersion string    `json:"fiscalSchemaVersion"`
	Environment         string    `json:"environment"`
	Status              string    `json:"status"`
	CreatedAt           string    `json:"createdAt"`
	UpdatedAt           string    `json:"updatedAt"`
	DeletedAt           string    `json:"deletedAt"`
	SetupGaps           []string  `json:"setupGaps"`
	SimplesRate         string    `json:"simplesRate"`
	SimplesIssRate      string    `json:"simplesIssRate"`
	// MunicipalityAgreement is what the Receita says about the municipality's
	// adhesion to the national system.
	MunicipalityAgreement *MunicipalityAgreement `json:"municipalityAgreement"`
	// Warnings are registry warnings (TAX_REGIME_REGISTRY_MISMATCH,
	// MEI_MUNICIPALITY_MISMATCH).
	Warnings []RegistryWarning `json:"warnings"`
}

// MunicipalityAgreement is the municipality's adhesion to the national NFS-e
// system. Status is not_checked, active, inactive, no_national_issuer, unknown
// or not_found; a status added later arrives as it came.
type MunicipalityAgreement struct {
	AgreementType string `json:"agreementType"`
	CheckedAt     string `json:"checkedAt"`
	Status        string `json:"status"`
}

// RegistryWarning is a mismatch between the company and the public registry.
type RegistryWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

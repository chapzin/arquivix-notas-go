# Changelog

## Unreleased

### Docs

- README (en/pt-BR), AI agents (MCP) section: 24 tools now return a preview with `confirmation_token` first; `schedule_update`, `schedule_cancel`, `nfe_correct` and `nfe_settings_update` joined the list. Another token or changed arguments return `CONFIRMATION_INVALID`. Third-party text in MCP results is listed in `_meta["arquivix/untrusted_fields"]`; treat it as data. MCP-only change: REST contract and SDK code unchanged.
- README (en/pt-BR): "First invoice in 5 steps" block for MCP agents. Call `company_fiscal_status` first and follow its new `next_step` (`{ code, message, tools }`, `null` only when nothing is pending; codes `company_blocked`, `company_setup_incomplete`, `certificate_missing`, `certificate_expired`, `invoice_in_review`, `service_code_missing`, `ready_first_invoice`; not in `company_list`/`company_get`; NFS-e only). Also fixes a missing comma in the confirmation paragraph.

## 0.9.0 (2026-12-17)

REST contract unchanged (0.8.0, 150 operations).

### Added

- Webhook signature with timestamp, `VerifySignatureV1(rawBody, timestamp, signature, secret, ...WebhookVerifyOptions)` and `DefaultWebhookTolerance`. The verifier checks `X-Arquivix-Timestamp` and `X-Arquivix-Signature-V1: v1=<hex>`, the HMAC-SHA256 of `<timestamp>.<raw body>`. It rejects a timestamp more than 5 minutes (300 s, adjustable) away from the clock in either direction, a header outside `v1=` + 64 lowercase hex, and compares in constant time. Tested with the shared vector (`whsec_test_123`, timestamp `1797528000`).

### Deprecated

- `VerifySignature` (`Deprecated:`): `X-Arquivix-Signature: sha256=<hex>` signs the body only, with no timestamp, so it does not stop replays. The API keeps sending it until 2027-06-30; move to the v1 verifier.

### Docs

- README (en and pt-BR): the AI agents (MCP) section now covers the three ways to connect: sign in with the account (OAuth), the API key in the `Authorization: Bearer` or `X-API-Key` header (never in the URL; start with the test key) and the local program `npx -y arquivix-notas-mcp`. Server name `arquivix`; config for each assistant at <https://notas.arquivix.com/en/connect>.
- README (en and pt-BR): the AI agents (MCP) section now says the agent confirms an action with `confirm: true` plus the `confirmation_token` from the preview, after the person's yes (MCP server change of 2026-12-17; REST contract 0.8.0 and types unchanged).
- README (en and pt-BR): the webhook verification example uses the v1 verifier; the pt-BR README gains that section.

## 0.8.0 (2026-12-04)

Follows the public API contract of `spec/openapi.json` (150 operations; `info.version` 0.8.0). Every change is additive.

### Added

- `IntegrationConnections.Update(ctx, id, IntegrationConnectionUpdateParams{IssueOnPayment})` (`PATCH /integrations/connections/{id}`): `false` (the default for a new connection) marks as paid the authorized NFS-e already issued and never issues; `true` issues an invoice per paid sale. Turning it on in live answers `409 ERROR_INTEGRATION_ISSUE_ON_PAYMENT_LOCKED` (Test only for now, Production coming soon). `IntegrationConnectionCreateParams.IssueOnPayment` (`*bool`).
- `IntegrationConnection.IssueOnPayment` and `IntegrationConnection.CredentialHints` (`map[string]*string`: last 4 characters of each secret you gave, nil when shorter than 12; a secret is never returned whole).
- `IntegrationOperation.PaymentMatch` (`IntegrationPaymentMatch`, an open string: `matched`, `already_paid`, `ambiguous`, `unmatched`, `undone`; empty for a sale that issues) and `IntegrationOperation.PaidInvoiceID`.
- `client.IntegrationPayments.ListUnmatched(ctx, *IntegrationUnmatchedListParams)` (`GET /integrations/payments/unmatched`): payments that marked no invoice, with `Candidates` (`IntegrationUnmatchedPayment`, `IntegrationPaymentCandidate`).
- `IntegrationOperations.MatchPayment(ctx, id, invoiceID)` (`POST /integrations/operations/{id}/match`). Errors `409 ERROR_PAYMENT_NOT_PENDING`, `ERROR_PAYMENT_INVOICE_INVALID`, `ERROR_PAYMENT_INVOICE_ALREADY_PAID`; `Resolve` and `CompleteCustomer` of a payment answer `409 ERROR_OPERATION_IS_PAYMENT`.

### Changed

- `spec/openapi.json` follows the API contract 0.8.0.

## 0.7.0 (2026-12-04)

Follows the public API contract of `spec/openapi.json` (147 operations; `info.version` 0.7.0). Every change is additive.

### Added

- Due date and reminder per NFS-e: `Invoices.SetPaymentTerms(ctx, id, PaymentTermsParams{DueDate, Reminder})` (`PUT /invoices/{id}/payment-terms`, body `{dueDate, reminder}`, both required and nullable: null removes the date or follows the company reminder). Errors `409 ERROR_INVOICE_NOT_PAYABLE` and `422 ERROR_PAYMENT_DUE_DATE_INVALID`.
- `Invoice.PaymentDueDate` and `Invoice.PaymentReminder`.
- `InvoiceListParams.Payment` (`receivable`, `viewed`, `paid`); `OverviewCounts.Receivable`.
- `InvoicePix.Unavailable` (`*InvoicePixUnavailable` `{Code, Message}`): why a note goes without a Pix when the amount is in doubt.
- `ServiceTaxProfile` and its create/update params carry the INSS withholding of the Simples Nacional Anexo IV (`InssWithholding`, `InssWithholdingService`, `InssWithholdingWaiver`).
- `RevenueSummary.ProximoDas` (`*RevenueNextDAS`): the next DAS-MEI of a MEI (`Vencimento` YYYY-MM-DD, `Competencia` YYYY-MM, `AdiadoPor` `sábado` | `domingo` | `feriado nacional` | nil). Nil outside the MEI.

### Changed

- The vendored contract follows the API again (`info.version` 0.7.0, 147 operations): `MunicipalityAgreement` status may be `no_national_issuer` (the municipality is not set up for the national issuers, E0039), and the descriptions of the calculation `pendencias` and of the agreement status were updated. The SDK keeps any status it does not know yet as it came. `spec/API-CHANGELOG.md` is now `spec/CHANGELOG.md`, the name `spec/README.md` links to, and the README states the contract 0.7.0 with 147 operations.

## Unreleased

### Docs

- README: "AI agents (MCP)" section with the one-line connection for Claude Code and Cursor, a sample prompt and the link to the prompt recipes.

## 0.6.0 (2026-12-03)

Follows the public API contract of `spec/openapi.json` (146 operations; `info.version` 0.6.0).

### Added

- `ExplainedError` carries `Tela` (the panel screen where the field is fixed: `nota.cliente`, `nota.servico`, `nota.data`, `empresa`, `empresa.numeracao`, `empresa.certificado`, or nil) and `OndeCorrigir` (where to fix it, in plain Portuguese); `Acao` may be `falar_com_suporte`.
- `RevenueSummary.LimiteBase` (`producao`): the limit fields count only production notes.
- Payment reminder (`GET`/`PUT /companies/{id}/payment-reminder`): `Companies.GetPaymentReminder|SetPaymentReminder`, types `PaymentReminder` and `SetPaymentReminderParams`.
- NFS-e imported read only from the national portal: `client.ExternalInvoices.List|Iterate|Get` (filters `CompanyID`, `Direction`, `Year`, `Limit`, `Cursor`), type `ExternalInvoice`.
- Push notices of a signed-in person (an API key gets 403 `ERROR_USER_REQUIRED`): `client.Devices.Register|Delete` and `client.NotificationPreferences.Get|Update`.
- `Invoices.Overview` takes an optional source (`OverviewSourceArquivix`, `OverviewSourceAll`, `OverviewSourceExternal`); `InvoiceOverview.Source`.
- Revenue summary: `RevenueSummaryParams.Origem` (`todas`, `arquivix`, `externa`), `RevenueSummary.Origem` and `FaturadoPorOrigem`.

### Changed

- `InvoiceOverview.RecentInvoices` is now `[]OverviewRecentInvoice`: it embeds `Invoice` (so `.ID`, `.Status` keep working) and decodes NF-e/NFC-e and imported lines into `Short`, whose `amount` is decimal text. Before, those lines failed to decode.

## 0.5.0 (2026-12-03)

Follows the public API contract of `spec/openapi.json` (138 operations, 51 webhook events; `info.version` 0.5.0).

### Added

- Revenue summary: `excesso` (`ate_20`, `acima_20` or null), `excesso_efeito` and `aviso_ano_anterior` (Portuguese text or null) for a MEI above the limit (LC 123/2006, art. 18-A, §7º); all three are null outside the MEI.
- Pix, static by the company key, with no automatic reconciliation (a note is marked paid by hand): `Companies.GetPixKey|SetPixKey|DeletePixKey` (`/companies/{id}/pix-key`), `Invoices.Pix|MarkPaid|UnmarkPaid` (`GET /invoices/{id}/pix`, `POST` and `DELETE /invoices/{id}/paid`).
- E-mail preferences (`GET`/`PUT /email-preferences`, `dasMeiReminder`): `client.EmailPreferences.Get|Update`.
- Invoice fields: `Invoice.ViewedAt|PaidAt|ExplainedError`, `OverviewCounts.Viewed|Paid`, `InvoiceCalculation.Pendencias`.
- Webhook event `nfse.invoice.viewed`.

### Changed

- `ServiceCodes.Suggest` is part of the contract now; it is no longer a preview.

## 0.4.0 (2026-12-03)

Follows the public API contract 0.4.0 (`spec/openapi.json`, 129 operations, 50 webhook events).

### Added

- `Companies.RevenueSummary(ctx, id, *RevenueSummaryParams)` (`GET /companies/{id}/revenue-summary`): revenue of the year against the limit of the regime, month by month, with top customers and services (`RevenueSummary`).
- NF-e and NFC-e (homologação only for now): `Invoices.CreateNfe`, `Validate`, `GetByExternalID`, `Resubmit`, `Correct`, `Discard`, `Sync`, `EventXML`, `PDFWithLayout`, `Numbering`, `NumberGaps`, `CreateInutilization`, `ListInutilizations`, `InutilizationXML`; `Companies.GetNfeSettings` / `UpdateNfeSettings`.
- CT-e (homologação only for now): new `client.Cte` with `Readiness`, `Create`, `List`, `Iterate`, `Get`, `Resubmit`, `Cancel`, `Correct`, `Discard`, `Sync`, `Events`, `EventXML`, `PDF`, `XML`.
- `DPSSequence.Check` / `Confirm`, `Certificates.Procurador`, `IntegrationOperations.ListPending|Get|Resolve|Ignore`, `ServiceFavorites.ListKind`, `Schedules.ListRunsOfType`.
- New filters: `InvoiceListParams.Type` / `Origin`, `ScheduleListParams.Type`, `DeliveryListParams.InvoiceID` / `DocumentID` / `EventType` / `Status`.
- `WebhookEvents` has the 50 events of the contract (`nfe.*`, `nfce.*`, `cte.*`).
- Preview, outside the contract: `client.ServiceCodes.Suggest` for `GET /service-codes/suggest`. The route is not published yet and may answer `404` until it is.
- `README.pt-BR.md`.

### Changed

- `InvoiceCustomerAddress` follows the contract: `Country` and `MunicipalityCode` were removed; `Number`, `Complement`, `District` and `CityCode` were added. When an address is sent, every field but `Complement` is required.
- The NF-e, NFC-e and CT-e payloads are typed as `Document` (`map[string]any`) for now.

## 0.3.0

Follows the public API contract 0.3.0 (OpenAPI at <https://notas.arquivix.com/openapi.json>, vendored in `spec/openapi.json`). The SDK now covers all 94 operations.

### Breaking

- `Invoices.Create` returns `InvoiceCreateResult` (`Invoice` or `Schedule`): `Options.Type` `SCHEDULE` and the new `RECURRING` answer with a schedule (snake_case fields), not an invoice.
- `Invoices.SendEmail` takes `*InvoiceEmailParams` (optional destination) before the idempotency key.
- `CreditBalance`: removed `OverageUnits`, `OverageAmountCents` and `TenantID`; added `PlanRemaining` and `AvulsoBalance`; `Balance` is an `int` and includes loose notes. `CreditTransaction.Amount` is an `int`.
- `BillingUsage`: removed `OverageUnits` and `OverageAmountCents`; added `AvulsoBalance`. `BillingSubscription` gained `StripePortalAvailable`, `StripeSubscription` and `PixSubscription`.
- Plan slugs are now `free`, `solo`, `equipe`, `empresa` and `escala` (they were `developer`, `growth`, `scale`, `volume`). Slugs are open strings.
- `ThroughputRPS` of `CreditPlan` is a `float64`; `WebhookDelivery.ResponseBody` is a `string`.
- `InvoiceCustomerInput.TaxID` is optional (a foreign customer has none).

### Added

- Resources: `CNPJ`, `Customers`, `ServiceFavorites`, `AccountantPackage`, `InvoicePackage`, `DPSSequence`, `FiscalPortal`, `Schedules`, `Imports` (multipart upload, template and errors CSV), `FiscalProfiles`, `ServiceTaxProfiles`, `Integrations`, `IntegrationConnections`, `IntegrationOperations`.
- `Invoices.Substitute`, `Invoices.Review`, `Invoices.Overview`, `Credits.PreviewPurchase` (`GET /credits/purchase/preview`, replaces the retired POST).
- `InvoiceListParams.CustomerTaxID`; `purchaseOrder` and `notes`; foreign customers; `options.recurrence`; webhook event `nfse.invoice.taker_rejected` (12 events); `Webhook.Environment`.
- New fields on `Invoice` (`SubstitutesInvoiceID`, `SubstitutionDescription`, `PortalFlag`), `InvoiceEvent` (`Source`, `PortalEvent`, `PortalNsu`) and `Company` (`MunicipalityAgreement`, `Warnings`).
- `Nullable[T]` (`Some`, `Null`) to send an explicit JSON `null` in updates.
- `User-Agent: arquivix-notas-go/<version>` on every request.
- `TestContractCoverage`: loads `spec/openapi.json` and fails when an operation is missing or calls the wrong method or path.

### Changed

- Public price catalog: `Plans.List` and `Plans.Get` (`GET /plans`, `GET /plans/{slug}`, no API key) return `PlanPrice` and take the billing `cycle` (`monthly` or `annual`); `Plans.List` takes `*PlansParams`, `Plans.Get` takes the cycle as its last argument.
- `PackageSummary.Total` is a string decimal such as `"1234.50"` (it was a number).
- `CompanyUpdateParams` no longer has `TaxID`: the CNPJ cannot be changed.
- `Invoice.NFSENumber`, `Invoice.DPSNumber` and `DPSSequenceInfo.LastNumber` are `int64`.
- Nullable fields of the contract (company address, `tradeName`, rates, invoice e-mail status, cancellation reason, portal flag, and `classification`, `applicability` and `calculation` of a calculation) decode as empty or nil.
- `Imports.Emit` and `Invoices.SendEmail` send no body when there are no parameters.

- Error `details` that is an object (not an array) no longer breaks error parsing.
- CI: Go 1.22, 1.23 and stable with `-race`, gofmt check and golangci-lint.

## 0.2.0

Batches, cancel, deduction, Simples rates; MEI and Simples Nacional only.

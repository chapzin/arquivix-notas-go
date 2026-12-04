# Public API changelog

What changed in the public API since **2026-10-26** (version `0.2.0` of the SDKs) up to the current `0.8.0`, so each SDK repository knows what to update. The contract itself is [openapi.json](./openapi.json); the route list is in [README.md](./README.md).

Built from `git log --since=2026-10-26` and the diff of the controllers and DTOs against commit `0543600` (the last one of 2026-10-26).

## 0.8.0 (2026-12-04)

Contract `0.8.0` has **150 operations** (147 + 3). Every change is additive; nothing from 0.7.0 was removed or renamed. Treat `code` and enum values as open strings.

- **A payment marks the invoice as paid:** a connection now chooses what a paid sale does. `IntegrationConnection` gains `issueOnPayment` (boolean): `false` (the default for a connection created from 0.8.0 on) marks as paid the authorized NFS-e already issued, found first by the reference the platform sends (`externalReference`) and otherwise by the customer CPF/CNPJ and the amount, among notes issued from 60 days before to 5 days after the payment; it never issues. `true` issues an invoice per paid sale, as before; connections created before 0.8.0 keep `true`. A refund or dispute undoes the mark. Mercado Pago, Asaas and Eduzz are the platforms this is meant for; it works for every connection.
- `integrationConnections_update` (`PATCH /integrations/connections/{id}`), body `UpdateConnection` `{issueOnPayment: boolean}`, answers the `IntegrationConnection`. Turning it on in live answers `409 ERROR_INTEGRATION_ISSUE_ON_PAYMENT_LOCKED` (coming soon); turning it off is always allowed. `integrationConnections_create` takes `issueOnPayment` as an optional field, with the same rule.
- `IntegrationConnection` gains `credentialHints` (object, field → last 4 characters of each secret you gave, null when the secret has fewer than 12 characters). A secret is never returned whole.
- `IntegrationOperation` and `IntegrationOperationDetail` gain `paymentMatch` (nullable: `matched`, `already_paid`, `ambiguous`, `unmatched`, `undone`; null for a sale that issues) and `paidInvoiceId` (nullable uuid). New `blockReason` values: `payment_ambiguous`, `payment_unmatched`.
- `integrationPayments_listUnmatched` (`GET /integrations/payments/unmatched`, `environment`, `limit`): the payments that marked no invoice, schema `IntegrationUnmatchedPayment` (an `IntegrationOperation` plus `candidates[]` of `IntegrationPaymentCandidate` `{invoiceId, nfseNumber, amountCents, issuedAt, paidAt}`). They are no longer in `integrationOperations_listPending`.
- `integrationOperations_matchPayment` (`POST /integrations/operations/{id}/match`), body `MatchPayment` `{invoiceId}`: marks the chosen invoice as paid. `409 ERROR_PAYMENT_NOT_PENDING`, `ERROR_PAYMENT_INVOICE_INVALID`, `ERROR_PAYMENT_INVOICE_ALREADY_PAID`. `integrationOperations_retry` of a payment looks again for its invoice (for a note issued after the payment came in) and never issues; `integrationOperations_resolve` and `integrationOperations_completeCustomer` of a payment answer `409 ERROR_OPERATION_IS_PAYMENT`.

## 0.7.0 (2026-12-04)

Contract `0.7.0` has **147 operations** (146 + 1). Every change is additive; nothing from 0.6.0 was removed or renamed. Treat `code` and enum values as open strings.

- **Due date and reminder per note:** `invoices_setPaymentTerms` (`PUT /invoices/{id}/payment-terms`), body `SetPaymentTerms` `{dueDate: YYYY-MM-DD | null, reminder: true | false | null}`, both required (null clears). Answers the `Invoice`. With a due date the payment reminder counts `daysAfterIssue` from it; `reminder` true sends the reminder of this note even with the company reminder off (the company still needs a Pix key), false never sends it, null follows the company. A note that is not authorized is `409 ERROR_INVOICE_NOT_PAYABLE`; a due date that is not a real date, is before the issue or is more than a year ahead is `422 ERROR_PAYMENT_DUE_DATE_INVALID`. NFS-e only.
- `Invoice` gains `paymentDueDate` (date, nullable) and `paymentReminder` (boolean, nullable).
- **To receive:** `invoices_list` takes `payment` (`receivable` = authorized NFS-e not paid yet, `viewed` = not paid and the customer opened the public link, `paid` = marked paid). `OverviewCounts` gains `receivable` (required). Nothing is reconciled with a bank.
- **Pix amount:** the Pix of a note now carries what the customer pays according to the authorized NFS-e (vTotNF, otherwise vLiq), not the calculation. `InvoicePix` gains `unavailable` (required, nullable): `{code, message}` when that amount is in doubt and the note goes without a Pix (`copiaECola` and `amount` null). Codes: `WITHHOLDING_NOT_ALLOWED_FOR_REGIME`, `UNKNOWN_REGIME_WITH_WITHHOLDING`, `ISS_WITHHELD_WITHOUT_AMOUNT`, `ISS_WITHHELD_BY_INTERMEDIARY`, `CALCULATION_INCONSISTENT`, `NET_DIFFERS_FROM_NFSE`, `AMOUNT_NOT_POSITIVE`.
- **INSS withheld (Simples Nacional, Anexo IV):** `ServiceTaxProfile` gains `inssWithholding` (`NONE`, `LABOR_ASSIGNMENT`, `CONTRACT_WORK`), `inssWithholdingService` (inciso of IN RFB 2.110/2022, art. 111 or 112, nullable) and `inssWithholdingWaiver` (`NONE`, `ART115_II`, `ART115_III`); `CreateServiceTaxProfile` and `UpdateServiceTaxProfile` take them as optional fields. `Applicability` gains `inssWithholding` (an `Obligation`, optional).

## After 0.6.0 (same `info.version`, 2026-12-03)

The file was regenerated after 0.6.0 without a version bump: still **146 operations**, all changes additive or in descriptions. Treat `code` and enum values as open strings.

- **Invoice rejections explained:** `ExplainedError` (in `Invoice`) gains `tela` (`nota.cliente`, `nota.servico`, `nota.data`, `empresa`, `empresa.numeracao`, `empresa.certificado` or null: the panel screen where it is fixed) and `onde_corrigir` (plain Portuguese, nullable); both are in `required`. `acao` gains `falar_com_suporte`.
- **Calculation:** `InvoiceCalculation.pendencias` also carries the MEI note about the customer (field `customer`, Res. CGSN 140/2018, art. 106, II). Still warnings only.
- **Municipality agreement:** `MunicipalityAgreement.status` gains `no_national_issuer` (municipality not set up for the national issuers, E0039).
- **Revenue summary:** `RevenueSummary` gains `limite_base` (`producao`): the limit fields count only `live` notes; in test they come from the production company of the same tenant and CNPJ.
- **Next DAS-MEI:** `RevenueSummary` (and the `revenue_summary` tool) gains `proximo_das`, in `required` and nullable: for a MEI `{vencimento: YYYY-MM-DD, competencia: YYYY-MM, adiado_por: sábado|domingo|feriado nacional|null}` (day 20 or the next business day, seen from today in Brasília); null for any other regime.
- **Error codes in descriptions:** every top-level code cited in a description now has the `ERROR_` prefix the API answers (for example `403 ERROR_USER_REQUIRED`, `404 ERROR_NO_PLAN_ASSIGNED`, `422 ERROR_PACKAGE_TOO_LARGE`). The codes did not change; only the documentation was wrong.

## 0.6.0 (2026-12-03)

Contract `0.6.0` has **146 operations** (138 + 8). Every change is additive; nothing from 0.5.0 was removed or renamed.

- **Payment reminder:** `companies_getPaymentReminder` / `companies_setPaymentReminder` (`GET`/`PUT /companies/{id}/payment-reminder`), schema `PaymentReminder` (`enabled`, `daysAfterIssue` 1–30, default 3, `maxReminders` = 2, `replyTo`, `enabledAt`, `updatedAt`). Off by default. When on, the customer of each NFS-e issued after `enabledAt` gets at most 2 e-mails with the QR Code, the Pix copia e cola and the link of the note, while the note is authorized, not marked paid, not cancelled nor substituted, and the company has a Pix key. At most 1 reminder a day to the same customer and 200 a day per account. The customer can stop the reminders of that company from the link in the e-mail. Errors `422 ERROR_PAYMENT_REMINDER_DAYS_INVALID` and `422 ERROR_PAYMENT_REMINDER_REPLY_TO_INVALID`.
- The public link of an NFS-e also serves the QR Code as an image at `/d/{token}/pix.png` (outside the `/v1` contract).
- **External invoices (read only):** `externalInvoices_list` (`GET /external-invoices`, filters `company_id`, `direction` `issued`|`received`, `year`, cursor) and `externalInvoices_get` (`GET /external-invoices/{id}`), schema `ExternalInvoice`: NFS-e the company issued outside Arquivix Notas or received as taker, imported from the national portal. `invoices_overview` takes `source` (`arquivix` default, `all`, `external`); `companies_revenueSummary` takes `origem` and counts the external notes the company issued (the limit fields always add both origins). `POST /invoices/{id}/cancel` and `/substitute` with the id of an external note answer `409 ERROR_EXTERNAL_INVOICE_READ_ONLY`.
- **Push notifications:** `devices_register` (`POST /devices`, body `token` + `platform` `android`|`ios`, answers `201` without the token) and `devices_delete` (`DELETE /devices/{id}`, `404 ERROR_DEVICE_NOT_FOUND`); `notificationPreferences_get` / `notificationPreferences_update` (`GET`/`PUT /notification-preferences`, `push.invoiceAuthorized`, `invoiceRejected`, `invoiceViewed`, `invoicePaid`, `dasMeiReminder`). They belong to a signed-in person: an API key answers `403 ERROR_USER_REQUIRED`. Sending stays off until the platform turns it on.

## 0.5.0 (2026-12-03)

Contract `0.5.0` has **138 operations**. Every change is additive; nothing from 0.4.0 was removed or renamed. The `Since` column of [README.md](./README.md) marks the routes below as `0.5.0`.

- **Pix to receive:** `companies_getPixKey`, `companies_setPixKey` and `companies_deletePixKey` (`/companies/{id}/pix-key`); `invoices_getPix` (`GET /invoices/{id}/pix`) answers the static Pix code of an authorized NFS-e; `invoices_markPaid` / `invoices_unmarkPaid` (`POST`/`DELETE /invoices/{id}/paid`, `409 ERROR_INVOICE_NOT_PAYABLE` when the note is not authorized). The invoice gains `viewedAt` and `paidAt`; webhook `nfse.invoice.viewed` (opt-in). The payment is marked by hand: there is no automatic reconciliation.
- **Revenue summary:** `companies_revenueSummary` (`GET /companies/{id}/revenue-summary`): authorized NFS-e of the year against the regime limit. MEI fields `excesso` (`ate_20`, `acima_20`), `excesso_efeito` and `aviso_ano_anterior` are null outside the MEI.
- **E-mail preferences:** `emailPreferences_get` / `emailPreferences_update` (`/email-preferences`, `{ dasMeiReminder }`).
- **Service code suggestion:** `serviceCodes_suggest` (`GET /service-codes/suggest`).
- **Calculation:** `invoices_calculate` of an NFS-e answers `pendencias[]` (`campo`, `mensagem`, `sugestao`), plain warnings that never block.
- `GET /invoices/numbering` is now marked `0.4.0` in the route table (it came with 0.4.0).

## 0.4.0 (2026-11-28)

Contract `0.4.0` has **127 operations** (0.3.0 had 110 in the published file of Arquivix Notas; 17 `operationId`s are new, and the `Since` column of [README.md](./README.md) marks the 27 routes that came after 0.3.0 as `0.4.0`). Nothing from 0.3.0 was removed or renamed, and nothing about NFS-e changed: every change is additive. Treat `code` and enum values as open strings.

### Summary

- **NF-e and NFC-e on `/v1/invoices`**, chosen by `type` (`nfe`, `nfce`; absent means NFS-e). Open to every account, test environment (homologação) only: production answers `422 ERROR_NFE_PRODUCTION_DISABLED`. Details in the two sections below.
- **Product tax calculation:** `invoices_calculate` (`POST /invoices/calculate`) accepts `type: "nfe"` or `"nfce"` and answers, per item and in total, the approximate tax value (Lei 12.741/2012, IBPT table of the issuer's state), the CSOSN 101 credit and the IBS/CBS group (null while the NF-e does not require it). Without the table or the NCM the approximate value is omitted with a warning. `invoices_get` of an NF-e/NFC-e gains `items[].fiscal`. The company NF-e settings gain `pCredSN` (required for CSOSN 101); CSOSN 101 and 500 are accepted.
- **Validate:** `invoices_validate` (`POST /invoices/validate`), dry-run of an NF-e or NFC-e; `?includeXml=true` adds the XML.
- **Correction letter:** `invoices_correct` (`POST /invoices/{id}/corrections`, NF-e only, up to 20 per note).
- **Inutilization and number gaps:** `invoices_createInutilization`, `invoices_listInutilizations` (`/invoices/inutilizations`) and `invoices_numberGaps` (`GET /invoices/number-gaps`), for model 55 and 65.
- **NF-e settings:** `companies_getNfeSettings` / `companies_updateNfeSettings` (`/companies/{id}/nfe-settings`), with `?check=sefaz` and `readiness`.
- **Fiscal events and fixes:** `invoices_listEvents` answers the timeline of states and fiscal events of an NF-e; `invoices_resubmit` (`PUT /invoices/{id}`), `invoices_sync` and `invoices_discard` for a rejected note.
- **Find a note by your own reference:** `invoices_getByExternalId` (`GET /invoices/external/{externalId}`) answers the note (NFS-e, NF-e or NFC-e) like `invoices_get`; none is `404`, more than one is `409 ERROR_EXTERNAL_ID_AMBIGUOUS` with `details`, an array with one entry per match (`id`, `type`, `status`, `createdAt`). The exact `externalId` filter of `invoices_list` now also works for `type=nfe`, `nfce` and `all`.
- **Product favorites:** `serviceFavorites_*` take `kind: "product"` (`?kind=product` lists the products) next to the service favorites.
- **CT-e:** `cte_*` on `/cte` (create, list, get, resubmit, cancel, correction letter, discard, sync, events, XML, DACTE and `cte_readiness`), test environment only.
- **NFS-e by proxy:** `certificates_procurador` (`GET /companies/{companyId}/certificates/procurador`) shows the procurador certificate (the platform or the accounting firm) that signs the NFS-e under procuração.
- **Fiscal XML:** `invoices_downloadEventXml` (`GET /invoices/{id}/events/{eventId}/xml`) and `invoices_downloadInutilizationXml` (`GET /invoices/inutilizations/{id}/xml`, the `procInutNFe`).
- **Webhooks:** `nfe.*` and `nfce.*` events, with `data.documentType` and `data.documentId`.
- **E-mail and PDF/XML links:** `invoices_sendEmail` (`POST /invoices/{id}/email`) also sends NF-e and NFC-e and accepts `regenerateLink`; the e-mail carries direct download buttons instead of attachments.

### Contract corrections in 0.4.0

The 0.3.0 file left some NF-e and NFC-e routes without a declared body or parameter; they are now typed. Wire behaviour did not change.

- **Request bodies** are now declared for `invoices_validate` (same as `invoices_create` for `type` `nfe` or `nfce`), `invoices_resubmit` (`NfeRequest`), `invoices_correct` (`{ correction }`, 15 to 1000 characters) and `invoices_createInutilization` (`companyId`, `type`, `series`, `start`, `end`, `justification` of 15 to 255 characters).
- **`invoices_calculate`** answers `ProductCalculation` for `type` `nfe` or `nfce`: `items[]` (`nItem`, `vProd`, `vTotTrib`, `icmsSn`, `approximateTaxes`, `ibsCbs`, `warnings`), `totals` and `warnings`, each warning being `{ code, message }`.
- **`companies_getNfeSettings`** now lists the `check` query parameter (`sefaz`).
- **`invoices_getByExternalId`:** the `409 ERROR_EXTERNAL_ID_AMBIGUOUS` answer carries `details` as an array, like every other error, with one entry per note (`id`, `type`, `status`, `createdAt`). (It was never released, so no client depends on another shape.)

### Other changes in this version


- New `GET /invoices/numbering?type=nfe|nfce` (`invoices_numbering`): the last number taken per company and series (`companyId`, `series`, `lastNumber`). An inutilization raises it to the end of its range, so the panel warns before inutilizing a range that starts after `lastNumber` + 1. Additive.
- **MCP, breaking for clients that call these tools directly:** `import_emit`, `nfse_issue_batch`, `nfse_cancel` (also with `type` `nfe` and `nfce`), `nfse_substitute`, `nfe_inutilize`, `customer_delete` and `credits_purchase` now take an optional `confirm` boolean. Without `confirm: true` they change nothing and answer `{ status: "preview", done: false, message, preview }`; call again with `confirm: true` to act. A single `nfse_issue` is unchanged. Every tool in `tools/list` now carries MCP `annotations` (`title`, `readOnlyHint`, `destructiveHint`, `idempotentHint`, `openWorldHint`). The REST routes are not affected.
- MCP: `nfe_validate` may answer `warnings` (non-blocking, from the last SEFAZ check kept for the company: it may not be able to issue, or was never checked); `nfe_settings_get` and `nfe_settings_update` no longer show the deprecated `nfceAutoOffline`. `GET /companies/{id}/nfe-settings` now answers `registrationWarning` with the last known warning (as `PUT` does), `readiness.status` `sefaz_rejected` (cStat 257) is kept as the last answer, and `PUT` keeps the stored `nfceAutoOffline` when it is not sent. Additive.
- `readiness.status` of `GET /companies/{id}/nfe-settings?check=sefaz` gains `sefaz_rejected` (the SEFAZ answered the consulta with a rejection) and `readiness` gains `sefazCStat` and `sefazReason` (null otherwise), so the person sees what the SEFAZ said. Additive.
- `POST /invoices/{id}/email` now also sends an authorized NF-e or NFC-e again (the XML and the DANFE or DANFCE), to the recipient or to the `email` in the body; same `202` answer `{ emailId, status }` and same codes (`ERROR_DOCUMENTS_NOT_READY`, `ERROR_INVOICE_CANCELLED_NO_EMAIL`, `ERROR_CUSTOMER_EMAIL_MISSING`, `ERROR_IDEMPOTENCY_KEY_INVALID`). Nothing changes for NFS-e.
- The accountant monthly package now also carries the NFC-e (folder `nfce/`); `nfe-resumo.csv` gets a last column, `modelo` (55 or 65).
- MCP: new tool `nfe_repeat` (issue a new NF-e or NFC-e copying a previous one; code `NFE_REPEAT_NOT_NORMAL` for a note that is not a normal sale); `nfse_email_resend` takes `type`.
- `GET /companies/{id}/nfe-settings` (`companies_getNfeSettings`) gains `?check=sefaz` and a `readiness` field (null when never checked). With `check=sefaz` it asks the SEFAZ "Consulta Cadastro" with the company certificate and answers `status` (`ready`, `ie_suggested`, `ie_choose`, `no_registration`, `not_enabled`, `not_credentialed`, `ie_mismatch`, `unavailable`, `no_certificate`, `company_incomplete`), a plain `message` and `suggestedStateRegistration`; without it no SEFAZ call is made and `readiness` is the last conclusive answer kept. There is no separate readiness route. MCP: `nfe_settings_get` takes `check_sefaz`. `PUT /companies/{id}/nfe-settings` may now leave `stateRegistration` out (the IE the SEFAZ has is used when exactly one is enabled; else `422 ERROR_STATE_REGISTRATION_REQUIRED`), answers `registrationWarning` when the SEFAZ says the saved IE will be refused, and an NF-e/NFC-e is stopped with `422 STATE_REGISTRATION_NOT_ENABLED` when a fresh consulta says so. Additive.
- `GET /fiscal-portal/status` answers a new field, `connection` (`state`, `since`, `ourSide`): what the connection tests see (`ok`, `portal_down`, `gov_unreachable_from_us`, `no_internet`, `emission_failures`). Additive; invoices wait in the queue in every state.

### NFC-e in test mode (homologação)

NFC-e (consumer sale, model 65) joins the same `/invoices` routes with `type: "nfce"`. It is open to every account (no release; production answers `422 ERROR_NFE_PRODUCTION_DISABLED` until it is turned on), runs only against the SEFAZ test environment and starts in SP. Nothing about NFS-e or NF-e changed: the NFC-e only adds values and optional fields.

- `invoices_create`, `invoices_validate` and `invoices_resubmit` accept the NFC-e body (`recipient` optional, `indPres` 1, 4 or 5, `payments[].card`; no `natOp`); the `202` answer is `{ type: "nfce", id, status, replayed? }`. `invoices_list` takes `type=nfce`, and `type=all` also brings the NFC-e.
- `invoices_get` of an NFC-e adds `qrCode` and `urlChave`. `invoices_downloadPdf` answers the DANFCE (80 mm cupom); `?layout=a4` answers the same note on an A4 page (the NF-e and the NFS-e ignore `layout`).
- `invoices_correct` on a NFC-e answers `422 ERROR_INVOICE_OPERATION_NOT_SUPPORTED` (there is no correction letter). `invoices_cancel` is meant for the first 30 minutes. `invoices_createInutilization` and `invoices_numberGaps` take `type=nfce`.
- Company settings (`companies_getNfeSettings` / `companies_updateNfeSettings`) gain `nfceDefaultSeries` (0 to 999, default 1).
- New codes in `details[].code` of a `422 ERROR_NFE_VALIDATION_FAILED` (open string): `ERROR_NFCE_CONSUMER_ID_REQUIRED`, `ERROR_NFCE_DELIVERY_ADDRESS_REQUIRED`, `ERROR_NFCE_IND_PRES_INVALID`, `ERROR_NFCE_CARD_DATA_REQUIRED`, `ERROR_NFCE_CARD_BRAND_INVALID`, `ERROR_NFCE_CARD_NOT_ALLOWED`, `ERROR_NFCE_NO_PAYMENT_AMOUNT`, `ERROR_NFCE_SCOPE_NOT_SUPPORTED`.
- New webhook events, with `data.documentType: "nfce"`: `nfce.document.authorized`, `.rejected`, `.denied`, `.failed`, `.reconciliation_required`, `.manual_review`, `.documents_ready`, `.email_sent`, `.email_failed`, `.cancelled`, `.cancellation_rejected`, and `nfce.inutilization.completed` / `nfce.inutilization.rejected`.
- MCP: `type: "nfce"` in `nfse_issue`, `nfse_list` (and `all`), `nfse_get`, `nfse_cancel`, `nfse_review` and the downloads; `nfe_validate` takes `type`; `nfe_inutilize` and `nfe_number_gaps` take `model` 55 or 65; `nfe_settings_update` takes `nfce_default_series`.

### NF-e in test mode (homologação)

NF-e (goods, model 55) joins the API **inside the existing `/invoices` routes**, chosen by a `type`. It is open to every account (no release; production answers `422 ERROR_NFE_PRODUCTION_DISABLED` until it is turned on), runs only against the SEFAZ test environment, and is for Simples Nacional / MEI companies in every state. Arquivix Notas does not calculate NF-e taxes: the caller sends CFOP, NCM and CSOSN.

#### Note for SDK and client generators: nothing about NFS-e changed

- No NFS-e route, field, enum value, status or error code was renamed or removed. A request without `type` is an NFS-e, and an NFS-e answer still has no `type` (absent means `nfse`).
- `invoices_create` accepts `type: "nfe"` in the body; its `202` answer for an NF-e (`200` when the same `Idempotency-Key` is repeated) is `{ type: "nfe", id, status, replayed? }`. `invoices_list` takes `type=nfse|nfe|all` (default `nfse`): `nfe` lists NF-e, `all` answers a summary shape with a keyset cursor, and the NFS-e-only filters (`from`, `to`, `externalId`, `customerTaxId`, `origin`) are refused with `400` for `nfe` and `all`.
- Every route that has an `{id}` (`invoices_get`, `_cancel`, `_listEvents`, `_downloadXml`, `_downloadPdf`, `_createDownloadUrl`) finds the document by its id, so the same operation serves both types. An operation that exists for only one type answers `422 ERROR_INVOICE_OPERATION_NOT_SUPPORTED` when asked for the other (for example `invoices_correct`, `invoices_discard` or inutilization for an NFS-e). The cancel body of an NF-e is `{ justification }` (15 to 255 characters), not `{ reason, description }`.
- An NF-e issue (`POST`) and a resubmission (`PUT`) require the `Idempotency-Key` header (1 to 200 characters); for an NFS-e it stays optional.
- Treat `code` as an open string: new ones appear (`ERROR_NFE_VALIDATION_FAILED`, `ERROR_COMPANY_NFE_INCOMPLETE`, `ERROR_STATE_REGISTRATION_INVALID`, `ERROR_UF_NOT_ENABLED`, `ERROR_NFE_PRODUCTION_DISABLED`, `ERROR_NFE_INVALID_STATE`, `ERROR_JUSTIFICATION_LENGTH`, `ERROR_CORRECTION_LENGTH`, `ERROR_CORRECTION_LIMIT_REACHED`, `ERROR_INUTILIZATION_RANGE_*`, `ERROR_IDEMPOTENCY_KEY_*`, `ERROR_INVOICE_OPERATION_NOT_SUPPORTED`, ...). NF-e errors add `type` (`communication`, `validation` or `configuration`).

#### New operations (tag `NF-e` for the company settings; the others are tagged `Invoices`)

| Operation | Route | What it does |
| --- | --- | --- |
| `companies_getNfeSettings` / `companies_updateNfeSettings` | `GET` / `PUT /companies/{id}/nfe-settings` | IE, CRT, default series, nature of the operation and CSOSN; `missing` lists what the company still lacks |
| `invoices_validate` | `POST /invoices/validate` | Dry-run of an NF-e (`type` in the body); `?includeXml=true` adds the XML |
| `invoices_resubmit` | `PUT /invoices/{id}` | Fix and send a rejected NF-e again, same number |
| `invoices_sync` | `POST /invoices/{id}/sync` | Ask the SEFAZ about the note by its access key |
| `invoices_discard` | `POST /invoices/{id}/discard` | Give up a rejected NF-e |
| `invoices_correct` | `POST /invoices/{id}/corrections` | Correction letter (CC-e), up to 20 per note |
| `invoices_createInutilization` / `invoices_listInutilizations` | `POST` / `GET /invoices/inutilizations` | Inutilize a range of numbers (`type` required) |
| `invoices_numberGaps` | `GET /invoices/number-gaps?type=nfe` | Skipped numbers per company and series |

Existing operations that gained the NF-e behaviour: `invoices_create`, `invoices_list`, `invoices_get`, `invoices_cancel`, `invoices_listEvents` (for an NF-e it answers the timeline of states and fiscal events, not paginated), `invoices_downloadXml` (authorized `nfeProc`), `invoices_downloadPdf` (DANFE) and `invoices_createDownloadUrl`.

#### Webhooks

New events, with `data.documentType: "nfe"` and `data.documentId` instead of `invoiceId`: `nfe.document.authorized`, `.rejected`, `.denied`, `.failed`, `.reconciliation_required`, `.manual_review`, `.cancelled`, `.cancellation_rejected`, `.corrected`, `.documents_ready`, `.email_sent`, `.email_failed`, and `nfe.inutilization.completed` / `nfe.inutilization.rejected`. The NFS-e events and their payload did not change; the filter by `invoiceId` keeps working.

#### MCP

`nfse_issue`, `nfse_list`, `nfse_get`, `nfse_cancel`, `nfse_review`, `nfse_get_download_url` and `nfse_download_pdf` take an optional `type` (`nfse` default, `nfe`; `nfse_list` also `all`); without it they behave exactly as before. New tools, listed for every account: `nfe_validate`, `nfe_correct`, `nfe_inutilize`, `nfe_number_gaps`, `nfe_settings_get`, `nfe_settings_update`.

## 0.3.0 (2026-11-24)

### Breaking changes

Update these first. Each one changes something an SDK built for 0.2.0 sends or reads.

1. **Plan slugs were renamed.** `developer`, `growth`, `scale` and `volume` no longer exist. The slugs are now `free`, `solo`, `equipe`, `empresa` and `escala`. Where it shows: `plan.slug` in `GET /billing/plan` and `slug` of each item in `GET /credits/plans`. Do not hard-code the list: treat the slug as an open string and read the allowances from the plan (`monthlyCreditAllowance`: `solo` 100, `equipe` 250, `empresa` 600, `escala` 1200; extra notes cost R$ 0,99).
2. **`POST /invoices` with `options.type` `SCHEDULE` no longer answers with an invoice.** `SCHEDULE` and the new `RECURRING` create a *schedule* and answer `202` with it (see `Schedule`, `snake_case` fields). The note only exists when the schedule runs (09:00 America/Sao_Paulo, Monday to Friday; a weekend date runs on Monday). `competenceDate` is now the date of the first run and must be from tomorrow on. Handle both bodies in `invoices_create`: `data` is an `Invoice` for `IMMEDIATE` and a `Schedule` otherwise. Follow the runs with `schedules_listRuns`.
3. **`GET /credits` changed its fields.** `overageUnits` and `overageAmountCents` are gone (there is no overage billing). `balance` is now the plan notes left plus the loose notes bought separately (plan notes of a lapsed plan count 0). New: `planRemaining`, `avulsoBalance`. `hardLimit` stays.
4. **`GET /billing/plan` changed its fields.** `usage.overage_units` and `usage.overage_amount_cents` are gone; `usage.avulso_balance` is new. `subscription` gained `stripe_portal_available` (boolean), `stripe_subscription` (boolean: `true` while the account has a live Stripe subscription) and `pix_subscription` (an object with the active or pending Pix subscription, or `null`). `plan.monthly_price_cents` follows the new price table. The 404 of a workspace without a plan now has `code: "ERROR_NO_PLAN_ASSIGNED"`.
5. **`POST /credits/purchase/preview` is now `GET /credits/purchase/preview?units=N`.** The old route only answered `410 Gone`. The new one prices a one-off purchase: `{ units, unitPriceCents, totalCents }` (R$ 0,99 each, at least 3 notes, whole numbers). Buying is done in the dashboard.
6. **A test key can no longer reach live webhooks.** Webhooks created with an API key are tied to that key's environment (`environment` is `test` or `live`) and only receive its events; `GET /webhooks`, `GET /webhooks/deliveries` and the delivery stats show only the key's environment. A client that managed live webhooks with a `arquivix_test_` key must use a `arquivix_live_` key. (Integration connections and operations follow the same rule from their first release.)
7. **Webhook destinations are checked more strictly.** URLs that resolve to private, loopback, link-local, CGNAT, benchmarking, multicast or NAT64/6to4 addresses are refused when the webhook is registered and when it is delivered.

### Corrections of the documented shapes

The old Swagger (served only in development) did not match the real answers. If an SDK model was copied from it, check these against `openapi.json`:

- **Invoice.** The API returns the stored fields plus the derived `documentsStatus` (`pending` or `ready`), `emailStatus` and `stage`. It has `documentsReadyAt`, `lastEmailStatus` and `lastEmailSentAt`. The fields `documentsReady` and `lastEmail` shown by the old Swagger do not exist in the invoice (`documentsReady` exists only inside webhook payloads). Dates are ISO 8601; unknown values are `null`, not absent.
- **Envelope.** Every JSON answer is `{ data }` (lists add `pagination`), with two exceptions: `GET /health/live` answers the bare status object, and the file downloads (`invoices_downloadXml`, `invoices_downloadPdf`, `invoicePackage_download`, `imports_downloadTemplate`, `imports_downloadErrors`) answer the file itself, not JSON. `invoices_calculate` answers `{ data: InvoiceCalculation }`, not the bare calculation.
- **Numbers.** `Invoice.nfseNumber` and `Invoice.dpsNumber` are JSON integers (`int64`, at most 15 digits, so safe in JavaScript); the leading zeros of the printed number are not kept. `PackageSummary.total` is a decimal string (`"1234.50"`); money elsewhere is a number or `...Cents`.
- **Nullable fields.** Where a field can be `null` the schema says so (`nullable`, and `null` is listed in enums such as `emailStatus`, `cancellationReason` and `portalFlag`; an optional object is `anyOf` the object or `null`). `Company.tradeName`, the `address*` fields and the rates are `null` when not set.
- **Lists** answer `{ data, pagination: { limit, hasMore, nextCursor } }` (camelCase). The cursor is opaque. In `customers_search` and the schedule lists it is the offset of the next page, still to be passed back untouched.
- **Errors** are `{ statusCode, code, message, details?, requestId }`; every `code` has the `ERROR_` prefix, feature codes included (`ERROR_CNPJ_INVALID`, `ERROR_CNPJ_LOOKUP_UNAVAILABLE`, `ERROR_CHECKOUT_INVALID`, `ERROR_PACKAGE_TOO_LARGE`, `ERROR_NO_PLAN_ASSIGNED`, `ERROR_DPS_NUMBER_BELOW_CURRENT`, ...). `code` is not an enum: new codes appear.
- **Casing.** `GET /billing/plan`, `/schedules` and `/imports` answer in `snake_case`; everything else in `camelCase`.
- **Invoice statuses** (10, unchanged): `queued`, `processing`, `authorized`, `rejected`, `retry_pending`, `reconciliation_required`, `manual_review`, `failed`, `cancelling`, `cancelled`. New transitions: `authorized` can go straight to `cancelled` (the Sefin cancelled it because a substitute was authorized, or the cancellation was made on the national portal); `manual_review` can be resolved to `reconciliation_required`, `authorized` or `rejected` (see `invoices_review`).

### New operations

| Area | Operations |
| --- | --- |
| Invoices | `invoices_substitute` (`POST /invoices/{id}/substitute`), `invoices_review` (resolve `manual_review`), `invoicePackage_download` / `invoicePackage_summary` (monthly ZIP for the accountant), `fiscalPortal_status` |
| Companies | `dpsSequence_get` / `dpsSequence_set` / `dpsSequence_check` / `dpsSequence_confirm` (check the numbering with the government before the first note; error `ERROR_DPS_NUMBERING_CHECK_UNAVAILABLE`; continue the DPS numbering from another system; error `ERROR_DPS_NUMBER_BELOW_CURRENT`), `accountantPackage_get` / `_update` / `_send` / `_listSends` |
| Customers | `cnpj_lookup` (`GET /cnpj/{cnpj}`), `customers_search`, `customers_get`, `customers_update`, `customers_delete` |
| Service favorites | `serviceFavorites_list` / `_create` / `_delete` |
| Schedules | `schedules_list` / `_get` / `_update` / `_pause` / `_resume` / `_cancel` / `_listRuns` |
| Imports | `imports_start` / `_list` / `_get` / `_emit` / `_listRows` / `_updateRow` / `_discard` / `_downloadTemplate` / `_downloadErrors` |
| Integrations | `integrations_listProviders`, `integrationConnections_*` (create, list, get, validate, updateCredentials, activate, pause, disconnect, listRules, replaceRules, listEvents, listOperations), `integrationOperations_completeCustomer` / `_retry` |
| Credits | `credits_previewPurchase` (see breaking change 5) |
| Plans | `plans_list` and `plans_get` (`GET /plans`, `GET /plans/{slug}`): the public price list of the paid plans, with `monthlyAllowance`, `basePriceCents`, `monthlyEquivalentCents` and `chargeTotalCents` for the `monthly` or `annual` cycle. They need no API key |
| Health | `health_live` (existed, now documented) |

The fiscal profile and the service tax profile routes (`fiscalProfiles_*`, `serviceTaxProfiles_*`) already existed in 0.2.0; they are documented now.

### New and changed fields

Requests (`POST /invoices`, `POST /invoices/calculate`, batch items, schedules):

- `options.type` accepts `RECURRING`, with `options.recurrence: { frequency: WEEKLY | BIWEEKLY | MONTHLY, endsOn? }` (required for `RECURRING`, refused otherwise).
- `purchaseOrder` (up to 60 characters, DPS `xPed`) and `notes` (up to 2000, DPS `xInfComp`) on the invoice. They come back in `serviceSnapshot.purchaseOrder` and `serviceSnapshot.notes`.
- `customer.foreign` for a customer outside Brazil (`taxId` or `noTaxIdReason`, `country`, `postalCode`, `city`, `region`, `street`, `number`, `district`, `complement?`). It cannot be combined with `customer.taxId` or `customer.address`; `customer.name` is then required.
- `customer.name` may be omitted when the customer was already saved: it is filled from the CPF/CNPJ.
- `GET /invoices` accepts `customerTaxId` (CPF or CNPJ, digits).
- `POST /invoices/{id}/email` accepts `{ email }` to send to another address than the customer's.
- `POST /invoices/{id}/substitute` replaces an authorized invoice: only `description` (why), `service.description`, `purchaseOrder` and `notes` can change.
- Company: `municipalityAgreement` (what the Receita says about the municipality's adhesion to the national system).

Responses:

- Invoice: `substitutesInvoiceId`, `substitutionDescription` (on a substitute), `portalFlag` (`taker_rejected` or `blocked`, from the national portal).
- Invoice events: `source` (`portal` or `null`), `portalEvent`, `portalNsu`.
- Webhook event type `nfse.invoice.taker_rejected` (the customer rejected the invoice on the portal). The full list is `WebhookEventType` in the document: 12 `nfse.invoice.*` types.
- Error codes added: `ERROR_INVOICE_NOT_SUBSTITUTABLE`, `ERROR_SCHEDULE_NOT_FOUND`, `ERROR_SCHEDULE_LIMIT`, `ERROR_SCHEDULE_STATE`, `ERROR_IMPORT_*`. `lastErrorCode` of an invoice can be a Sefin rule (`E0014`, ...) or a Arquivix Notas code such as `DPS_NUMBER_ALREADY_USED`.

### Behavior changes that are not breaking

- `GET /invoices/overview` without `period` now answers the documented 7 days (it answered 30 days and left `period` out of the body).
- `POST /imports/{id}/emit` and `POST /invoices/{id}/email` accept a request without a body: `requestBody.required` is `false`, and the schemas stay documented (`EmitImport` with the optional boolean `sendEmail`, `RequestInvoiceEmail` with the optional `email`). A call to `imports_emit` without a body answered 500 and now works.
- Request integers are typed `integer`: `SetDpsSequence.lastNumber` (`int64`, 0 to 999999999999999, required), `CreateServiceFavorite.amountCents` (`int64`, at least 1) and `CursorPagination.limit`. SDKs that generated `number`/`double` for them should now use an integer type.
- `PATCH /companies/{id}` no longer lists `taxId` in the request: the CNPJ cannot change (the same value is ignored, any other is a 422).
- `POST /invoices/batches`: `results[].error.details` is a list of issues (it was documented as an object).

- A competence date in the future is refused for an immediate emission (`422` with `ERROR_FUTURE_DATE` in `details[].code`; Sefin rule `E0015`); use `SCHEDULE` to issue later. `competenceDate` may be at most 15 days ahead (31 for `RECURRING`).
- Test-environment DPS numbering starts at a high number so it does not collide with notes issued before (`E0014`). Use `dpsSequence_set` to continue from the last number issued elsewhere.
- A MEI or Simples Nacional issuer can only change the description, the purchase order and the notes in a substitute (`E0061`).
- Removing a member from the workspace revokes the API keys that member created.
- `GET /webhooks/deliveries` takes the filters `invoice_id`, `event_type` and `status`, and `hours` may be up to 720 (30 days); a larger value is a 400. Each `WebhookDelivery` has the new `invoiceId` (`null` for events without an invoice, such as `webhook.test`).

## 0.2.0 (2026-10-26)

First contract the SDKs were written for. It was never published as a document: it had to be read from the controllers.

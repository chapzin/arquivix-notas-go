package test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

func TestCompaniesPaymentReminder(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"enabled": true, "daysAfterIssue": 5, "maxReminders": 2,
		"replyTo": null, "enabledAt": "2026-12-03T10:00:00.000Z", "updatedAt": "2026-12-03T10:00:00.000Z"}}`)
	on, days := true, 5
	reminder, err := client.Companies.SetPaymentReminder(context.Background(), "co_1", arquivixnfse.SetPaymentReminderParams{
		Enabled: &on, DaysAfterIssue: &days, ReplyTo: arquivixnfse.Null[string](),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodPut || call.path != "/v1/companies/co_1/payment-reminder" {
		t.Errorf("unexpected request %s %s", call.method, call.path)
	}
	if call.body != `{"enabled":true,"daysAfterIssue":5,"replyTo":null}` {
		t.Errorf("unexpected body %s", call.body)
	}
	if !reminder.Enabled || reminder.DaysAfterIssue != 5 || reminder.MaxReminders != 2 || reminder.ReplyTo != nil {
		t.Errorf("unexpected reminder %+v", reminder)
	}

	client = single(t, &call, http.StatusOK, `{"data": {"enabled": false, "daysAfterIssue": 3, "maxReminders": 2,
		"replyTo": "financeiro@example.com", "enabledAt": null, "updatedAt": null}}`)
	reminder, err = client.Companies.GetPaymentReminder(context.Background(), "co_1")
	if err != nil || call.method != http.MethodGet || reminder.Enabled || reminder.ReplyTo == nil {
		t.Fatalf("unexpected get %+v %v %s", reminder, err, call.method)
	}
}

func TestCompaniesPaymentReminderInvalidDays(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusUnprocessableEntity, `{"code": "ERROR_PAYMENT_REMINDER_DAYS_INVALID", "message": "Escolha de 1 a 30 dias."}`)
	days := 40
	_, err := client.Companies.SetPaymentReminder(context.Background(), "co_1", arquivixnfse.SetPaymentReminderParams{DaysAfterIssue: &days})
	if err == nil || err.Code != "ERROR_PAYMENT_REMINDER_DAYS_INVALID" || err.Status != 422 {
		t.Fatalf("unexpected error %+v", err)
	}
}

func TestDevicesAndNotificationPreferences(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusCreated, `{"data": {"id": "dev_1", "platform": "android",
		"createdAt": "2026-12-03T10:00:00.000Z", "updatedAt": "2026-12-03T10:00:00.000Z"}}`)
	device, err := client.Devices.Register(context.Background(), arquivixnfse.RegisterDeviceParams{Token: "fcm-token", Platform: arquivixnfse.DeviceAndroid})
	if err != nil || call.method != http.MethodPost || call.path != "/v1/devices" || device.ID != "dev_1" {
		t.Fatalf("unexpected register %+v %v %s %s", device, err, call.method, call.path)
	}
	if call.body != `{"token":"fcm-token","platform":"android"}` {
		t.Errorf("unexpected body %s", call.body)
	}

	client = single(t, &call, http.StatusOK, `{"data": {"deleted": true}}`)
	if err := client.Devices.Delete(context.Background(), "dev_1"); err != nil || call.method != http.MethodDelete || call.path != "/v1/devices/dev_1" {
		t.Fatalf("unexpected delete %v %s %s", err, call.method, call.path)
	}

	client = single(t, &call, http.StatusOK, `{"data": {"push": {"invoiceAuthorized": true, "invoiceRejected": true,
		"invoiceViewed": true, "invoicePaid": true, "dasMeiReminder": false}}}`)
	off := false
	prefs, err := client.NotificationPreferences.Update(context.Background(), arquivixnfse.UpdateNotificationPreferencesParams{
		Push: arquivixnfse.PushPreferencesUpdate{DasMeiReminder: &off},
	})
	if err != nil || call.method != http.MethodPut || call.path != "/v1/notification-preferences" {
		t.Fatalf("unexpected update %v %s %s", err, call.method, call.path)
	}
	if call.body != `{"push":{"dasMeiReminder":false}}` || prefs.Push.DasMeiReminder || !prefs.Push.InvoicePaid {
		t.Errorf("unexpected body %s / prefs %+v", call.body, prefs)
	}
}

func TestDevicesWithApiKeyIsUserRequired(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusForbidden, `{"code": "ERROR_USER_REQUIRED", "message": "Só uma pessoa conectada."}`)
	_, err := client.NotificationPreferences.Get(context.Background())
	if err == nil || err.Code != "ERROR_USER_REQUIRED" || err.Status != 403 {
		t.Fatalf("unexpected error %+v", err)
	}
}

const externalInvoiceJSON = `{"id": "ext_1", "type": "nfse", "source": "external", "readOnly": true,
	"notice": null, "companyId": "co_1", "environment": "live", "direction": "issued", "status": "authorized",
	"accessKey": "23123456789012345678901234567890123456789012345678", "nfseNumber": "42",
	"issuedAt": "2026-11-10T12:00:00.000Z", "competenceDate": "2026-11-10", "amount": 1500.5,
	"providerTaxId": "12345678000195", "providerName": "Barbearia da Ana", "takerTaxId": null, "takerName": "Cliente",
	"serviceCode": "060101", "serviceDescription": "Corte", "cancelledAt": null, "importedAt": "2026-11-11T08:00:00.000Z"}`

func TestExternalInvoicesListAndGet(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": [`+externalInvoiceJSON+`], "pagination": {"limit": 10, "hasMore": true, "nextCursor": "c2"}}`)
	items, page, err := client.ExternalInvoices.List(context.Background(), &arquivixnfse.ExternalInvoiceListParams{
		CompanyID: "co_1", Direction: "issued", Year: 2026, Limit: 10, Cursor: "c1",
	})
	if err != nil || call.path != "/v1/external-invoices" {
		t.Fatalf("unexpected list %v %s", err, call.path)
	}
	for _, part := range []string{"company_id=co_1", "direction=issued", "year=2026", "limit=10", "cursor=c1"} {
		if !strings.Contains(call.query, part) {
			t.Errorf("query %q misses %s", call.query, part)
		}
	}
	if len(items) != 1 || !items[0].ReadOnly || items[0].Amount != 1500.5 || items[0].NFSENumber != "42" || !page.HasMore {
		t.Errorf("unexpected items %+v %+v", items, page)
	}

	client = single(t, &call, http.StatusOK, `{"data": `+externalInvoiceJSON+`}`)
	invoice, err := client.ExternalInvoices.Get(context.Background(), "ext_1")
	if err != nil || call.path != "/v1/external-invoices/ext_1" || invoice.Source != "external" {
		t.Fatalf("unexpected get %+v %v", invoice, err)
	}
}

func TestOverviewSourceAndMixedRecentInvoices(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"period": "30d", "source": "all", "timezone": "America/Sao_Paulo",
		"from": "2026-11-04", "to": "2026-12-03", "counts": {}, "dailyActivity": [],
		"recentInvoices": [
			{"id": "ext_1", "type": "nfse", "source": "external", "readOnly": true, "companyId": "co_1", "environment": "live",
			 "status": "authorized", "number": 42, "accessKey": "231234", "amount": "1500.50", "recipientName": "Cliente",
			 "authorizedAt": "2026-11-10T12:00:00.000Z", "createdAt": "2026-11-11T08:00:00.000Z"},
			{"id": "nfe_1", "type": "nfe", "companyId": "co_1", "environment": "test", "status": "authorized", "number": 7,
			 "accessKey": null, "amount": "99.90", "recipientName": null, "externalId": null, "authorizedAt": null,
			 "createdAt": "2026-11-09T08:00:00.000Z"}
		]}}`)
	overview, err := client.Invoices.Overview(context.Background(), arquivixnfse.OverviewPeriod30d, arquivixnfse.OverviewSourceAll)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(call.query, "source=all") || !strings.Contains(call.query, "period=30d") {
		t.Errorf("unexpected query %s", call.query)
	}
	if overview.Source != arquivixnfse.OverviewSourceAll || len(overview.RecentInvoices) != 2 {
		t.Fatalf("unexpected overview %+v", overview)
	}
	external := overview.RecentInvoices[0]
	if external.ID != "ext_1" || external.Short == nil || !external.Short.ReadOnly || *external.Short.Amount != "1500.50" {
		t.Errorf("unexpected external line %+v", external)
	}
	if nfe := overview.RecentInvoices[1]; nfe.Short == nil || nfe.Short.Type != "nfe" || nfe.ID != "nfe_1" {
		t.Errorf("unexpected nfe line %+v", nfe)
	}
}

func TestRevenueSummaryOrigem(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"origem": "externa", "limite_base": "producao", "faturado_ano": 1500.5,
		"faturado_por_origem": {"arquivix": 8000, "externa": 1500.5}}}`)
	summary, err := client.Companies.RevenueSummary(context.Background(), "co_1", &arquivixnfse.RevenueSummaryParams{Year: 2026, Origem: "externa"})
	if err != nil || !strings.Contains(call.query, "origem=externa") || !strings.Contains(call.query, "year=2026") {
		t.Fatalf("unexpected request %v %s", err, call.query)
	}
	if summary.Origem != "externa" || summary.LimiteBase != "producao" || summary.FaturadoPorOrigem.Arquivix != 8000 || summary.FaturadoPorOrigem.Externa != 1500.5 {
		t.Errorf("unexpected summary %+v", summary)
	}
}

func TestInvoiceExplainedErrorTela(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"id": "inv_1", "status": "rejected", "explainedError": {
		"codigo": "E0014", "mensagem_leiga": "Número já usado", "campo": "numeracao",
		"tela": "empresa.numeracao", "onde_corrigir": "Na página da empresa, em Numeração",
		"acao": "corrigir_campo", "reconhecido": true, "mensagem_original": null}}}`)
	invoice, err := client.Invoices.Get(context.Background(), "inv_1")
	if err != nil || invoice.ExplainedError == nil {
		t.Fatalf("unexpected %v %+v", err, invoice)
	}
	e := invoice.ExplainedError
	if e.Tela == nil || *e.Tela != "empresa.numeracao" || e.OndeCorrigir == nil || *e.OndeCorrigir != "Na página da empresa, em Numeração" {
		t.Errorf("unexpected explained error %+v", e)
	}
}

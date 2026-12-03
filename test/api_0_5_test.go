package test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

func TestCompaniesSetPixKey(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"type": "email", "key": "financeiro@example.com",
		"declaredByOwner": true, "matchesCompanyTaxId": false, "warning": "Quem paga vê o nome do titular da chave.",
		"updatedAt": "2026-12-01T12:00:00.000Z"}}`)
	declared := true
	key, err := client.Companies.SetPixKey(context.Background(), "co_1", arquivixnfse.SetPixKeyParams{
		Type: arquivixnfse.PixKeyEmail, Key: "financeiro@example.com", DeclaredByOwner: &declared,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodPut || call.path != "/v1/companies/co_1/pix-key" {
		t.Errorf("unexpected request %s %s", call.method, call.path)
	}
	if !strings.Contains(call.body, `"declaredByOwner":true`) || !strings.Contains(call.body, `"type":"email"`) {
		t.Errorf("unexpected body %s", call.body)
	}
	if key.MatchesCompanyTaxID || key.Warning == nil {
		t.Errorf("unexpected key %+v", key)
	}
}

func TestCompaniesGetPixKeyWithoutKey(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": null}`)
	key, err := client.Companies.GetPixKey(context.Background(), "co_1")
	if err != nil || key != nil {
		t.Fatalf("expected nil key, got %+v %v", key, err)
	}
}

func TestInvoicesPixAndMarkPaid(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"invoiceId": "inv_1", "copiaECola": "000201...6304ABCD", "amount": 950.5}}`)
	pix, err := client.Invoices.Pix(context.Background(), "inv_1")
	if err != nil || pix.Amount == nil || *pix.Amount != 950.5 || call.path != "/v1/invoices/inv_1/pix" {
		t.Fatalf("unexpected pix %+v %v %s", pix, err, call.path)
	}

	client = single(t, &call, http.StatusOK, `{"data": {"id": "inv_1", "paidAt": "2026-12-02T10:00:00Z", "viewedAt": null}}`)
	invoice, err := client.Invoices.MarkPaid(context.Background(), "inv_1")
	if err != nil || call.method != http.MethodPost || call.path != "/v1/invoices/inv_1/paid" {
		t.Fatalf("unexpected request %s %s %v", call.method, call.path, err)
	}
	if invoice.PaidAt == nil || *invoice.PaidAt != "2026-12-02T10:00:00Z" || invoice.ViewedAt != nil {
		t.Errorf("unexpected invoice %+v", invoice)
	}
}

func TestEmailPreferencesUpdate(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"dasMeiReminder": false}}`)
	prefs, err := client.EmailPreferences.Update(context.Background(), arquivixnfse.EmailPreferences{DasMeiReminder: false})
	if err != nil || prefs.DasMeiReminder {
		t.Fatalf("unexpected prefs %+v %v", prefs, err)
	}
	if call.method != http.MethodPut || call.path != "/v1/email-preferences" || call.body != `{"dasMeiReminder":false}` {
		t.Errorf("unexpected request %s %s %s", call.method, call.path, call.body)
	}
}

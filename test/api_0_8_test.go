package test

import (
	"context"
	"net/http"
	"testing"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

func TestIntegrationConnectionsUpdate(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"id": "k_1", "issueOnPayment": false, "credentialHints": {"access_token": "9f3a", "webhookToken": null}}}`)
	conn, err := client.IntegrationConnections.Update(context.Background(), "k_1", arquivixnfse.IntegrationConnectionUpdateParams{IssueOnPayment: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodPatch || call.path != "/v1/integrations/connections/k_1" {
		t.Errorf("unexpected request %s %s", call.method, call.path)
	}
	if call.body != `{"issueOnPayment":false}` {
		t.Errorf("unexpected body %s", call.body)
	}
	hint := conn.CredentialHints["access_token"]
	if conn.IssueOnPayment || hint == nil || *hint != "9f3a" || conn.CredentialHints["webhookToken"] != nil {
		t.Errorf("unexpected connection %+v", conn)
	}
}

func TestIntegrationConnectionsUpdateLockedInLive(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusConflict, `{"code": "ERROR_INTEGRATION_ISSUE_ON_PAYMENT_LOCKED", "message": "Em breve."}`)
	_, err := client.IntegrationConnections.Update(context.Background(), "k_1", arquivixnfse.IntegrationConnectionUpdateParams{IssueOnPayment: true})
	if err == nil || err.Code != "ERROR_INTEGRATION_ISSUE_ON_PAYMENT_LOCKED" || err.Status != 409 {
		t.Fatalf("unexpected error %+v", err)
	}
}

func TestIntegrationConnectionsCreateIssueOnPayment(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusCreated, `{"data": {"id": "k_1", "issueOnPayment": false}}`)
	off := false
	_, err := client.IntegrationConnections.Create(context.Background(), arquivixnfse.IntegrationConnectionCreateParams{
		CompanyID: "c_1", Provider: "asaas", Credentials: map[string]string{"access_token": "x"}, IssueOnPayment: &off,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.body != `{"companyId":"c_1","provider":"asaas","credentials":{"access_token":"x"},"issueOnPayment":false}` {
		t.Errorf("unexpected body %s", call.body)
	}
}

func TestIntegrationPaymentsListUnmatched(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": [{"id": "o_1", "paymentMatch": "ambiguous", "paidInvoiceId": null,
		"candidates": [{"invoiceId": "i_1", "nfseNumber": "7", "amountCents": 100000, "issuedAt": "2026-12-01T00:00:00.000Z", "paidAt": null}]}]}`)
	rows, err := client.IntegrationPayments.ListUnmatched(context.Background(), &arquivixnfse.IntegrationUnmatchedListParams{Environment: "test", Limit: 20})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodGet || call.path != "/v1/integrations/payments/unmatched" || call.query != "environment=test&limit=20" {
		t.Errorf("unexpected request %s %s %q", call.method, call.path, call.query)
	}
	if len(rows) != 1 || rows[0].PaymentMatch != "ambiguous" || rows[0].Candidates[0].InvoiceID != "i_1" || *rows[0].Candidates[0].NfseNumber != "7" {
		t.Errorf("unexpected rows %+v", rows)
	}
}

func TestIntegrationOperationsMatchPayment(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"id": "o_1", "paymentMatch": "matched", "paidInvoiceId": "i_1"}}`)
	op, err := client.IntegrationOperations.MatchPayment(context.Background(), "o_1", "i_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodPost || call.path != "/v1/integrations/operations/o_1/match" || call.body != `{"invoiceId":"i_1"}` {
		t.Errorf("unexpected request %s %s %s", call.method, call.path, call.body)
	}
	if op.PaymentMatch != "matched" || op.PaidInvoiceID != "i_1" {
		t.Errorf("unexpected operation %+v", op)
	}
}

func TestIntegrationOperationUnknownPaymentMatch(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"id": "o_1", "paymentMatch": "something_new"}}`)
	op, err := client.IntegrationOperations.MatchPayment(context.Background(), "o_1", "i_1")
	if err != nil || op.PaymentMatch != "something_new" {
		t.Fatalf("unexpected %+v %v", op, err)
	}
}

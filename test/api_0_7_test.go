package test

import (
	"context"
	"net/http"
	"testing"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

func TestInvoicesSetPaymentTerms(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"id": "inv_1", "paymentDueDate": "2026-12-20", "paymentReminder": true}}`)
	due, on := "2026-12-20", true
	invoice, err := client.Invoices.SetPaymentTerms(context.Background(), "inv_1", arquivixnfse.PaymentTermsParams{DueDate: &due, Reminder: &on})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodPut || call.path != "/v1/invoices/inv_1/payment-terms" {
		t.Errorf("unexpected request %s %s", call.method, call.path)
	}
	if call.body != `{"dueDate":"2026-12-20","reminder":true}` {
		t.Errorf("unexpected body %s", call.body)
	}
	if invoice.PaymentDueDate == nil || *invoice.PaymentDueDate != "2026-12-20" || invoice.PaymentReminder == nil || !*invoice.PaymentReminder {
		t.Errorf("unexpected invoice %+v", invoice)
	}

	client = single(t, &call, http.StatusOK, `{"data": {"id": "inv_1", "paymentDueDate": null, "paymentReminder": null}}`)
	if _, err = client.Invoices.SetPaymentTerms(context.Background(), "inv_1", arquivixnfse.PaymentTermsParams{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.body != `{"dueDate":null,"reminder":null}` {
		t.Errorf("both keys must go as null, got %s", call.body)
	}
}

func TestInvoicesSetPaymentTermsInvalidDate(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusUnprocessableEntity, `{"code": "ERROR_PAYMENT_DUE_DATE_INVALID", "message": "Vencimento inválido."}`)
	due := "2020-01-01"
	_, err := client.Invoices.SetPaymentTerms(context.Background(), "inv_1", arquivixnfse.PaymentTermsParams{DueDate: &due})
	if err == nil || err.Code != "ERROR_PAYMENT_DUE_DATE_INVALID" || err.Status != 422 {
		t.Fatalf("unexpected error %+v", err)
	}
}

func TestInvoicesListPaymentFilter(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": [], "pagination": {"nextCursor": null}}`)
	if _, _, err := client.Invoices.List(context.Background(), &arquivixnfse.InvoiceListParams{Payment: "receivable"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.query != "payment=receivable" {
		t.Errorf("unexpected query %q", call.query)
	}
}

func TestInvoicePixUnavailable(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"invoiceId": "inv_1", "copiaECola": null, "amount": null,
		"unavailable": {"code": "ISS_WITHHELD_WITHOUT_AMOUNT", "message": "ISS retido sem o valor retido."}}}`)
	pix, err := client.Invoices.Pix(context.Background(), "inv_1")
	if err != nil || pix.CopiaECola != nil || pix.Unavailable == nil || pix.Unavailable.Code != "ISS_WITHHELD_WITHOUT_AMOUNT" {
		t.Fatalf("unexpected pix %+v %v", pix, err)
	}
}

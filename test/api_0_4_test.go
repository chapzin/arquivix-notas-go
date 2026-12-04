package test

import (
	"context"
	"net/http"
	"testing"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

func TestCompaniesRevenueSummary(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {
		"company_id": "co_1", "year": 2026, "regime": "MEI",
		"faturado_ano": 70000.5, "por_mes": [1,2,3,4,5,6,7,8,9,10,11,12],
		"limite_vigente": 81000, "limite_regra": "MEI: R$ 81.000,00",
		"percentual_usado": 86.42, "projecao_ano": 76000, "faixa": "atencao",
		"top_clientes": [{"nome": "Cliente A", "total": 30000}],
		"top_servicos": [{"codigo": null, "descricao": "Site", "total": 70000.5}]
	}}`)

	summary, err := client.Companies.RevenueSummary(context.Background(), "co_1", &arquivixnfse.RevenueSummaryParams{Year: 2026})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.method != http.MethodGet || call.path != "/v1/companies/co_1/revenue-summary" || call.query != "year=2026" {
		t.Errorf("unexpected request %s %s?%s", call.method, call.path, call.query)
	}
	if summary.FaturadoAno != 70000.5 || len(summary.PorMes) != 12 || summary.Faixa == nil || *summary.Faixa != "atencao" {
		t.Errorf("unexpected summary %+v", summary)
	}
	if summary.LimiteVigente == nil || *summary.LimiteVigente != 81000 || summary.TopServicos[0].Codigo != nil {
		t.Errorf("unexpected limit or services %+v", summary)
	}
	if summary.TopClientes[0].Nome != "Cliente A" {
		t.Errorf("unexpected customers %+v", summary.TopClientes)
	}
}

func TestCompaniesRevenueSummaryWithoutYear(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {"company_id": "co_1", "year": 2026, "regime": null,
		"faturado_ano": 0, "por_mes": [0,0,0,0,0,0,0,0,0,0,0,0], "limite_vigente": null, "limite_regra": "",
		"percentual_usado": null, "projecao_ano": null, "faixa": null, "top_clientes": [], "top_servicos": []}}`)
	summary, err := client.Companies.RevenueSummary(context.Background(), "co_1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.query != "" || summary.Faixa != nil || summary.LimiteVigente != nil {
		t.Errorf("unexpected query %q or summary %+v", call.query, summary)
	}
}

func TestCompaniesRevenueSummaryMEIAboveTheLimit(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {
		"company_id": "co_1", "year": 2026, "regime": "MEI",
		"faturado_ano": 102000, "por_mes": [8500,8500,8500,8500,8500,8500,8500,8500,8500,8500,8500,8500],
		"limite_vigente": 81000, "limite_regra": "MEI: R$ 81.000,00",
		"percentual_usado": 125.93, "projecao_ano": 102000, "faixa": "passou",
		"excesso": "acima_20",
		"excesso_efeito": "Acima de 20% do limite: a empresa deixa de ser MEI desde 1º de janeiro (LC 123/2006, art. 18-A, §7º, III).",
		"aviso_ano_anterior": "Em 2025 o faturamento passou do limite do MEI: a empresa pode não ser mais MEI em 2026.",
		"proximo_das": {"vencimento": "2026-12-21", "competencia": "2026-11", "adiado_por": "domingo"},
		"top_clientes": [], "top_servicos": []
	}}`)
	summary, err := client.Companies.RevenueSummary(context.Background(), "co_1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Excesso == nil || *summary.Excesso != "acima_20" {
		t.Errorf("unexpected excesso %v", summary.Excesso)
	}
	if summary.ExcessoEfeito == nil || *summary.ExcessoEfeito == "" || summary.AvisoAnoAnterior == nil || *summary.AvisoAnoAnterior == "" {
		t.Errorf("expected the texts of the excess, got %+v", summary)
	}
	das := summary.ProximoDas
	if das == nil || das.Vencimento != "2026-12-21" || das.Competencia != "2026-11" || das.AdiadoPor == nil || *das.AdiadoPor != "domingo" {
		t.Errorf("unexpected proximo_das %+v", das)
	}
}

func TestCompaniesRevenueSummaryOutsideTheMEI(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {
		"company_id": "co_1", "year": 2026, "regime": "Simples Nacional",
		"faturado_ano": 64800, "por_mes": [5400,5400,5400,5400,5400,5400,5400,5400,5400,5400,5400,5400],
		"limite_vigente": 4800000, "limite_regra": "Simples Nacional: R$ 4.800.000,00",
		"percentual_usado": 1.35, "projecao_ano": 64800, "faixa": "ok",
		"excesso": null, "excesso_efeito": null, "aviso_ano_anterior": null, "proximo_das": null,
		"top_clientes": [], "top_servicos": []
	}}`)
	summary, err := client.Companies.RevenueSummary(context.Background(), "co_1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Excesso != nil || summary.ExcessoEfeito != nil || summary.AvisoAnoAnterior != nil {
		t.Errorf("expected no excess outside the MEI, got %+v", summary)
	}
	if summary.ProximoDas != nil {
		t.Errorf("expected no proximo_das outside the MEI, got %+v", summary.ProximoDas)
	}
}

func TestServiceCodesSuggestPreview(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": {
		"candidatos": [{"cTribNac": "010701", "item_lc116": "1.07", "descricao": "Suporte técnico",
			"motivo": "profissão conhecida", "confianca": "alta"}],
		"aviso_mei": {"ocupacao": "Desenvolvedor", "mensagem": "Não consta", "fonte": "Resolução CGSN 140/2018"}
	}}`)
	got, err := client.ServiceCodes.Suggest(context.Background(), "criação de sites", &arquivixnfse.ServiceCodeSuggestParams{CompanyID: "co_1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.path != "/v1/service-codes/suggest" || call.query != "company_id=co_1&q=cria%C3%A7%C3%A3o+de+sites" {
		t.Errorf("unexpected request %s?%s", call.path, call.query)
	}
	if len(got.Candidatos) != 1 || got.Candidatos[0].CTribNac != "010701" || got.AvisoMEI == nil {
		t.Errorf("unexpected suggestion %+v", got)
	}
}

func TestServiceCodesSuggestNotFoundUntilTheRouteShips(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusNotFound, `{"error": {"code": "NOT_FOUND", "message": "Not found"}}`)
	_, err := client.ServiceCodes.Suggest(context.Background(), "site", nil)
	if requireError(t, err).Status != http.StatusNotFound {
		t.Errorf("expected 404, got %d", err.Status)
	}
}

func TestNfeHelpersSendTheType(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": [{"companyId": "co_1", "series": 1, "start": 10, "end": 12}]}`)
	gaps, err := client.Invoices.NumberGaps(context.Background(), arquivixnfse.NfeNumberingParams{Type: arquivixnfse.NfeTypeNFe, CompanyID: "co_1"})
	if err != nil || len(gaps) != 1 || gaps[0].End != 12 {
		t.Fatalf("unexpected gaps %+v (%v)", gaps, err)
	}
	if call.query != "companyId=co_1&type=nfe" {
		t.Errorf("unexpected query %q", call.query)
	}
}

func TestDeliveriesFilterByDocument(t *testing.T) {
	var call capture
	client := single(t, &call, http.StatusOK, `{"data": [], "pagination": {"hasMore": false, "nextCursor": null}}`)
	_, _, err := client.Webhooks.Deliveries.List(context.Background(), &arquivixnfse.DeliveryListParams{
		DocumentID: "doc_1", EventType: "cte.document.authorized", Status: "failed",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if call.query != "document_id=doc_1&event_type=cte.document.authorized&status=failed" {
		t.Errorf("unexpected query %q", call.query)
	}
}

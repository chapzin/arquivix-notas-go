# arquivix-notas-go

**SDK em Go (1.22+, sem dependências) para a API do [Arquivix Notas](https://notas.arquivix.com).** Cadastre empresas, calcule impostos, emita notas, acompanhe por webhook e baixe PDF e XML. English: [README.md](README.md).

Situação: a NFS-e está em produção. NF-e, NFC-e e CT-e funcionam por enquanto só em homologação (teste); a produção vem em breve. Regimes: MEI e Simples Nacional.

Contrato: OpenAPI 0.4.0, 129 operações, cópia em [`spec/openapi.json`](spec/openapi.json). Toda operação tem método, e o teste de cobertura confere. A lista completa de recursos e métodos está no [README.md](README.md).

## Instalação

```bash
go get github.com/chapzin/arquivix-notas-go
```

## Primeiros passos

Comece com uma chave `arquivix_test_...`: as notas emitidas com ela não têm valor fiscal.

```go
client := arquivixnfse.NewClient(arquivixnfse.Options{}) // lê ARQUIVIX_API_KEY

companies, _, err := client.Companies.List(ctx, &arquivixnfse.ListParams{Limit: 10})
if err != nil {
	log.Fatalf("%s (HTTP %d, request %s)", err.Code, err.Status, err.RequestID)
}
```

## Faturamento do ano e limite do MEI

```go
resumo, err := client.Companies.RevenueSummary(ctx, empresaID, &arquivixnfse.RevenueSummaryParams{Year: 2026})
// resumo.FaturadoAno, resumo.LimiteVigente, resumo.PercentualUsado,
// resumo.Faixa, resumo.PorMes (12 meses)
```

Soma as NFS-e autorizadas do ano pela data de competência e compara com o limite do regime. Sem o ano, usa o ano corrente. `faixa` vale `ok`, `atencao` (a partir de 80% do limite), `passou` ou nulo quando não há limite.

## NF-e, NFC-e e CT-e (homologação)

```go
client.Companies.GetNfeSettings(ctx, empresaID, &arquivixnfse.NfeSettingsParams{Check: "sefaz"})
validacao, err := client.Invoices.Validate(ctx, corpoNfe, nil) // simulação, nada é emitido
aceita, err := client.Invoices.CreateNfe(ctx, corpoNfe, "pedido-1")
pronto, err := client.Cte.Readiness(ctx, empresaID)
```

Uma chave de produção recebe `NFE_PRODUCTION_DISABLED` enquanto a produção não for liberada.

## Sugestão de código de serviço (prévia)

`ServiceCodes.Suggest` segue a rota `GET /service-codes/suggest`, que ainda não está no contrato publicado; até entrar, a API pode responder `404`.

```go
dados, err := client.ServiceCodes.Suggest(ctx, "criação de sites", &arquivixnfse.ServiceCodeSuggestParams{CompanyID: empresaID})
// dados.Candidatos[0].CTribNac, .Descricao, .Confianca; dados.AvisoMEI para empresa MEI
```

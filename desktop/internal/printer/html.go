package printer

import (
	"bytes"
	"fmt"
	"html/template"
)

const htmlReceiptTemplate = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8" />
  <title>Comanda #{{.OrderNumber}}</title>
  <style>
    @page {
      size: 80mm auto;
      margin: 4mm;
    }
    * {
      box-sizing: border-box;
    }
    body {
      width: 72mm;
      margin: 0 auto;
      padding: 4mm 2mm;
      font-family: "Courier New", Courier, monospace;
      font-size: 12px;
      line-height: 1.35;
      color: #111111;
      background: #ffffff;
    }
    .center { text-align: center; }
    .bold { font-weight: 700; }
    .store-name { font-size: 15px; font-weight: 700; margin-bottom: 2px; }
    .order-num { font-size: 18px; font-weight: 700; margin: 4px 0; }
    .sep { border-top: 1px dashed #333333; margin: 8px 0; }
    .row { display: flex; justify-content: space-between; gap: 8px; }
    .item { margin-bottom: 6px; }
    .item-notes { font-size: 11px; padding-left: 10px; font-style: italic; }
    .total-row { font-size: 14px; font-weight: 700; margin-top: 4px; }
    .highlight { border: 1px solid #111111; padding: 4px 6px; margin: 6px 0; font-weight: 700; }
  </style>
</head>
<body>
  <div class="center">
    <div class="store-name">{{.StoreName}}</div>
    <div class="order-num">PEDIDO #{{.OrderNumber}}</div>
    <div>{{.TypeLabel}} • {{.OriginLabel}}</div>
    <div>{{.CreatedAtFormatted}}</div>
  </div>

  <div class="sep"></div>

  <div>
    <div><span class="bold">Cliente:</span> {{.CustomerName}}</div>
    {{if .CustomerPhone}}<div><span class="bold">Telefone:</span> {{.CustomerPhone}}</div>{{end}}
    {{if .DeliveryAddressLine}}<div><span class="bold">Entrega:</span> {{.DeliveryAddressLine}}</div>{{end}}
    {{if .DeliveryReference}}<div><span class="bold">Referência:</span> {{.DeliveryReference}}</div>{{end}}
    {{if .ScheduledFormatted}}<div class="highlight">AGENDADO: {{.ScheduledFormatted}}</div>{{end}}
  </div>

  <div class="sep"></div>

  <div>
    {{range .Items}}
    <div class="item">
      <div class="row">
        <span>{{.Quantity}}x {{.ProductName}} ({{.VariantName}})</span>
        <span>{{formatBRL .LineTotalCents}}</span>
      </div>
      {{if .Notes}}<div class="item-notes">Obs: {{.Notes}}</div>{{end}}
    </div>
    {{end}}
  </div>

  <div class="sep"></div>

  <div class="row"><span>Subtotal</span><span>{{formatBRL .SubtotalCents}}</span></div>
  {{if gt .DeliveryFeeCents 0}}<div class="row"><span>Taxa de entrega</span><span>{{formatBRL .DeliveryFeeCents}}</span></div>{{end}}
  {{if gt .DiscountCents 0}}<div class="row"><span>Desconto</span><span>-{{formatBRL .DiscountCents}}</span></div>{{end}}
  <div class="row total-row"><span>TOTAL</span><span>{{formatBRL .TotalCents}}</span></div>

  <div class="sep"></div>

  <div>
    <div><span class="bold">Pagamento:</span> {{.PaymentMethodLabel}} ({{.PaymentStatusLabel}})</div>
    {{if .ChangeForCents}}
    <div class="row"><span>Troco para</span><span>{{formatBRLPtr .ChangeForCents}}</span></div>
    <div class="row bold"><span>Troco a levar</span><span>{{formatBRL .ChangeDueCents}}</span></div>
    {{end}}
  </div>

  {{if .Notes}}
  <div class="sep"></div>
  <div class="highlight">Obs. do pedido: {{.Notes}}</div>
  {{end}}
</body>
</html>
`

var parsedReceiptTmpl = template.Must(
	template.New("receipt80mm").Funcs(template.FuncMap{
		"formatBRL": FormatBRL,
		"formatBRLPtr": func(v *int64) string {
			if v == nil {
				return FormatBRL(0)
			}
			return FormatBRL(*v)
		},
	}).Parse(htmlReceiptTemplate),
)

// RenderHTML renderiza uma comanda HTML de 80mm pronta para impressão, com auto-escaping contra XSS.
func RenderHTML(receipt ReceiptData) (string, error) {
	var buf bytes.Buffer
	if err := parsedReceiptTmpl.Execute(&buf, receipt); err != nil {
		return "", fmt.Errorf("render receipt html: %w", err)
	}
	return buf.String(), nil
}

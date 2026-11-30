package printer

import (
	"fmt"
	"strings"
	"time"

	"github.com/joao-accioly/artisan-store/desktop/internal/apiclient"
)

// ReceiptItem representa uma linha formatada na comanda de 80mm.
type ReceiptItem struct {
	Quantity       int
	ProductName    string
	VariantName    string
	UnitPriceCents int64
	LineTotalCents int64
	Notes          string
}

// ReceiptData contém os dados completos de um pedido prontos para impressão 80mm (ESC/POS ou HTML).
type ReceiptData struct {
	StoreName           string
	OrderNumber         int64
	CreatedAtFormatted  string
	OriginLabel         string
	TypeLabel           string
	StatusLabel         string
	CustomerName        string
	CustomerPhone       string
	DeliveryAddressLine string
	DeliveryReference   string
	ScheduledFormatted  string
	Items               []ReceiptItem
	SubtotalCents       int64
	DeliveryFeeCents    int64
	DiscountCents       int64
	TotalCents          int64
	PaymentMethodLabel  string
	PaymentStatusLabel  string
	ChangeForCents      *int64
	ChangeDueCents      int64
	Notes               string
}

var saoPauloLoc = loadSaoPauloLocation()

func loadSaoPauloLocation() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*60*60)
	}
	return loc
}

// BuildTestReceiptData gera uma comanda fictícia de teste 80mm para validar a impressora térmica.
func BuildTestReceiptData(storeName string) ReceiptData {
	name := strings.TrimSpace(storeName)
	if name == "" {
		name = "Artisan Store"
	}
	return ReceiptData{
		StoreName:          name,
		OrderNumber:        0,
		CreatedAtFormatted: FormatDateTimeBR(time.Now()),
		OriginLabel:        "Teste Local",
		TypeLabel:          "Impressão Teste",
		StatusLabel:        "OK",
		CustomerName:       "Teste de Impressora 80mm",
		Items: []ReceiptItem{
			{
				Quantity:       1,
				ProductName:    "Brigadeiro Belga",
				VariantName:    "Caixa c/ 6",
				UnitPriceCents: 2990,
				LineTotalCents: 2990,
				Notes:          "Acentos: áéíóú ç ãõ",
			},
		},
		SubtotalCents:      2990,
		TotalCents:         2990,
		PaymentMethodLabel: "Teste ESC/POS",
		PaymentStatusLabel: "OK",
		Notes:              "Comanda de teste emitida pelo aplicativo desktop.",
	}
}

// BuildReceiptData converte um apiclient.OrderResponse em ReceiptData com horários em America/Sao_Paulo.
func BuildReceiptData(order *apiclient.OrderResponse, storeName string) ReceiptData {
	name := strings.TrimSpace(storeName)
	if name == "" {
		name = "Artisan Store"
	}
	if order == nil {
		return ReceiptData{StoreName: name}
	}

	items := make([]ReceiptItem, 0, len(order.Items))
	for _, it := range order.Items {
		items = append(items, ReceiptItem{
			Quantity:       it.Quantity,
			ProductName:    it.ProductName,
			VariantName:    it.VariantName,
			UnitPriceCents: it.PriceCents,
			LineTotalCents: it.LineTotalCents,
			Notes:          strings.TrimSpace(it.Notes),
		})
	}

	var addrLine, addrRef string
	if order.DeliveryAddress != nil {
		parts := []string{
			fmt.Sprintf("%s, %s", strings.TrimSpace(order.DeliveryAddress.Street), strings.TrimSpace(order.DeliveryAddress.Number)),
		}
		if order.DeliveryAddress.Complement != nil && strings.TrimSpace(*order.DeliveryAddress.Complement) != "" {
			parts = append(parts, strings.TrimSpace(*order.DeliveryAddress.Complement))
		}
		parts = append(parts,
			strings.TrimSpace(order.DeliveryAddress.Neighborhood),
			fmt.Sprintf("%s/%s - CEP %s", strings.TrimSpace(order.DeliveryAddress.City), strings.TrimSpace(order.DeliveryAddress.State), strings.TrimSpace(order.DeliveryAddress.ZipCode)),
		)
		addrLine = strings.Join(parts, " | ")
		if order.DeliveryAddress.Reference != nil {
			addrRef = strings.TrimSpace(*order.DeliveryAddress.Reference)
		}
	}

	var scheduledFormatted string
	if order.ScheduledFor != nil {
		scheduledFormatted = FormatDateTimeBR(*order.ScheduledFor)
	}

	var changeFor *int64
	var changeDue int64
	if order.ChangeForCents != nil {
		val := *order.ChangeForCents
		changeFor = &val
		if val > order.TotalCents {
			changeDue = val - order.TotalCents
		}
	}

	return ReceiptData{
		StoreName:           name,
		OrderNumber:         order.OrderNumber,
		CreatedAtFormatted:  FormatDateTimeBR(order.CreatedAt),
		OriginLabel:         originLabel(string(order.Origin)),
		TypeLabel:           typeLabel(string(order.Type)),
		StatusLabel:         statusLabel(string(order.Status)),
		CustomerName:        strings.TrimSpace(order.CustomerName),
		CustomerPhone:       strings.TrimSpace(order.CustomerPhone),
		DeliveryAddressLine: addrLine,
		DeliveryReference:   addrRef,
		ScheduledFormatted:  scheduledFormatted,
		Items:               items,
		SubtotalCents:       order.SubtotalCents,
		DeliveryFeeCents:    order.DeliveryFeeCents,
		DiscountCents:       order.DiscountCents,
		TotalCents:          order.TotalCents,
		PaymentMethodLabel:  paymentMethodLabel(string(order.PaymentMethod)),
		PaymentStatusLabel:  paymentStatusLabel(string(order.PaymentStatus)),
		ChangeForCents:      changeFor,
		ChangeDueCents:      changeDue,
		Notes:               strings.TrimSpace(order.Notes),
	}
}

// FormatDateTimeBR formata um timestamp UTC no fuso horário America/Sao_Paulo.
func FormatDateTimeBR(t time.Time) string {
	return t.In(saoPauloLoc).Format("02/01/2006 15:04")
}

// FormatBRL formata um valor inteiro em centavos para moeda brasileira (ex.: "R$ 29,90") sem usar float.
func FormatBRL(cents int64) string {
	negative := cents < 0
	abs := cents
	if negative {
		abs = -abs
	}

	reais := abs / 100
	centavos := abs % 100

	reaisStr := fmt.Sprintf("%d", reais)
	var grouped strings.Builder
	for i, ch := range reaisStr {
		if i > 0 && (len(reaisStr)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(ch)
	}

	formatted := fmt.Sprintf("R$ %s,%02d", grouped.String(), centavos)
	if negative {
		return "-" + formatted
	}
	return formatted
}

func originLabel(origin string) string {
	switch origin {
	case "web":
		return "Loja Online"
	case "balcao":
		return "Balcão"
	case "telefone":
		return "Telefone"
	case "whatsapp":
		return "WhatsApp"
	default:
		return origin
	}
}

func typeLabel(t string) string {
	switch t {
	case "entrega":
		return "Entrega"
	case "retirada":
		return "Retirada"
	default:
		return t
	}
}

func statusLabel(s string) string {
	switch s {
	case "novo":
		return "Novo"
	case "confirmado":
		return "Confirmado"
	case "em_preparo":
		return "Em Preparo"
	case "pronto":
		return "Pronto"
	case "saiu_para_entrega":
		return "Saiu p/ Entrega"
	case "entregue":
		return "Entregue"
	case "retirado":
		return "Retirado"
	case "cancelado":
		return "Cancelado"
	default:
		return s
	}
}

func paymentMethodLabel(m string) string {
	switch m {
	case "pix_online":
		return "Pix Online"
	case "cartao_entrega":
		return "Cartão na Entrega"
	case "dinheiro_entrega":
		return "Dinheiro na Entrega"
	case "pagamento_retirada":
		return "Pagamento na Retirada"
	default:
		return m
	}
}

func paymentStatusLabel(s string) string {
	switch s {
	case "pendente":
		return "Pendente"
	case "pago":
		return "Pago"
	case "reembolsado":
		return "Reembolsado"
	case "expirado":
		return "Expirado"
	default:
		return s
	}
}

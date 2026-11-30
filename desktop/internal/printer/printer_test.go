package printer

import (
	"bytes"
	"context"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/desktop/internal/apiclient"
)

func sampleOrder() *apiclient.OrderResponse {
	complement := "Apto 42"
	reference := "Portão azul"
	changeFor := int64(10000) // R$ 100,00
	createdAt := time.Date(2026, 11, 29, 18, 30, 0, 0, time.UTC)
	scheduledFor := time.Date(2026, 11, 30, 14, 0, 0, 0, time.UTC)

	return &apiclient.OrderResponse{
		Id:               uuid.New(),
		OrderNumber:      1042,
		PublicToken:      "tok_abc",
		Origin:           "balcao",
		Type:             "entrega",
		Status:           "confirmado",
		PaymentMethod:    "dinheiro_entrega",
		PaymentStatus:    "pendente",
		SubtotalCents:    7000,
		DeliveryFeeCents: 1200,
		DiscountCents:    500,
		TotalCents:       7700,
		ChangeForCents:   &changeFor,
		CustomerName:     "João Conceição",
		CustomerPhone:    "11999998888",
		DeliveryAddress: &apiclient.OrderDeliveryAddress{
			Street:       "Rua São Bento",
			Number:       "123",
			Complement:   &complement,
			Neighborhood: "Centro",
			City:         "São Paulo",
			State:        "SP",
			ZipCode:      "01001-000",
			Reference:    &reference,
		},
		Notes:        "Campainha não funciona, ligar ao chegar.",
		ScheduledFor: &scheduledFor,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
		Items: []apiclient.OrderItemResponse{
			{
				Id:             uuid.New(),
				ProductId:      uuid.New(),
				ProductName:    "Bolo de Cenoura c/ Brigadeiro",
				VariantName:    "Inteiro 20cm",
				ServiceType:    "pronta_entrega",
				PriceCents:     5500,
				Quantity:       1,
				LineTotalCents: 5500,
				Notes:          "Escrever Parabéns",
			},
			{
				Id:             uuid.New(),
				ProductId:      uuid.New(),
				ProductName:    "Caixa Brigadeiros",
				VariantName:    "6 unidades",
				ServiceType:    "pronta_entrega",
				PriceCents:     750,
				Quantity:       2,
				LineTotalCents: 1500,
			},
		},
	}
}

func TestFormatBRLAndSaoPauloTime(t *testing.T) {
	cases := []struct {
		cents int64
		want  string
	}{
		{0, "R$ 0,00"},
		{5, "R$ 0,05"},
		{2990, "R$ 29,90"},
		{123456, "R$ 1.234,56"},
		{10000000, "R$ 100.000,00"},
		{-450, "-R$ 4,50"},
	}
	for _, tc := range cases {
		if got := FormatBRL(tc.cents); got != tc.want {
			t.Errorf("FormatBRL(%d) = %q, want %q", tc.cents, got, tc.want)
		}
	}

	// 18:30 UTC on 2026-11-29 is 15:30 in America/Sao_Paulo (-03:00).
	utcTime := time.Date(2026, 11, 29, 18, 30, 0, 0, time.UTC)
	if got := FormatDateTimeBR(utcTime); got != "29/11/2026 15:30" {
		t.Fatalf("FormatDateTimeBR() = %q, want %q", got, "29/11/2026 15:30")
	}
}

func TestBuildReceiptData_ChangeMathAndNilOrder(t *testing.T) {
	empty := BuildReceiptData(nil, "  ")
	if empty.StoreName != "Artisan Store" {
		t.Fatalf("expected default store name, got %q", empty.StoreName)
	}

	receipt := BuildReceiptData(sampleOrder(), "Doce Atelier")
	if receipt.StoreName != "Doce Atelier" {
		t.Fatalf("got StoreName %q", receipt.StoreName)
	}
	if receipt.ChangeDueCents != 2300 {
		t.Fatalf("got ChangeDueCents %d, want 2300 (10000 - 7700)", receipt.ChangeDueCents)
	}
	if receipt.OriginLabel != "Balcão" || receipt.TypeLabel != "Entrega" {
		t.Fatalf("unexpected labels: origin=%q type=%q", receipt.OriginLabel, receipt.TypeLabel)
	}
	if !strings.Contains(receipt.DeliveryAddressLine, "Rua São Bento, 123 | Apto 42 | Centro | São Paulo/SP - CEP 01001-000") {
		t.Fatalf("unexpected DeliveryAddressLine: %q", receipt.DeliveryAddressLine)
	}

	// ChangeFor <= TotalCents must yield 0 change due (never negative).
	orderExact := sampleOrder()
	exact := int64(7700)
	orderExact.ChangeForCents = &exact
	receiptExact := BuildReceiptData(orderExact, "Doce Atelier")
	if receiptExact.ChangeDueCents != 0 {
		t.Fatalf("expected 0 ChangeDueCents when ChangeFor == Total, got %d", receiptExact.ChangeDueCents)
	}
}

func TestBuildESCPOS_CommandsFoldingAndTotals(t *testing.T) {
	receipt := BuildReceiptData(sampleOrder(), "Doceria São José")
	raw := BuildESCPOS(receipt)

	if !bytes.HasPrefix(raw, CmdInit) {
		t.Fatal("expected ESC/POS payload to start with CmdInit (ESC @)")
	}
	if !bytes.Contains(raw, CmdBoldOn) || !bytes.Contains(raw, CmdDoubleSizeOn) {
		t.Fatal("expected bold and double-size ESC/POS commands")
	}
	if !bytes.HasSuffix(raw, CmdFeedAndCut) {
		t.Fatal("expected ESC/POS payload to end with CmdFeedAndCut")
	}

	text := string(raw)
	for _, want := range []string{
		"Doceria Sao Jose",
		"PEDIDO #1042",
		"Cliente: Joao Conceicao",
		"Entrega | Balcao",
		"1x Bolo de Cenoura c/ Brigadeiro",
		"R$ 55,00",
		"Taxa de entrega",
		"R$ 12,00",
		"Desconto",
		"-R$ 5,00",
		"TOTAL",
		"R$ 77,00",
		"Troco para",
		"R$ 100,00",
		"Troco a levar",
		"R$ 23,00",
		"AGENDADO PARA: 30/11/2026 11:00",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("expected ESC/POS output to contain %q\nOutput:\n%s", want, text)
		}
	}

	// Non-ASCII bytes must only come from ESC/POS control sequences, never accented runes.
	if strings.ContainsAny(text, "ãõáéíóúçÃÕÁÉÍÓÚÇ") {
		t.Fatal("expected all Portuguese accents to be folded to ASCII")
	}
}

func TestSendTCP_DeliversPayloadToLocalListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen error: %v", err)
	}
	defer ln.Close()

	received := make(chan []byte, 1)
	go func() {
		conn, acceptErr := ln.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		data, _ := io.ReadAll(conn)
		received <- data
	}()

	host, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("SplitHostPort error: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("Atoi port error: %v", err)
	}

	payload := BuildESCPOS(BuildReceiptData(sampleOrder(), "Artisan Store"))
	if err := SendTCP(context.Background(), host, port, payload); err != nil {
		t.Fatalf("SendTCP() error: %v", err)
	}

	select {
	case got := <-received:
		if !bytes.Equal(got, payload) {
			t.Fatalf("received %d bytes, want %d identical bytes", len(got), len(payload))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for TCP printer payload")
	}

	if err := SendTCP(context.Background(), "", 9100, payload); err == nil {
		t.Fatal("expected error for empty host")
	}
	if err := SendTCP(context.Background(), host, 0, payload); err == nil {
		t.Fatal("expected error for invalid port")
	}
	if err := SendTCP(context.Background(), host, port, nil); err == nil {
		t.Fatal("expected error for empty payload")
	}
}

func TestRenderHTML_EscapesMaliciousXSSPayloads(t *testing.T) {
	order := sampleOrder()
	malicious := `<script>alert('xss')</script><img src=x onerror="fetch('evil')">`
	order.CustomerName = malicious
	order.Notes = `<b>Nota</b> ` + malicious
	order.Items[0].Notes = malicious
	ref := malicious
	order.DeliveryAddress.Reference = &ref

	html, err := RenderHTML(BuildReceiptData(order, `Store <script>evil()</script>`))
	if err != nil {
		t.Fatalf("RenderHTML() error: %v", err)
	}

	if strings.Contains(html, "<script>") || strings.Contains(html, "<img src=x") {
		t.Fatalf("HTML receipt must auto-escape dangerous tags; got:\n%s", html)
	}
	if !strings.Contains(html, "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;") {
		t.Fatalf("expected escaped script payload in HTML receipt")
	}
	if !strings.Contains(html, "size: 80mm auto;") || !strings.Contains(html, "PEDIDO #1042") {
		t.Fatal("expected 80mm @page styling and order header in HTML receipt")
	}
}

func TestBuildTestReceiptData_FormatsESCPOSAndHTML(t *testing.T) {
	blank := BuildTestReceiptData("   ")
	if blank.StoreName != "Artisan Store" {
		t.Fatalf("expected default store name Artisan Store, got %q", blank.StoreName)
	}

	receipt := BuildTestReceiptData("Doceria São José")
	if receipt.StoreName != "Doceria São José" {
		t.Fatalf("got StoreName %q", receipt.StoreName)
	}
	if receipt.TotalCents != 2990 || len(receipt.Items) != 1 {
		t.Fatalf("unexpected test receipt totals/items: %+v", receipt)
	}

	escpos := BuildESCPOS(receipt)
	if !bytes.HasPrefix(escpos, CmdInit) || !bytes.HasSuffix(escpos, CmdFeedAndCut) {
		t.Fatal("expected valid ESC/POS prefix and cut suffix for test receipt")
	}
	if !strings.Contains(string(escpos), "Doceria Sao Jose") || !strings.Contains(string(escpos), "Brigadeiro Belga") {
		t.Fatalf("expected folded store and item names in test ESC/POS receipt")
	}

	html, err := RenderHTML(receipt)
	if err != nil {
		t.Fatalf("RenderHTML(test) error: %v", err)
	}
	if !strings.Contains(html, "Teste de Impressora 80mm") {
		t.Fatalf("expected test customer banner in HTML receipt")
	}
}

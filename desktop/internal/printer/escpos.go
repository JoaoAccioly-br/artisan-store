package printer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	escposColumns = 48
	tcpTimeout    = 5 * time.Second
)

// Sequências de controle ESC/POS padrão 80mm.
var (
	CmdInit         = []byte{0x1B, 0x40}
	CmdAlignLeft    = []byte{0x1B, 0x61, 0x00}
	CmdAlignCenter  = []byte{0x1B, 0x61, 0x01}
	CmdBoldOn       = []byte{0x1B, 0x45, 0x01}
	CmdBoldOff      = []byte{0x1B, 0x45, 0x00}
	CmdDoubleSizeOn = []byte{0x1D, 0x21, 0x11}
	CmdNormalSize   = []byte{0x1D, 0x21, 0x00}
	CmdFeedAndCut   = []byte{0x1B, 0x64, 0x04, 0x1D, 0x56, 0x42, 0x00}
)

// BuildESCPOS gera o fluxo de bytes ESC/POS para impressoras térmicas 80mm.
func BuildESCPOS(receipt ReceiptData) []byte {
	var buf bytes.Buffer
	sep := strings.Repeat("-", escposColumns)

	buf.Write(CmdInit)
	buf.Write(CmdAlignCenter)
	buf.Write(CmdBoldOn)
	buf.Write(CmdDoubleSizeOn)
	writeLine(&buf, receipt.StoreName)
	buf.Write(CmdNormalSize)
	writeLine(&buf, fmt.Sprintf("PEDIDO #%d", receipt.OrderNumber))
	buf.Write(CmdBoldOff)
	writeLine(&buf, fmt.Sprintf("%s | %s", receipt.TypeLabel, receipt.OriginLabel))
	writeLine(&buf, receipt.CreatedAtFormatted)
	buf.Write(CmdAlignLeft)
	writeLine(&buf, sep)

	writeLine(&buf, fmt.Sprintf("Cliente: %s", receipt.CustomerName))
	if receipt.CustomerPhone != "" {
		writeLine(&buf, fmt.Sprintf("Telefone: %s", receipt.CustomerPhone))
	}
	if receipt.DeliveryAddressLine != "" {
		writeWrapped(&buf, fmt.Sprintf("Entrega: %s", receipt.DeliveryAddressLine), escposColumns)
	}
	if receipt.DeliveryReference != "" {
		writeWrapped(&buf, fmt.Sprintf("Ref: %s", receipt.DeliveryReference), escposColumns)
	}
	if receipt.ScheduledFormatted != "" {
		buf.Write(CmdBoldOn)
		writeLine(&buf, fmt.Sprintf("AGENDADO PARA: %s", receipt.ScheduledFormatted))
		buf.Write(CmdBoldOff)
	}
	writeLine(&buf, sep)

	for _, item := range receipt.Items {
		title := fmt.Sprintf("%dx %s (%s)", item.Quantity, item.ProductName, item.VariantName)
		price := FormatBRL(item.LineTotalCents)
		writeColumns(&buf, title, price, escposColumns)
		if item.Notes != "" {
			writeWrapped(&buf, "   Obs: "+item.Notes, escposColumns)
		}
	}

	writeLine(&buf, sep)
	writeColumns(&buf, "Subtotal", FormatBRL(receipt.SubtotalCents), escposColumns)
	if receipt.DeliveryFeeCents > 0 {
		writeColumns(&buf, "Taxa de entrega", FormatBRL(receipt.DeliveryFeeCents), escposColumns)
	}
	if receipt.DiscountCents > 0 {
		writeColumns(&buf, "Desconto", "-"+FormatBRL(receipt.DiscountCents), escposColumns)
	}
	buf.Write(CmdBoldOn)
	writeColumns(&buf, "TOTAL", FormatBRL(receipt.TotalCents), escposColumns)
	buf.Write(CmdBoldOff)
	writeLine(&buf, sep)

	writeLine(&buf, fmt.Sprintf("Pagamento: %s (%s)", receipt.PaymentMethodLabel, receipt.PaymentStatusLabel))
	if receipt.ChangeForCents != nil {
		writeColumns(&buf, "Troco para", FormatBRL(*receipt.ChangeForCents), escposColumns)
		buf.Write(CmdBoldOn)
		writeColumns(&buf, "Troco a levar", FormatBRL(receipt.ChangeDueCents), escposColumns)
		buf.Write(CmdBoldOff)
	}

	if receipt.Notes != "" {
		writeLine(&buf, sep)
		buf.Write(CmdBoldOn)
		writeLine(&buf, "OBSERVACOES DO PEDIDO:")
		buf.Write(CmdBoldOff)
		writeWrapped(&buf, receipt.Notes, escposColumns)
	}

	buf.Write(CmdFeedAndCut)
	return buf.Bytes()
}

// SendTCP envia o payload ESC/POS bruto para uma impressora térmica na rede local (ex.: host:9100).
func SendTCP(ctx context.Context, host string, port int, payload []byte) error {
	cleanHost := strings.TrimSpace(host)
	if cleanHost == "" {
		return errors.New("printer host cannot be empty")
	}
	if port <= 0 || port > 65535 {
		return errors.New("printer port must be between 1 and 65535")
	}
	if len(payload) == 0 {
		return errors.New("printer payload cannot be empty")
	}

	dialCtx := ctx
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		dialCtx, cancel = context.WithTimeout(ctx, tcpTimeout)
		defer cancel()
	}

	addr := net.JoinHostPort(cleanHost, strconv.Itoa(port))
	dialer := net.Dialer{Timeout: tcpTimeout}
	conn, err := dialer.DialContext(dialCtx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("connect printer %s: %w", addr, err)
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			return
		}
	}()

	if deadline, ok := dialCtx.Deadline(); ok {
		if dlErr := conn.SetWriteDeadline(deadline); dlErr != nil {
			return fmt.Errorf("set printer write deadline: %w", dlErr)
		}
	}

	for written := 0; written < len(payload); {
		n, writeErr := conn.Write(payload[written:])
		if writeErr != nil {
			return fmt.Errorf("write printer payload: %w", writeErr)
		}
		written += n
	}

	return nil
}

// FoldPortuguese remove acentos e normaliza caracteres portugueses para ASCII limpo em ESC/POS.
func FoldPortuguese(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

	folded, _, err := transform.String(t, s)
	if err != nil {
		folded = s
	}

	var out strings.Builder
	out.Grow(len(folded))
	for _, r := range folded {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			out.WriteRune(' ')
		case r >= 32 && r <= 126:
			out.WriteRune(r)
		default:
			out.WriteRune(' ')
		}
	}
	return out.String()
}

func writeLine(buf *bytes.Buffer, text string) {
	buf.WriteString(FoldPortuguese(text))
	buf.WriteByte('\n')
}

func writeColumns(buf *bytes.Buffer, left, right string, width int) {
	cleanLeft := FoldPortuguese(left)
	cleanRight := FoldPortuguese(right)

	if len(cleanLeft)+len(cleanRight)+1 > width {
		maxLeft := width - len(cleanRight) - 1
		if maxLeft > 0 && len(cleanLeft) > maxLeft {
			cleanLeft = cleanLeft[:maxLeft]
		}
	}

	spaces := width - len(cleanLeft) - len(cleanRight)
	if spaces < 1 {
		spaces = 1
	}

	buf.WriteString(cleanLeft)
	buf.WriteString(strings.Repeat(" ", spaces))
	buf.WriteString(cleanRight)
	buf.WriteByte('\n')
}

func writeWrapped(buf *bytes.Buffer, text string, width int) {
	clean := strings.TrimSpace(FoldPortuguese(text))
	if clean == "" {
		return
	}
	for len(clean) > width {
		cut := strings.LastIndex(clean[:width+1], " ")
		if cut <= 0 {
			cut = width
		}
		buf.WriteString(strings.TrimSpace(clean[:cut]))
		buf.WriteByte('\n')
		clean = strings.TrimSpace(clean[cut:])
	}
	if clean != "" {
		buf.WriteString(clean)
		buf.WriteByte('\n')
	}
}

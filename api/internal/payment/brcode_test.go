package payment_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/payment"
)

func parseEMVTLV(t *testing.T, payload string) map[string]string {
	t.Helper()
	out := make(map[string]string)
	pos := 0
	for pos < len(payload) {
		require.LessOrEqual(t, pos+4, len(payload), "truncated TLV header at %d", pos)
		tag := payload[pos : pos+2]
		length, err := strconv.Atoi(payload[pos+2 : pos+4])
		require.NoError(t, err, "invalid TLV length for tag %s", tag)
		pos += 4
		require.LessOrEqual(t, pos+length, len(payload), "truncated TLV value for tag %s", tag)
		out[tag] = payload[pos : pos+length]
		pos += length
	}
	assert.Equal(t, len(payload), pos)
	return out
}

func TestCRC16CCITT_StandardVector(t *testing.T) {
	// Vetor padrão CCITT-FALSE (polinômio 0x1021, init 0xFFFF): "123456789" -> 0x29B1.
	got := payment.CRC16CCITT([]byte("123456789"))
	assert.Equal(t, uint16(0x29B1), got)
}

func TestBuildPixBRCode(t *testing.T) {
	t.Run("builds valid EMV TLV structure with CRC16 checksum and folded Latin text", func(t *testing.T) {
		payload, err := payment.BuildPixBRCode(payment.BRCodeParams{
			PixKey:       "contato@doceria.com.br",
			MerchantName: "Doceria São João Artesanal!",
			MerchantCity: "São Paulo",
			TxID:         "ART-1234567890!",
			AmountCents:  12345,
			Description:  "Pedido #42 — Doces",
		})
		require.NoError(t, err)
		require.True(t, strings.Contains(payload, "6304"))
		require.Greater(t, len(payload), 8)

		// Verifica checksum CRC16 nos últimos 4 caracteres hexadecimais.
		bodyWithoutCRC := payload[:len(payload)-4]
		gotCRC := payload[len(payload)-4:]
		expectedCRC := fmt.Sprintf("%04X", payment.CRC16CCITT([]byte(bodyWithoutCRC)))
		assert.Equal(t, expectedCRC, gotCRC)

		tags := parseEMVTLV(t, payload)
		assert.Equal(t, "01", tags["00"])
		assert.Equal(t, "12", tags["01"])
		assert.Equal(t, "0000", tags["52"])
		assert.Equal(t, "986", tags["53"])
		assert.Equal(t, "123.45", tags["54"])
		assert.Equal(t, "BR", tags["58"])
		assert.Equal(t, "Doceria Sao Joao Artesana", tags["59"])
		assert.Equal(t, "Sao Paulo", tags["60"])
		assert.Equal(t, expectedCRC, tags["63"])

		sub26 := parseEMVTLV(t, tags["26"])
		assert.Equal(t, "br.gov.bcb.pix", sub26["00"])
		assert.Equal(t, "contato@doceria.com.br", sub26["01"])
		assert.Contains(t, sub26["02"], "Pedido #42")

		sub62 := parseEMVTLV(t, tags["62"])
		assert.Equal(t, "ART1234567890", sub62["05"])
	})

	t.Run("uses defaults when merchant/txid blank and omits tag 54 when amount is zero", func(t *testing.T) {
		payload, err := payment.BuildPixBRCode(payment.BRCodeParams{
			PixKey: "12345678901",
		})
		require.NoError(t, err)

		tags := parseEMVTLV(t, payload)
		assert.NotContains(t, tags, "54")
		assert.Equal(t, "Artisan Store", tags["59"])
		assert.Equal(t, "Sao Paulo", tags["60"])
		sub62 := parseEMVTLV(t, tags["62"])
		assert.Equal(t, "***", sub62["05"])
	})

	t.Run("validates pix_key and non-negative amount", func(t *testing.T) {
		_, err := payment.BuildPixBRCode(payment.BRCodeParams{PixKey: "   ", AmountCents: 100})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		_, err = payment.BuildPixBRCode(payment.BRCodeParams{PixKey: strings.Repeat("x", 78), AmountCents: 100})
		require.Error(t, err)

		_, err = payment.BuildPixBRCode(payment.BRCodeParams{PixKey: "a@b.com", AmountCents: -1})
		require.Error(t, err)
	})
}

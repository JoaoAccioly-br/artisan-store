package payment

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

const (
	defaultMerchantName = "Artisan Store"
	defaultMerchantCity = "Sao Paulo"
	maxMerchantNameLen  = 25
	maxMerchantCityLen  = 15
	maxTxIDLen          = 25
)

// BRCodeParams define os campos necessários para gerar um Pix Copia-e-Cola (EMV QRCPS-MPM).
type BRCodeParams struct {
	PixKey       string
	MerchantName string
	MerchantCity string
	TxID         string
	AmountCents  int64
	Description  string
}

// BuildPixBRCode gera um payload EMV BR Code válido com checksum CRC16-CCITT (polinômio 0x1021, init 0xFFFF).
func BuildPixBRCode(params BRCodeParams) (string, error) {
	pixKey := strings.TrimSpace(params.PixKey)
	if pixKey == "" || len(pixKey) > 77 {
		return "", domain.NewValidationError("Chave Pix inválida para geração de BR Code", map[string]any{
			"pix_key": "deve ter entre 1 e 77 caracteres",
		})
	}
	if params.AmountCents < 0 {
		return "", domain.NewValidationError("Valor do Pix não pode ser negativo", map[string]any{
			"amount_cents": "deve ser >= 0",
		})
	}

	merchantName := sanitizeEMVText(params.MerchantName, maxMerchantNameLen)
	if merchantName == "" {
		merchantName = defaultMerchantName
	}
	merchantCity := sanitizeEMVText(params.MerchantCity, maxMerchantCityLen)
	if merchantCity == "" {
		merchantCity = defaultMerchantCity
	}

	txid := sanitizeAlphanumeric(params.TxID, maxTxIDLen)
	if txid == "" {
		txid = "***"
	}

	merchantAccount := tlv("00", "br.gov.bcb.pix") + tlv("01", pixKey)
	if desc := sanitizeEMVText(params.Description, 40); desc != "" {
		candidate := merchantAccount + tlv("02", desc)
		if len(candidate) <= 99 {
			merchantAccount = candidate
		}
	}

	var b strings.Builder
	b.WriteString(tlv("00", "01"))
	b.WriteString(tlv("01", "12"))
	b.WriteString(tlv("26", merchantAccount))
	b.WriteString(tlv("52", "0000"))
	b.WriteString(tlv("53", "986"))
	if params.AmountCents > 0 {
		amountStr := fmt.Sprintf("%d.%02d", params.AmountCents/100, params.AmountCents%100)
		b.WriteString(tlv("54", amountStr))
	}
	b.WriteString(tlv("58", "BR"))
	b.WriteString(tlv("59", merchantName))
	b.WriteString(tlv("60", merchantCity))
	b.WriteString(tlv("62", tlv("05", txid)))
	b.WriteString("6304")

	payloadWithoutCRC := b.String()
	crc := CRC16CCITT([]byte(payloadWithoutCRC))
	return payloadWithoutCRC + fmt.Sprintf("%04X", crc), nil
}

// CRC16CCITT calcula o checksum CRC16-CCITT-FALSE (0x1021, inicial 0xFFFF) exigido pelo padrão BACEN Pix.
func CRC16CCITT(data []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, b := range data {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func tlv(id, value string) string {
	return fmt.Sprintf("%s%02d%s", id, len(value), value)
}

func sanitizeEMVText(raw string, maxLen int) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(min(len(trimmed), maxLen))
	for _, r := range trimmed {
		ascii := foldLatinRune(r)
		if ascii < 0x20 || ascii > 0x7E {
			continue
		}
		b.WriteByte(ascii)
		if b.Len() >= maxLen {
			break
		}
	}
	return strings.TrimSpace(b.String())
}

func sanitizeAlphanumeric(raw string, maxLen int) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			ascii := foldLatinRune(r)
			if (ascii >= 'a' && ascii <= 'z') || (ascii >= 'A' && ascii <= 'Z') || (ascii >= '0' && ascii <= '9') {
				b.WriteByte(ascii)
				if b.Len() >= maxLen {
					break
				}
			}
		}
	}
	return b.String()
}

func foldLatinRune(r rune) byte {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'Á', 'À', 'Â', 'Ã', 'Ä':
		return 'A'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'É', 'È', 'Ê', 'Ë':
		return 'E'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'Í', 'Ì', 'Î', 'Ï':
		return 'I'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'Ó', 'Ò', 'Ô', 'Õ', 'Ö':
		return 'O'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'Ú', 'Ù', 'Û', 'Ü':
		return 'U'
	case 'ç':
		return 'c'
	case 'Ç':
		return 'C'
	default:
		if r >= 0 && r <= 0x7F {
			return byte(r)
		}
		return '?'
	}
}

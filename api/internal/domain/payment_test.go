package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

func TestPaymentRecordStatus_AndSummary(t *testing.T) {
	t.Run("ParsePaymentRecordStatus validates all statuses", func(t *testing.T) {
		for _, s := range domain.AllPaymentRecordStatuses {
			assert.True(t, s.IsValid())
			parsed, err := domain.ParsePaymentRecordStatus(" " + string(s) + " ")
			require.NoError(t, err)
			assert.Equal(t, s, parsed)
		}

		assert.False(t, domain.PaymentRecordStatus("falhou").IsValid())
		_, err := domain.ParsePaymentRecordStatus("falhou")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "status")
	})

	t.Run("Payment.Summary maps compact fields", func(t *testing.T) {
		now := time.Now().UTC()
		p := domain.Payment{
			ID:            uuid.New(),
			OrderID:       uuid.New(),
			Provider:      domain.PaymentProviderNameFake,
			Method:        domain.PaymentMethodPixOnline,
			Status:        domain.PaymentRecordStatusPaid,
			AmountCents:   4500,
			TxID:          "ART123",
			ExternalRef:   "ext_1",
			QRCodePayload: "000201...",
			ExpiresAt:     &now,
			PaidAt:        &now,
		}
		sum := p.Summary()
		require.NotNil(t, sum)
		assert.Equal(t, p.ID, sum.ID)
		assert.Equal(t, p.Provider, sum.Provider)
		assert.Equal(t, p.Method, sum.Method)
		assert.Equal(t, p.Status, sum.Status)
		assert.Equal(t, int64(4500), sum.AmountCents)
		assert.Equal(t, "ART123", sum.TxID)
		assert.Equal(t, "000201...", sum.QRCodePayload)
		assert.Equal(t, &now, sum.ExpiresAt)
		assert.Equal(t, &now, sum.PaidAt)
	})
}

func TestReportHelpers(t *testing.T) {
	t.Run("ParseReportGranularity", func(t *testing.T) {
		for _, raw := range []string{"day", " WEEK ", "Month"} {
			g, err := domain.ParseReportGranularity(raw)
			require.NoError(t, err)
			assert.True(t, g.IsValid())
		}
		_, err := domain.ParseReportGranularity("year")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})

	t.Run("CalculateMarginBPS and FormatBasisPointsPercent use exact integer rounding", func(t *testing.T) {
		assert.Equal(t, int64(0), domain.CalculateMarginBPS(0, 100))
		assert.Equal(t, int64(0), domain.CalculateMarginBPS(-50, 100))
		assert.Equal(t, int64(4250), domain.CalculateMarginBPS(10000, 4250))
		assert.Equal(t, "42.50", domain.FormatBasisPointsPercent(4250))

		// Half-up: 1/3 -> 3333 bps ("33.33"), 2/3 -> 6667 bps ("66.67")
		assert.Equal(t, int64(3333), domain.CalculateMarginBPS(3000, 1000))
		assert.Equal(t, int64(6667), domain.CalculateMarginBPS(3000, 2000))
		assert.Equal(t, "66.67", domain.FormatBasisPointsPercent(6667))

		// Negative margin
		assert.Equal(t, int64(-2500), domain.CalculateMarginBPS(1000, -250))
		assert.Equal(t, "-25.00", domain.FormatBasisPointsPercent(-2500))
		assert.Equal(t, "-0.05", domain.FormatBasisPointsPercent(-5))
	})
}

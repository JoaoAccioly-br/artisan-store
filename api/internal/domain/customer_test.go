package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

func TestCustomer_NormalizationAndAnonymized(t *testing.T) {
	t.Run("IsAnonymized reflects AnonymizedAt", func(t *testing.T) {
		c := domain.Customer{Name: "Maria"}
		assert.False(t, c.IsAnonymized())

		now := time.Now().UTC()
		c.AnonymizedAt = &now
		assert.True(t, c.IsAnonymized())
	})

	t.Run("NormalizePhoneDigits strips formatting", func(t *testing.T) {
		assert.Equal(t, "11999998888", domain.NormalizePhoneDigits("(11) 99999-8888"))
		assert.Equal(t, "5511987654321", domain.NormalizePhoneDigits("+55 11 98765-4321"))
		assert.Equal(t, "", domain.NormalizePhoneDigits("abc---"))
	})

	t.Run("NormalizeCEP accepts valid 8 digits and rejects invalid lengths", func(t *testing.T) {
		for _, raw := range []string{"01001-000", "01001000", " 01.001-000 "} {
			got, err := domain.NormalizeCEP(raw)
			require.NoError(t, err)
			assert.Equal(t, "01001000", got)
		}

		for _, bad := range []string{"", "0100100", "010010000", "abcdefgh", "1234-56"} {
			_, err := domain.NormalizeCEP(bad)
			require.Error(t, err)
			domErr, ok := domain.AsDomainError(err)
			require.True(t, ok)
			assert.Equal(t, domain.CodeValidation, domErr.Code)
			assert.Contains(t, domErr.Details, "zip_code")
		}
	})
}

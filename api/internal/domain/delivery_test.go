package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
)

func TestDeliveryStatus_AndExhaustiveTransitions(t *testing.T) {
	t.Run("ParseDeliveryStatus and IsTerminal", func(t *testing.T) {
		for _, s := range domain.AllDeliveryStatuses {
			assert.True(t, s.IsValid())
			parsed, err := domain.ParseDeliveryStatus("  " + string(s) + "  ")
			require.NoError(t, err)
			assert.Equal(t, s, parsed)
			assert.Equal(t, s == domain.DeliveryStatusDelivered, s.IsTerminal())
		}

		assert.False(t, domain.DeliveryStatus("cancelada").IsValid())
		_, err := domain.ParseDeliveryStatus("cancelada")
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "status")
	})

	t.Run("exhaustive delivery state machine transitions", func(t *testing.T) {
		expectedAllowed := map[domain.DeliveryStatus]map[domain.DeliveryStatus]bool{
			domain.DeliveryStatusPending: {
				domain.DeliveryStatusAssigned: true,
				domain.DeliveryStatusFailed:   true,
			},
			domain.DeliveryStatusAssigned: {
				domain.DeliveryStatusOut:    true,
				domain.DeliveryStatusFailed: true,
			},
			domain.DeliveryStatusOut: {
				domain.DeliveryStatusDelivered: true,
				domain.DeliveryStatusFailed:    true,
			},
			domain.DeliveryStatusDelivered: {},
			domain.DeliveryStatusFailed: {
				domain.DeliveryStatusAssigned: true,
			},
		}

		for _, from := range domain.AllDeliveryStatuses {
			for _, to := range domain.AllDeliveryStatuses {
				want := expectedAllowed[from][to]
				got := domain.CanTransitionDeliveryStatus(from, to)
				assert.Equal(t, want, got, "transition %s -> %s", from, to)

				err := domain.ValidateDeliveryTransition(from, to)
				if want {
					assert.NoError(t, err, "expected %s -> %s to succeed", from, to)
				} else {
					require.Error(t, err, "expected %s -> %s to fail", from, to)
					domErr, ok := domain.AsDomainError(err)
					require.True(t, ok)
					assert.Equal(t, domain.CodeConflict, domErr.Code)
					assert.Equal(t, "DELIVERY_INVALID_TRANSITION", domErr.Details["reason"])
				}
			}
		}

		assert.False(t, domain.CanTransitionDeliveryStatus(domain.DeliveryStatus("unknown"), domain.DeliveryStatusAssigned))
		err := domain.ValidateDeliveryTransition(domain.DeliveryStatus("unknown"), domain.DeliveryStatusAssigned)
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
	})
}

func TestDelivery_Summary(t *testing.T) {
	driverID := uuid.New()
	est := 35
	now := time.Now().UTC()
	d := domain.Delivery{
		ID:               uuid.New(),
		Status:           domain.DeliveryStatusOut,
		DriverID:         &driverID,
		FeeCents:         800,
		EstimatedMinutes: &est,
		DispatchedAt:     &now,
	}

	s := d.Summary()
	require.NotNil(t, s)
	assert.Equal(t, d.ID, s.ID)
	assert.Equal(t, d.Status, s.Status)
	assert.Equal(t, d.DriverID, s.DriverID)
	assert.Equal(t, int64(800), s.FeeCents)
	assert.Equal(t, &est, s.EstimatedMinutes)
	assert.Equal(t, &now, s.DispatchedAt)
	assert.Nil(t, s.DeliveredAt)
}

func TestMatchDeliveryZone(t *testing.T) {
	inactiveID := uuid.MustParse("01930000-0000-7000-8000-000000000010")
	broadZoneID := uuid.MustParse("01930000-0000-7000-8000-000000000011")
	narrowZoneID := uuid.MustParse("01930000-0000-7000-8000-000000000012")
	neighborhoodOnlyID := uuid.MustParse("01930000-0000-7000-8000-000000000013")
	neighborhoodWithCEP := uuid.MustParse("01930000-0000-7000-8000-000000000014")

	zones := []domain.DeliveryZone{
		{
			ID:               inactiveID,
			Neighborhood:     "Centro",
			CEPStart:         "01001000",
			CEPEnd:           "01001999",
			FeeCents:         100,
			EstimatedMinutes: 10,
			Active:           false,
		},
		{
			ID:               broadZoneID,
			Neighborhood:     "Região Central",
			CEPStart:         "01000000",
			CEPEnd:           "01999999",
			FeeCents:         1200,
			EstimatedMinutes: 45,
			Active:           true,
		},
		{
			ID:               narrowZoneID,
			Neighborhood:     "Sé",
			CEPStart:         "01001000",
			CEPEnd:           "01002999",
			FeeCents:         500,
			EstimatedMinutes: 25,
			Active:           true,
		},
		{
			ID:               neighborhoodWithCEP,
			Neighborhood:     "Moema",
			CEPStart:         "04077000",
			CEPEnd:           "04077999",
			FeeCents:         900,
			EstimatedMinutes: 30,
			Active:           true,
		},
		{
			ID:               neighborhoodOnlyID,
			Neighborhood:     "Moema",
			FeeCents:         1100,
			EstimatedMinutes: 40,
			Active:           true,
		},
	}

	t.Run("narrowest active CEP range wins over broad overlapping range and ignores inactive", func(t *testing.T) {
		matched, ok := domain.MatchDeliveryZone(zones, "01001500", "Centro")
		require.True(t, ok)
		assert.Equal(t, narrowZoneID, matched.ID)
		assert.Equal(t, int64(500), matched.FeeCents)
	})

	t.Run("falls back to case-insensitive neighborhood when CEP misses all ranges", func(t *testing.T) {
		matched, ok := domain.MatchDeliveryZone(zones, "09999999", "  mOeMa ")
		require.True(t, ok)
		// Prefere zona puramente por bairro (CEPStart == "") no fallback por bairro.
		assert.Equal(t, neighborhoodOnlyID, matched.ID)
	})

	t.Run("returns false when neither CEP nor neighborhood matches active zones", func(t *testing.T) {
		_, ok := domain.MatchDeliveryZone(zones, "99999000", "Centro")
		assert.False(t, ok)

		_, ok = domain.MatchDeliveryZone(zones, "", "Bairro Distante")
		assert.False(t, ok)
	})
}

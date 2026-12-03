package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type stubStorage struct {
	saveFn   func(ctx context.Context, key, contentType string, data []byte) (string, error)
	deleteFn func(ctx context.Context, key string) error
}

func (s *stubStorage) Save(ctx context.Context, key, contentType string, data []byte) (string, error) {
	if s.saveFn != nil {
		return s.saveFn(ctx, key, contentType, data)
	}
	return "https://cdn.example.com/" + key, nil
}

func (s *stubStorage) Delete(ctx context.Context, key string) error {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, key)
	}
	return nil
}

func TestNewCatalogService_ValidationAndDefaults(t *testing.T) {
	svc, err := service.NewCatalogService(nil, nil, 0, nil)
	assert.Nil(t, svc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "database pool is required")
}

func TestCatalogService_Validation_Unit(t *testing.T) {
	ctx := context.Background()
	svc := &service.CatalogService{}
	anyID := uuid.New()

	t.Run("UpdateSettings validation", func(t *testing.T) {
		_, err := svc.UpdateSettings(ctx, service.UpdateStoreSettingsInput{})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		shortName := "A"
		badEmail := "invalido"
		emptyMethods := []domain.PaymentMethod{}
		badManual := domain.StoreManualStatus("unknown")
		badTTL := 0
		badHours := domain.OpeningHours{
			Monday: domain.DaySchedule{Open: "25:99", Close: "18:00"},
		}
		_, err = svc.UpdateSettings(ctx, service.UpdateStoreSettingsInput{
			StoreName:                &shortName,
			Email:                    &badEmail,
			OpeningHours:             &badHours,
			AcceptedPaymentMethods:   &emptyMethods,
			ManualStatus:             &badManual,
			PixReservationTTLMinutes: &badTTL,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "store_name")
		assert.Contains(t, domErr.Details, "email")
		assert.Contains(t, domErr.Details, "accepted_payment_methods")
		assert.Contains(t, domErr.Details, "manual_status")
		assert.Contains(t, domErr.Details, "pix_reservation_ttl_minutes")

		invalidMethods := []domain.PaymentMethod{domain.PaymentMethod("cripto")}
		_, err = svc.UpdateSettings(ctx, service.UpdateStoreSettingsInput{
			AcceptedPaymentMethods: &invalidMethods,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "accepted_payment_methods")
	})

	t.Run("CreateCategory and UpdateCategory validation", func(t *testing.T) {
		_, err := svc.CreateCategory(ctx, service.CreateCategoryInput{
			Name: "X",
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")

		badSlug := "Slug Invalido!!"
		_, err = svc.CreateCategory(ctx, service.CreateCategoryInput{
			Name: "Bolos",
			Slug: &badSlug,
		})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, err = svc.UpdateCategory(ctx, anyID, service.UpdateCategoryInput{})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		short := "A"
		_, err = svc.UpdateCategory(ctx, anyID, service.UpdateCategoryInput{Name: &short})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")

		_, err = svc.UpdateCategory(ctx, anyID, service.UpdateCategoryInput{Slug: &badSlug})
		assertServiceDomainCode(t, err, domain.CodeValidation)
	})

	t.Run("ListProducts and CreateProduct validation", func(t *testing.T) {
		badService := domain.ServiceType("delivery_only")
		_, _, err := svc.ListProducts(ctx, service.ProductListFilter{ServiceType: &badService}, 1, 20)
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "service_type")

		_, err = svc.CreateProduct(ctx, service.CreateProductInput{
			CategoryID:      anyID,
			Name:            "X",
			ServiceType:     badService,
			PrepTimeMinutes: -5,
			Variants:        nil,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "service_type")
		assert.Contains(t, domErr.Details, "prep_time_minutes")
		assert.Contains(t, domErr.Details, "variants")

		_, err = svc.CreateProduct(ctx, service.CreateProductInput{
			CategoryID:  anyID,
			Name:        "Bolo Sob Encomenda",
			ServiceType: domain.ServiceTypeMadeToOrder,
			Active:      true,
			Variants: []service.CreateVariantInput{
				{Name: "1kg", PriceCents: 12000, CurrentStock: 3, Active: true},
			},
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "variants[0].current_stock")

		dupSKU := "BOL-01"
		_, err = svc.CreateProduct(ctx, service.CreateProductInput{
			CategoryID:  anyID,
			Name:        "Bolo Clássico",
			ServiceType: domain.ServiceTypeReadyStock,
			Active:      true,
			Variants: []service.CreateVariantInput{
				{Name: "P", SKU: &dupSKU, PriceCents: 5000, Active: true},
				{Name: "M", SKU: &dupSKU, PriceCents: 8000, Active: true},
			},
		})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, err = svc.CreateProduct(ctx, service.CreateProductInput{
			CategoryID:  anyID,
			Name:        "Bolo Sem Variante Ativa",
			ServiceType: domain.ServiceTypeReadyStock,
			Active:      true,
			Variants: []service.CreateVariantInput{
				{Name: "P", PriceCents: 5000, Active: false},
			},
		})
		assertServiceDomainCode(t, err, domain.CodeValidation)
	})

	t.Run("UpdateProduct, CreateVariant and UpdateVariant validation", func(t *testing.T) {
		_, err := svc.UpdateProduct(ctx, anyID, service.UpdateProductInput{})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		short := "A"
		badService := domain.ServiceType("invalido")
		negPrep := -1
		_, err = svc.UpdateProduct(ctx, anyID, service.UpdateProductInput{
			Name:            &short,
			ServiceType:     &badService,
			PrepTimeMinutes: &negPrep,
		})
		domErr := assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "service_type")
		assert.Contains(t, domErr.Details, "prep_time_minutes")

		badSlug := "INVALID SLUG"
		_, err = svc.UpdateProduct(ctx, anyID, service.UpdateProductInput{Slug: &badSlug})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		_, err = svc.CreateVariant(ctx, anyID, service.CreateVariantInput{
			Name:         "",
			PriceCents:   -100,
			CurrentStock: -1,
			MinStock:     -1,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "price_cents")

		_, err = svc.UpdateVariant(ctx, anyID, anyID, service.UpdateVariantInput{})
		assertServiceDomainCode(t, err, domain.CodeValidation)

		empty := "   "
		negPrice := int64(-1)
		negMin := -1
		_, err = svc.UpdateVariant(ctx, anyID, anyID, service.UpdateVariantInput{
			Name:       &empty,
			PriceCents: &negPrice,
			MinStock:   &negMin,
		})
		domErr = assertServiceDomainCode(t, err, domain.CodeValidation)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "price_cents")
		assert.Contains(t, domErr.Details, "min_stock")
	})

	t.Run("UploadProductImage nil storage validation", func(t *testing.T) {
		_, err := svc.UploadProductImage(ctx, anyID, []byte("not-an-image"))
		assertServiceDomainCode(t, err, domain.CodeInternal)
	})
}

func TestCatalogService_UploadProductImage_StorageErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	pool := setupServicePostgres(t, "doceria_catalog_service_test")

	validPNG := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 'I', 'H', 'D', 'R'}

	t.Run("nil storage returns internal error", func(t *testing.T) {
		svc, err := service.NewCatalogService(pool, nil, 0, nil)
		require.NoError(t, err)

		id, err := uuid.NewV7()
		require.NoError(t, err)

		_, err = svc.UploadProductImage(ctx, id, validPNG)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeInternal, domErr.Code)
	})

	t.Run("storage save failure returns internal error", func(t *testing.T) {
		st := &stubStorage{
			saveFn: func(context.Context, string, string, []byte) (string, error) {
				return "", errors.New("disk full")
			},
		}
		svc, err := service.NewCatalogService(pool, st, 1024, nil)
		require.NoError(t, err)

		cat, err := svc.CreateCategory(ctx, service.CreateCategoryInput{
			Name:   "Doces",
			Active: true,
		})
		require.NoError(t, err)

		prod, err := svc.CreateProduct(ctx, service.CreateProductInput{
			CategoryID:      cat.ID,
			Name:            "Trufa",
			ServiceType:     domain.ServiceTypeReadyStock,
			Active:          true,
			AvailableOnline: true,
			Variants: []service.CreateVariantInput{
				{Name: "Unidade", PriceCents: 600, CurrentStock: 10, Active: true},
			},
		})
		require.NoError(t, err)

		_, err = svc.UploadProductImage(ctx, prod.ID, validPNG)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeInternal, domErr.Code)
	})

	t.Run("pagination page_size > 100 returns validation error", func(t *testing.T) {
		svc, err := service.NewCatalogService(pool, &stubStorage{}, 1024, nil)
		require.NoError(t, err)

		_, _, err = svc.ListCategories(ctx, nil, 1, 101)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "page_size")

		_, _, err = svc.ListProducts(ctx, service.ProductListFilter{}, 1, 101)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "page_size")
	})
}

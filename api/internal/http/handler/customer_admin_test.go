package handler_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/handler"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

type stubCustomerUseCase struct {
	listCustomersFn         func(ctx context.Context, search *string, includeAnonymized bool, page, pageSize int) ([]domain.Customer, domain.PaginationMeta, error)
	createCustomerFn        func(ctx context.Context, input service.CreateCustomerInput) (*domain.Customer, error)
	getCustomerFn           func(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error)
	updateCustomerFn        func(ctx context.Context, customerID uuid.UUID, input service.UpdateCustomerInput) (*domain.Customer, error)
	listCustomerOrdersFn    func(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error)
	anonymizeCustomerFn     func(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error)
	listCustomerAddressesFn func(ctx context.Context, customerID uuid.UUID) ([]domain.CustomerAddress, error)
	createCustomerAddressFn func(ctx context.Context, customerID uuid.UUID, input service.CreateCustomerAddressInput) (*domain.CustomerAddress, error)
	updateCustomerAddressFn func(ctx context.Context, customerID, addressID uuid.UUID, input service.UpdateCustomerAddressInput) (*domain.CustomerAddress, error)
	deleteCustomerAddressFn func(ctx context.Context, customerID, addressID uuid.UUID) error
}

func (s *stubCustomerUseCase) ListCustomers(ctx context.Context, search *string, includeAnonymized bool, page, pageSize int) ([]domain.Customer, domain.PaginationMeta, error) {
	if s.listCustomersFn != nil {
		return s.listCustomersFn(ctx, search, includeAnonymized, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubCustomerUseCase) CreateCustomer(ctx context.Context, input service.CreateCustomerInput) (*domain.Customer, error) {
	if s.createCustomerFn != nil {
		return s.createCustomerFn(ctx, input)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) GetCustomer(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error) {
	if s.getCustomerFn != nil {
		return s.getCustomerFn(ctx, customerID)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) UpdateCustomer(ctx context.Context, customerID uuid.UUID, input service.UpdateCustomerInput) (*domain.Customer, error) {
	if s.updateCustomerFn != nil {
		return s.updateCustomerFn(ctx, customerID, input)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) ListCustomerOrders(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]domain.Order, domain.PaginationMeta, error) {
	if s.listCustomerOrdersFn != nil {
		return s.listCustomerOrdersFn(ctx, customerID, page, pageSize)
	}
	return nil, domain.PaginationMeta{}, nil
}

func (s *stubCustomerUseCase) AnonymizeCustomer(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error) {
	if s.anonymizeCustomerFn != nil {
		return s.anonymizeCustomerFn(ctx, customerID)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) ListCustomerAddresses(ctx context.Context, customerID uuid.UUID) ([]domain.CustomerAddress, error) {
	if s.listCustomerAddressesFn != nil {
		return s.listCustomerAddressesFn(ctx, customerID)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) CreateCustomerAddress(ctx context.Context, customerID uuid.UUID, input service.CreateCustomerAddressInput) (*domain.CustomerAddress, error) {
	if s.createCustomerAddressFn != nil {
		return s.createCustomerAddressFn(ctx, customerID, input)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) UpdateCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID, input service.UpdateCustomerAddressInput) (*domain.CustomerAddress, error) {
	if s.updateCustomerAddressFn != nil {
		return s.updateCustomerAddressFn(ctx, customerID, addressID, input)
	}
	return nil, nil
}

func (s *stubCustomerUseCase) DeleteCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID) error {
	if s.deleteCustomerAddressFn != nil {
		return s.deleteCustomerAddressFn(ctx, customerID, addressID)
	}
	return nil
}

func TestCustomerAdminHandlers(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	custID := uuid.New()
	addrID := uuid.New()

	t.Run("nil dependency returns internal error and nil body returns validation error", func(t *testing.T) {
		unwired := handler.NewServer(handler.ServerDeps{})
		_, err := unwired.AdminListCustomers(context.Background(), oapi.AdminListCustomersRequestObject{})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeInternal, domErr.Code)

		srv := handler.NewServer(handler.ServerDeps{Customers: &stubCustomerUseCase{}})
		_, err = srv.AdminCreateCustomer(context.Background(), oapi.AdminCreateCustomerRequestObject{Body: nil})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)

		_, err = srv.AdminCreateCustomerAddress(context.Background(), oapi.AdminCreateCustomerAddressRequestObject{Id: custID, Body: nil})
		require.Error(t, err)
	})

	t.Run("CRUD, addresses, orders, and anonymization map requests and responses", func(t *testing.T) {
		phone := "11999998888"
		search := "maria"
		includeAnon := true
		isDefault := true

		srv := handler.NewServer(handler.ServerDeps{
			Customers: &stubCustomerUseCase{
				listCustomersFn: func(_ context.Context, s *string, inc bool, p, ps int) ([]domain.Customer, domain.PaginationMeta, error) {
					require.NotNil(t, s)
					assert.Equal(t, "maria", *s)
					assert.True(t, inc)
					assert.Equal(t, 1, p)
					assert.Equal(t, 20, ps)
					return []domain.Customer{{ID: custID, Name: "Maria", Phone: phone, CreatedAt: now, UpdatedAt: now}}, domain.NewPaginationMeta(1, 20, 1), nil
				},
				createCustomerFn: func(_ context.Context, in service.CreateCustomerInput) (*domain.Customer, error) {
					assert.Equal(t, "Maria", in.Name)
					assert.Equal(t, phone, in.Phone)
					return &domain.Customer{ID: custID, Name: in.Name, Phone: in.Phone, CreatedAt: now, UpdatedAt: now}, nil
				},
				getCustomerFn: func(_ context.Context, id uuid.UUID) (*domain.Customer, error) {
					assert.Equal(t, custID, id)
					return &domain.Customer{
						ID:        custID,
						Name:      "Maria",
						Addresses: []domain.CustomerAddress{{ID: addrID, CustomerID: custID, Street: "Rua A", Number: "10", Neighborhood: "Centro", City: "SP", State: "SP", ZipCode: "01001000", IsDefault: true, CreatedAt: now, UpdatedAt: now}},
						CreatedAt: now,
						UpdatedAt: now,
					}, nil
				},
				anonymizeCustomerFn: func(_ context.Context, id uuid.UUID) (*domain.Customer, error) {
					return &domain.Customer{ID: id, Name: domain.AnonymizedCustomerName, AnonymizedAt: &now, CreatedAt: now, UpdatedAt: now}, nil
				},
				createCustomerAddressFn: func(_ context.Context, id uuid.UUID, in service.CreateCustomerAddressInput) (*domain.CustomerAddress, error) {
					assert.Equal(t, custID, id)
					assert.True(t, in.IsDefault)
					return &domain.CustomerAddress{ID: addrID, CustomerID: id, Street: in.Street, Number: in.Number, Neighborhood: in.Neighborhood, City: in.City, State: in.State, ZipCode: in.ZipCode, IsDefault: true, CreatedAt: now, UpdatedAt: now}, nil
				},
				listCustomerOrdersFn: func(_ context.Context, id uuid.UUID, _, _ int) ([]domain.Order, domain.PaginationMeta, error) {
					assert.Equal(t, custID, id)
					return []domain.Order{sampleDomainOrder()}, domain.NewPaginationMeta(1, 20, 1), nil
				},
				deleteCustomerAddressFn: func(_ context.Context, cid, aid uuid.UUID) error {
					assert.Equal(t, custID, cid)
					assert.Equal(t, addrID, aid)
					return nil
				},
			},
		})

		listResp, err := srv.AdminListCustomers(context.Background(), oapi.AdminListCustomersRequestObject{
			Params: oapi.AdminListCustomersParams{Search: &search, IncludeAnonymized: &includeAnon},
		})
		require.NoError(t, err)
		assert.Len(t, listResp.(oapi.AdminListCustomers200JSONResponse).Data, 1)

		createResp, err := srv.AdminCreateCustomer(context.Background(), oapi.AdminCreateCustomerRequestObject{
			Body: &oapi.AdminCreateCustomerJSONRequestBody{Name: "Maria", Phone: &phone},
		})
		require.NoError(t, err)
		assert.Equal(t, custID, uuid.UUID(createResp.(oapi.AdminCreateCustomer201JSONResponse).Id))

		getResp, err := srv.AdminGetCustomer(context.Background(), oapi.AdminGetCustomerRequestObject{Id: custID})
		require.NoError(t, err)
		assert.Len(t, getResp.(oapi.AdminGetCustomer200JSONResponse).Addresses, 1)

		anonResp, err := srv.AdminAnonymizeCustomer(context.Background(), oapi.AdminAnonymizeCustomerRequestObject{Id: custID})
		require.NoError(t, err)
		assert.Equal(t, domain.AnonymizedCustomerName, anonResp.(oapi.AdminAnonymizeCustomer200JSONResponse).Name)

		addrResp, err := srv.AdminCreateCustomerAddress(context.Background(), oapi.AdminCreateCustomerAddressRequestObject{
			Id: custID,
			Body: &oapi.AdminCreateCustomerAddressJSONRequestBody{
				Street: "Rua A", Number: "10", Neighborhood: "Centro", City: "SP", State: "SP", ZipCode: "01001000", IsDefault: &isDefault,
			},
		})
		require.NoError(t, err)
		assert.True(t, addrResp.(oapi.AdminCreateCustomerAddress201JSONResponse).IsDefault)

		ordResp, err := srv.AdminListCustomerOrders(context.Background(), oapi.AdminListCustomerOrdersRequestObject{Id: custID})
		require.NoError(t, err)
		assert.Len(t, ordResp.(oapi.AdminListCustomerOrders200JSONResponse).Data, 1)

		delResp, err := srv.AdminDeleteCustomerAddress(context.Background(), oapi.AdminDeleteCustomerAddressRequestObject{Id: custID, AddressId: addrID})
		require.NoError(t, err)
		_, is204 := delResp.(oapi.AdminDeleteCustomerAddress204Response)
		assert.True(t, is204)
	})
}

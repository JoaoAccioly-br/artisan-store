package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type fakeCustomerQuerier struct {
	sqlc.Querier
	customers     map[uuid.UUID]sqlc.Customer
	addresses     map[uuid.UUID]sqlc.CustomerAddress
	orders        map[uuid.UUID]sqlc.Order
	orderItems    map[uuid.UUID][]sqlc.OrderItem
	deliveries    map[uuid.UUID]sqlc.Delivery
	payments      map[uuid.UUID]sqlc.Payment
	scrubbedOrder bool
	scrubbedDeliv bool
}

func newFakeCustomerQuerier() *fakeCustomerQuerier {
	return &fakeCustomerQuerier{
		customers:  make(map[uuid.UUID]sqlc.Customer),
		addresses:  make(map[uuid.UUID]sqlc.CustomerAddress),
		orders:     make(map[uuid.UUID]sqlc.Order),
		orderItems: make(map[uuid.UUID][]sqlc.OrderItem),
		deliveries: make(map[uuid.UUID]sqlc.Delivery),
		payments:   make(map[uuid.UUID]sqlc.Payment),
	}
}

func (f *fakeCustomerQuerier) runInTx(_ context.Context, fn func(q sqlc.Querier) error) error {
	return fn(f)
}

func (f *fakeCustomerQuerier) CountCustomers(_ context.Context, arg sqlc.CountCustomersParams) (int64, error) {
	var n int64
	for _, c := range f.customers {
		if !arg.IncludeAnonymized && c.AnonymizedAt.Valid {
			continue
		}
		if arg.Search.Valid && !strings.Contains(strings.ToLower(c.Name+c.Phone+c.Email), strings.ToLower(arg.Search.String)) {
			continue
		}
		n++
	}
	return n, nil
}

func (f *fakeCustomerQuerier) ListCustomers(_ context.Context, arg sqlc.ListCustomersParams) ([]sqlc.Customer, error) {
	out := make([]sqlc.Customer, 0)
	for _, c := range f.customers {
		if !arg.IncludeAnonymized && c.AnonymizedAt.Valid {
			continue
		}
		if arg.Search.Valid && !strings.Contains(strings.ToLower(c.Name+c.Phone+c.Email), strings.ToLower(arg.Search.String)) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func (f *fakeCustomerQuerier) CreateCustomer(_ context.Context, arg sqlc.CreateCustomerParams) (sqlc.Customer, error) {
	for _, existing := range f.customers {
		if existing.AnonymizedAt.Valid {
			continue
		}
		if arg.Phone != "" && domain.NormalizePhoneDigits(existing.Phone) == domain.NormalizePhoneDigits(arg.Phone) {
			return sqlc.Customer{}, &pgconn.PgError{Code: pgUniqueViolationCode}
		}
		if arg.Email != "" && strings.EqualFold(existing.Email, arg.Email) {
			return sqlc.Customer{}, &pgconn.PgError{Code: pgUniqueViolationCode}
		}
	}
	now := time.Now().UTC()
	c := sqlc.Customer{
		ID:        arg.ID,
		Name:      arg.Name,
		Phone:     arg.Phone,
		Email:     arg.Email,
		Notes:     arg.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}
	f.customers[c.ID] = c
	return c, nil
}

func (f *fakeCustomerQuerier) GetCustomerByID(_ context.Context, id uuid.UUID) (sqlc.Customer, error) {
	c, ok := f.customers[id]
	if !ok {
		return sqlc.Customer{}, pgx.ErrNoRows
	}
	return c, nil
}

func (f *fakeCustomerQuerier) GetCustomerByIDForUpdate(ctx context.Context, id uuid.UUID) (sqlc.Customer, error) {
	return f.GetCustomerByID(ctx, id)
}

func (f *fakeCustomerQuerier) UpdateCustomer(_ context.Context, arg sqlc.UpdateCustomerParams) (sqlc.Customer, error) {
	c, ok := f.customers[arg.ID]
	if !ok {
		return sqlc.Customer{}, pgx.ErrNoRows
	}
	for id, other := range f.customers {
		if id == arg.ID || other.AnonymizedAt.Valid {
			continue
		}
		if arg.Phone != "" && domain.NormalizePhoneDigits(other.Phone) == domain.NormalizePhoneDigits(arg.Phone) {
			return sqlc.Customer{}, &pgconn.PgError{Code: pgUniqueViolationCode}
		}
		if arg.Email != "" && strings.EqualFold(other.Email, arg.Email) {
			return sqlc.Customer{}, &pgconn.PgError{Code: pgUniqueViolationCode}
		}
	}
	c.Name = arg.Name
	c.Phone = arg.Phone
	c.Email = arg.Email
	c.Notes = arg.Notes
	c.UpdatedAt = time.Now().UTC()
	f.customers[arg.ID] = c
	return c, nil
}

func (f *fakeCustomerQuerier) AnonymizeCustomerByID(_ context.Context, arg sqlc.AnonymizeCustomerByIDParams) (sqlc.Customer, error) {
	c := f.customers[arg.ID]
	c.Name = arg.Name
	c.Phone = ""
	c.Email = ""
	c.Notes = ""
	c.AnonymizedAt = arg.AnonymizedAt
	c.UpdatedAt = time.Now().UTC()
	f.customers[arg.ID] = c
	return c, nil
}

func (f *fakeCustomerQuerier) DeleteCustomerAddressesByCustomerID(_ context.Context, customerID uuid.UUID) error {
	for id, a := range f.addresses {
		if a.CustomerID == customerID {
			delete(f.addresses, id)
		}
	}
	return nil
}

func (f *fakeCustomerQuerier) ScrubOrderCustomerPIIByCustomerID(_ context.Context, arg sqlc.ScrubOrderCustomerPIIByCustomerIDParams) error {
	f.scrubbedOrder = true
	for id, o := range f.orders {
		if o.CustomerID == arg.CustomerID {
			o.CustomerName = arg.CustomerName
			o.CustomerPhone = ""
			o.CustomerEmail = ""
			f.orders[id] = o
		}
	}
	return nil
}

func (f *fakeCustomerQuerier) ScrubDeliveryAddressSnapshotByCustomerID(_ context.Context, _ pgtype.UUID) error {
	f.scrubbedDeliv = true
	return nil
}

func (f *fakeCustomerQuerier) ListCustomerAddresses(_ context.Context, customerID uuid.UUID) ([]sqlc.CustomerAddress, error) {
	out := make([]sqlc.CustomerAddress, 0)
	for _, a := range f.addresses {
		if a.CustomerID == customerID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (f *fakeCustomerQuerier) ClearDefaultCustomerAddress(_ context.Context, customerID uuid.UUID) error {
	for id, a := range f.addresses {
		if a.CustomerID == customerID && a.IsDefault {
			a.IsDefault = false
			f.addresses[id] = a
		}
	}
	return nil
}

func (f *fakeCustomerQuerier) CreateCustomerAddress(_ context.Context, arg sqlc.CreateCustomerAddressParams) (sqlc.CustomerAddress, error) {
	now := time.Now().UTC()
	a := sqlc.CustomerAddress{
		ID:           arg.ID,
		CustomerID:   arg.CustomerID,
		Street:       arg.Street,
		Number:       arg.Number,
		Complement:   arg.Complement,
		Neighborhood: arg.Neighborhood,
		City:         arg.City,
		State:        arg.State,
		ZipCode:      arg.ZipCode,
		Reference:    arg.Reference,
		IsDefault:    arg.IsDefault,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	f.addresses[a.ID] = a
	return a, nil
}

func (f *fakeCustomerQuerier) GetCustomerAddressByID(_ context.Context, arg sqlc.GetCustomerAddressByIDParams) (sqlc.CustomerAddress, error) {
	a, ok := f.addresses[arg.ID]
	if !ok || a.CustomerID != arg.CustomerID {
		return sqlc.CustomerAddress{}, pgx.ErrNoRows
	}
	return a, nil
}

func (f *fakeCustomerQuerier) UpdateCustomerAddress(_ context.Context, arg sqlc.UpdateCustomerAddressParams) (sqlc.CustomerAddress, error) {
	a := f.addresses[arg.ID]
	a.Street = arg.Street
	a.Number = arg.Number
	a.Complement = arg.Complement
	a.Neighborhood = arg.Neighborhood
	a.City = arg.City
	a.State = arg.State
	a.ZipCode = arg.ZipCode
	a.Reference = arg.Reference
	a.IsDefault = arg.IsDefault
	a.UpdatedAt = time.Now().UTC()
	f.addresses[a.ID] = a
	return a, nil
}

func (f *fakeCustomerQuerier) DeleteCustomerAddress(_ context.Context, arg sqlc.DeleteCustomerAddressParams) (int64, error) {
	a, ok := f.addresses[arg.ID]
	if !ok || a.CustomerID != arg.CustomerID {
		return 0, nil
	}
	delete(f.addresses, arg.ID)
	return 1, nil
}

func (f *fakeCustomerQuerier) CountOrdersByCustomerID(_ context.Context, customerID pgtype.UUID) (int64, error) {
	var n int64
	for _, o := range f.orders {
		if o.CustomerID == customerID {
			n++
		}
	}
	return n, nil
}

func (f *fakeCustomerQuerier) ListOrdersByCustomerID(_ context.Context, arg sqlc.ListOrdersByCustomerIDParams) ([]sqlc.Order, error) {
	var out []sqlc.Order
	for _, o := range f.orders {
		if o.CustomerID == arg.CustomerID {
			out = append(out, o)
		}
	}
	return out, nil
}

func (f *fakeCustomerQuerier) ListOrderItemsByOrderIDs(_ context.Context, _ []uuid.UUID) ([]sqlc.OrderItem, error) {
	return nil, nil
}

func (f *fakeCustomerQuerier) ListLatestPaymentsByOrderIDs(_ context.Context, _ []uuid.UUID) ([]sqlc.Payment, error) {
	return nil, nil
}

func (f *fakeCustomerQuerier) ListDeliveriesByOrderIDs(_ context.Context, _ []uuid.UUID) ([]sqlc.Delivery, error) {
	return nil, nil
}

func TestCustomerService_UnitEdgeCases(t *testing.T) {
	ctx := context.Background()

	t.Run("constructor requires non-nil pool", func(t *testing.T) {
		svc, err := NewCustomerService(nil, nil)
		assert.Nil(t, svc)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "requires database pool")
	})

	t.Run("validates customer input and enforces unique phone/email conflict", func(t *testing.T) {
		fq := newFakeCustomerQuerier()
		svc := newCustomerServiceWithQuerier(fq, fq.runInTx, nil)

		_, err := svc.CreateCustomer(ctx, CreateCustomerInput{
			Name:  "A",
			Phone: "123",
			Email: "bad-email",
		})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeValidation, domErr.Code)
		assert.Contains(t, domErr.Details, "name")
		assert.Contains(t, domErr.Details, "phone")
		assert.Contains(t, domErr.Details, "email")

		c1, err := svc.CreateCustomer(ctx, CreateCustomerInput{
			Name:  "Maria Silva",
			Phone: "(11) 98888-7777",
			Email: "maria@example.com",
		})
		require.NoError(t, err)

		// Mesmo telefone normalizado -> 409 conflict
		_, err = svc.CreateCustomer(ctx, CreateCustomerInput{
			Name:  "Outra Maria",
			Phone: "11988887777",
		})
		require.Error(t, err)
		domErr, ok = domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)

		// Endereços: normaliza UF/CEP e garante no máximo 1 default
		addr1, err := svc.CreateCustomerAddress(ctx, c1.ID, CreateCustomerAddressInput{
			Street: "Rua A", Number: "10", Neighborhood: "Centro", City: "São Paulo", State: "sp", ZipCode: "01001-000", IsDefault: true,
		})
		require.NoError(t, err)
		assert.Equal(t, "SP", addr1.State)
		assert.Equal(t, "01001000", addr1.ZipCode)
		assert.True(t, addr1.IsDefault)

		addr2, err := svc.CreateCustomerAddress(ctx, c1.ID, CreateCustomerAddressInput{
			Street: "Rua B", Number: "20", Neighborhood: "Bela Vista", City: "São Paulo", State: "sp", ZipCode: "01310-000", IsDefault: true,
		})
		require.NoError(t, err)
		assert.True(t, addr2.IsDefault)
		assert.False(t, fq.addresses[addr1.ID].IsDefault)
	})

	t.Run("LGPD anonymize is idempotent, blocks future mutations, and allows reuse of phone/email", func(t *testing.T) {
		fq := newFakeCustomerQuerier()
		svc := newCustomerServiceWithQuerier(fq, fq.runInTx, nil)
		fixedNow := time.Date(2026, 11, 29, 14, 0, 0, 0, time.UTC)
		svc.nowFunc = func() time.Time { return fixedNow }

		c, err := svc.CreateCustomer(ctx, CreateCustomerInput{
			Name:  "João Souza",
			Phone: "11977776666",
			Email: "joao@example.com",
			Notes: "VIP",
		})
		require.NoError(t, err)

		_, err = svc.CreateCustomerAddress(ctx, c.ID, CreateCustomerAddressInput{
			Street: "Av Paulista", Number: "1000", Neighborhood: "Bela Vista", City: "São Paulo", State: "SP", ZipCode: "01310100", IsDefault: true,
		})
		require.NoError(t, err)

		ordID := uuid.New()
		fq.orders[ordID] = sqlc.Order{
			ID:            ordID,
			CustomerID:    pgtype.UUID{Bytes: c.ID, Valid: true},
			CustomerName:  c.Name,
			CustomerPhone: c.Phone,
			CustomerEmail: c.Email,
		}

		anon, err := svc.AnonymizeCustomer(ctx, c.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.AnonymizedCustomerName, anon.Name)
		assert.Empty(t, anon.Phone)
		assert.Empty(t, anon.Email)
		assert.Empty(t, anon.Notes)
		require.NotNil(t, anon.AnonymizedAt)
		assert.Empty(t, fq.addresses)
		assert.True(t, fq.scrubbedOrder)
		assert.True(t, fq.scrubbedDeliv)

		// Segunda chamada idempotente retorna sucesso sem erro
		anon2, err := svc.AnonymizeCustomer(ctx, c.ID)
		require.NoError(t, err)
		assert.Equal(t, domain.AnonymizedCustomerName, anon2.Name)

		// Mutar cliente anonimizado falha com 409 Conflict
		newName := "Novo Nome"
		_, err = svc.UpdateCustomer(ctx, c.ID, UpdateCustomerInput{Name: &newName})
		require.Error(t, err)
		domErr, ok := domain.AsDomainError(err)
		require.True(t, ok)
		assert.Equal(t, domain.CodeConflict, domErr.Code)

		_, err = svc.CreateCustomerAddress(ctx, c.ID, CreateCustomerAddressInput{
			Street: "Rua C", Number: "30", Neighborhood: "Centro", City: "São Paulo", State: "SP", ZipCode: "01001000",
		})
		require.Error(t, err)

		// Mesmo telefone pode ser recadastrado em um novo cliente ativo
		cNew, err := svc.CreateCustomer(ctx, CreateCustomerInput{
			Name:  "João Novo",
			Phone: "11977776666",
			Email: "joao@example.com",
		})
		require.NoError(t, err)
		assert.NotEqual(t, c.ID, cNew.ID)
	})
}

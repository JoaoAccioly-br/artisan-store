package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// AdminListCustomers lista cadastros de cliente paginados com busca textual opcional.
func (s *Server) AdminListCustomers(ctx context.Context, request oapi.AdminListCustomersRequestObject) (oapi.AdminListCustomersResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	includeAnonymized := false
	if request.Params.IncludeAnonymized != nil {
		includeAnonymized = *request.Params.IncludeAnonymized
	}

	customers, meta, err := s.customers.ListCustomers(ctx, request.Params.Search, includeAnonymized, page, pageSize)
	if err != nil {
		return nil, err
	}

	data := make([]oapi.CustomerResponse, 0, len(customers))
	for _, c := range customers {
		data = append(data, toOAPICustomer(c))
	}

	return oapi.AdminListCustomers200JSONResponse{
		Data: data,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateCustomer cadastra um novo cliente.
func (s *Server) AdminCreateCustomer(ctx context.Context, request oapi.AdminCreateCustomerRequestObject) (oapi.AdminCreateCustomerResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	c, err := s.customers.CreateCustomer(ctx, service.CreateCustomerInput{
		Name:  request.Body.Name,
		Phone: derefString(request.Body.Phone),
		Email: derefString(request.Body.Email),
		Notes: derefString(request.Body.Notes),
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateCustomer201JSONResponse(toOAPICustomer(*c)), nil
}

// AdminGetCustomer retorna detalhes de um cliente e seus endereços salvos.
func (s *Server) AdminGetCustomer(ctx context.Context, request oapi.AdminGetCustomerRequestObject) (oapi.AdminGetCustomerResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}

	c, err := s.customers.GetCustomer(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	addrs := make([]oapi.CustomerAddressResponse, 0, len(c.Addresses))
	for _, a := range c.Addresses {
		addrs = append(addrs, toOAPICustomerAddress(a))
	}

	return oapi.AdminGetCustomer200JSONResponse{
		Id:           c.ID,
		Name:         c.Name,
		Phone:        c.Phone,
		Email:        c.Email,
		Notes:        c.Notes,
		AnonymizedAt: c.AnonymizedAt,
		Addresses:    addrs,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}, nil
}

// AdminUpdateCustomer atualiza dados cadastrais de um cliente.
func (s *Server) AdminUpdateCustomer(ctx context.Context, request oapi.AdminUpdateCustomerRequestObject) (oapi.AdminUpdateCustomerResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	c, err := s.customers.UpdateCustomer(ctx, uuid.UUID(request.Id), service.UpdateCustomerInput{
		Name:  request.Body.Name,
		Phone: request.Body.Phone,
		Email: request.Body.Email,
		Notes: request.Body.Notes,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateCustomer200JSONResponse(toOAPICustomer(*c)), nil
}

// AdminListCustomerOrders lista o histórico paginado de pedidos de um cliente.
func (s *Server) AdminListCustomerOrders(ctx context.Context, request oapi.AdminListCustomerOrdersRequestObject) (oapi.AdminListCustomerOrdersResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	orders, meta, err := s.customers.ListCustomerOrders(ctx, uuid.UUID(request.Id), page, pageSize)
	if err != nil {
		return nil, err
	}

	data := make([]oapi.OrderResponse, 0, len(orders))
	for _, ord := range orders {
		data = append(data, toOAPIOrder(ord))
	}

	return oapi.AdminListCustomerOrders200JSONResponse{
		Data: data,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminAnonymizeCustomer anonimiza dados pessoais de um cliente conforme a LGPD.
func (s *Server) AdminAnonymizeCustomer(ctx context.Context, request oapi.AdminAnonymizeCustomerRequestObject) (oapi.AdminAnonymizeCustomerResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}

	c, err := s.customers.AnonymizeCustomer(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminAnonymizeCustomer200JSONResponse(toOAPICustomer(*c)), nil
}

// AdminListCustomerAddresses lista os endereços salvos de um cliente.
func (s *Server) AdminListCustomerAddresses(ctx context.Context, request oapi.AdminListCustomerAddressesRequestObject) (oapi.AdminListCustomerAddressesResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}

	addrs, err := s.customers.ListCustomerAddresses(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	data := make([]oapi.CustomerAddressResponse, 0, len(addrs))
	for _, a := range addrs {
		data = append(data, toOAPICustomerAddress(a))
	}

	return oapi.AdminListCustomerAddresses200JSONResponse{
		Data: data,
	}, nil
}

// AdminCreateCustomerAddress adiciona um endereço a um cliente.
func (s *Server) AdminCreateCustomerAddress(ctx context.Context, request oapi.AdminCreateCustomerAddressRequestObject) (oapi.AdminCreateCustomerAddressResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	isDefault := false
	if request.Body.IsDefault != nil {
		isDefault = *request.Body.IsDefault
	}

	addr, err := s.customers.CreateCustomerAddress(ctx, uuid.UUID(request.Id), service.CreateCustomerAddressInput{
		Street:       request.Body.Street,
		Number:       request.Body.Number,
		Complement:   derefString(request.Body.Complement),
		Neighborhood: request.Body.Neighborhood,
		City:         request.Body.City,
		State:        request.Body.State,
		ZipCode:      request.Body.ZipCode,
		Reference:    derefString(request.Body.Reference),
		IsDefault:    isDefault,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateCustomerAddress201JSONResponse(toOAPICustomerAddress(*addr)), nil
}

// AdminUpdateCustomerAddress atualiza um endereço de um cliente.
func (s *Server) AdminUpdateCustomerAddress(ctx context.Context, request oapi.AdminUpdateCustomerAddressRequestObject) (oapi.AdminUpdateCustomerAddressResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	addr, err := s.customers.UpdateCustomerAddress(
		ctx,
		uuid.UUID(request.Id),
		uuid.UUID(request.AddressId),
		service.UpdateCustomerAddressInput{
			Street:       request.Body.Street,
			Number:       request.Body.Number,
			Complement:   request.Body.Complement,
			Neighborhood: request.Body.Neighborhood,
			City:         request.Body.City,
			State:        request.Body.State,
			ZipCode:      request.Body.ZipCode,
			Reference:    request.Body.Reference,
			IsDefault:    request.Body.IsDefault,
		},
	)
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateCustomerAddress200JSONResponse(toOAPICustomerAddress(*addr)), nil
}

// AdminDeleteCustomerAddress remove um endereço vinculado a um cliente.
func (s *Server) AdminDeleteCustomerAddress(ctx context.Context, request oapi.AdminDeleteCustomerAddressRequestObject) (oapi.AdminDeleteCustomerAddressResponseObject, error) {
	if s.customers == nil {
		return nil, domain.NewInternalError("Serviço de cadastro de cliente não configurado", nil)
	}

	if err := s.customers.DeleteCustomerAddress(ctx, uuid.UUID(request.Id), uuid.UUID(request.AddressId)); err != nil {
		return nil, err
	}

	return oapi.AdminDeleteCustomerAddress204Response{}, nil
}

func toOAPICustomer(c domain.Customer) oapi.CustomerResponse {
	return oapi.CustomerResponse{
		Id:           c.ID,
		Name:         c.Name,
		Phone:        c.Phone,
		Email:        c.Email,
		Notes:        c.Notes,
		AnonymizedAt: c.AnonymizedAt,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}
}

func toOAPICustomerAddress(a domain.CustomerAddress) oapi.CustomerAddressResponse {
	return oapi.CustomerAddressResponse{
		Id:           a.ID,
		CustomerId:   a.CustomerID,
		Street:       a.Street,
		Number:       a.Number,
		Complement:   a.Complement,
		Neighborhood: a.Neighborhood,
		City:         a.City,
		State:        a.State,
		ZipCode:      a.ZipCode,
		Reference:    a.Reference,
		IsDefault:    a.IsDefault,
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}

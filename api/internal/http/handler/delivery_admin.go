package handler

import (
	"context"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/middleware"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
	"github.com/joao-accioly/artisan-store/api/internal/service"
)

// AdminListDeliveryZones lista zonas de entrega paginadas.
func (s *Server) AdminListDeliveryZones(ctx context.Context, request oapi.AdminListDeliveryZonesRequestObject) (oapi.AdminListDeliveryZonesResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	zones, meta, err := s.deliveries.ListDeliveryZones(ctx, request.Params.Active, page, pageSize)
	if err != nil {
		return nil, err
	}

	data := make([]oapi.DeliveryZoneResponse, 0, len(zones))
	for _, z := range zones {
		data = append(data, toOAPIDeliveryZone(z))
	}

	return oapi.AdminListDeliveryZones200JSONResponse{
		Data: data,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminCreateDeliveryZone cadastra uma nova zona de entrega.
func (s *Server) AdminCreateDeliveryZone(ctx context.Context, request oapi.AdminCreateDeliveryZoneRequestObject) (oapi.AdminCreateDeliveryZoneResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	active := true
	if request.Body.Active != nil {
		active = *request.Body.Active
	}

	zone, err := s.deliveries.CreateDeliveryZone(ctx, service.CreateDeliveryZoneInput{
		Neighborhood:     request.Body.Neighborhood,
		CEPStart:         derefString(request.Body.CepStart),
		CEPEnd:           derefString(request.Body.CepEnd),
		FeeCents:         request.Body.FeeCents,
		EstimatedMinutes: request.Body.EstimatedMinutes,
		Active:           active,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminCreateDeliveryZone201JSONResponse(toOAPIDeliveryZone(*zone)), nil
}

// AdminGetDeliveryZone busca uma zona de entrega pelo ID.
func (s *Server) AdminGetDeliveryZone(ctx context.Context, request oapi.AdminGetDeliveryZoneRequestObject) (oapi.AdminGetDeliveryZoneResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}

	zone, err := s.deliveries.GetDeliveryZone(ctx, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetDeliveryZone200JSONResponse(toOAPIDeliveryZone(*zone)), nil
}

// AdminUpdateDeliveryZone atualiza uma zona de entrega.
func (s *Server) AdminUpdateDeliveryZone(ctx context.Context, request oapi.AdminUpdateDeliveryZoneRequestObject) (oapi.AdminUpdateDeliveryZoneResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	zone, err := s.deliveries.UpdateDeliveryZone(ctx, uuid.UUID(request.Id), service.UpdateDeliveryZoneInput{
		Neighborhood:     request.Body.Neighborhood,
		CEPStart:         request.Body.CepStart,
		CEPEnd:           request.Body.CepEnd,
		FeeCents:         request.Body.FeeCents,
		EstimatedMinutes: request.Body.EstimatedMinutes,
		Active:           request.Body.Active,
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateDeliveryZone200JSONResponse(toOAPIDeliveryZone(*zone)), nil
}

// AdminDeleteDeliveryZone remove uma zona de entrega sem entregas vinculadas.
func (s *Server) AdminDeleteDeliveryZone(ctx context.Context, request oapi.AdminDeleteDeliveryZoneRequestObject) (oapi.AdminDeleteDeliveryZoneResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}

	if err := s.deliveries.DeleteDeliveryZone(ctx, uuid.UUID(request.Id)); err != nil {
		return nil, err
	}

	return oapi.AdminDeleteDeliveryZone204Response{}, nil
}

// AdminListDeliveries lista entregas paginadas aplicando restrição de visibilidade para entregadores.
func (s *Server) AdminListDeliveries(ctx context.Context, request oapi.AdminListDeliveriesRequestObject) (oapi.AdminListDeliveriesResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}

	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não encontrado no contexto")
	}

	var filter service.DeliveryListFilter
	if request.Params.Status != nil {
		parsed, err := domain.ParseDeliveryStatus(string(*request.Params.Status))
		if err != nil {
			return nil, err
		}
		filter.Status = &parsed
	}
	if request.Params.DriverId != nil {
		id := uuid.UUID(*request.Params.DriverId)
		filter.DriverID = &id
	}

	page, pageSize := resolvePaginationParams(request.Params.Page, request.Params.PageSize)
	deliveries, meta, err := s.deliveries.ListDeliveries(ctx, actor.ID, actor.Role, filter, page, pageSize)
	if err != nil {
		return nil, err
	}

	data := make([]oapi.DeliveryResponse, 0, len(deliveries))
	for _, d := range deliveries {
		data = append(data, toOAPIDelivery(d))
	}

	return oapi.AdminListDeliveries200JSONResponse{
		Data: data,
		Meta: toOAPIPaginationMeta(meta),
	}, nil
}

// AdminGetDelivery retorna os detalhes operacionais de uma entrega.
func (s *Server) AdminGetDelivery(ctx context.Context, request oapi.AdminGetDeliveryRequestObject) (oapi.AdminGetDeliveryResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}

	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não encontrado no contexto")
	}

	d, err := s.deliveries.GetDelivery(ctx, actor.ID, actor.Role, uuid.UUID(request.Id))
	if err != nil {
		return nil, err
	}

	return oapi.AdminGetDelivery200JSONResponse(toOAPIDelivery(*d)), nil
}

// AdminAssignDeliveryDriver atribui ou reatribui um entregador à entrega.
func (s *Server) AdminAssignDeliveryDriver(ctx context.Context, request oapi.AdminAssignDeliveryDriverRequestObject) (oapi.AdminAssignDeliveryDriverResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	d, err := s.deliveries.AssignDeliveryDriver(ctx, uuid.UUID(request.Id), uuid.UUID(request.Body.DriverId))
	if err != nil {
		return nil, err
	}

	return oapi.AdminAssignDeliveryDriver200JSONResponse(toOAPIDelivery(*d)), nil
}

// AdminUpdateDeliveryStatus atualiza o status da entrega e sincroniza o pedido vinculado.
func (s *Server) AdminUpdateDeliveryStatus(ctx context.Context, request oapi.AdminUpdateDeliveryStatusRequestObject) (oapi.AdminUpdateDeliveryStatusResponseObject, error) {
	if s.deliveries == nil {
		return nil, domain.NewInternalError("Serviço de entregas não configurado", nil)
	}
	if request.Body == nil {
		return nil, domain.NewValidationError("Corpo da requisição é obrigatório", nil)
	}

	actor, ok := middleware.GetAuthenticatedUser(ctx)
	if !ok {
		return nil, domain.NewUnauthorizedError("Usuário autenticado não encontrado no contexto")
	}

	status, err := domain.ParseDeliveryStatus(string(request.Body.Status))
	if err != nil {
		return nil, err
	}

	d, err := s.deliveries.UpdateDeliveryStatus(ctx, actor.ID, actor.Role, uuid.UUID(request.Id), service.UpdateDeliveryStatusInput{
		Status:        status,
		FailureReason: derefString(request.Body.FailureReason),
	})
	if err != nil {
		return nil, err
	}

	return oapi.AdminUpdateDeliveryStatus200JSONResponse(toOAPIDelivery(*d)), nil
}

func toOAPIDeliveryZone(z domain.DeliveryZone) oapi.DeliveryZoneResponse {
	return oapi.DeliveryZoneResponse{
		Id:               z.ID,
		Neighborhood:     z.Neighborhood,
		CepStart:         z.CEPStart,
		CepEnd:           z.CEPEnd,
		FeeCents:         z.FeeCents,
		EstimatedMinutes: z.EstimatedMinutes,
		Active:           z.Active,
		CreatedAt:        z.CreatedAt,
		UpdatedAt:        z.UpdatedAt,
	}
}

func toOAPIDelivery(d domain.Delivery) oapi.DeliveryResponse {
	var driverID *openapi_types.UUID
	if d.DriverID != nil {
		v := openapi_types.UUID(*d.DriverID)
		driverID = &v
	}
	var zoneID *openapi_types.UUID
	if d.DeliveryZoneID != nil {
		v := openapi_types.UUID(*d.DeliveryZoneID)
		zoneID = &v
	}
	var driverName *string
	if d.DriverName != "" {
		v := d.DriverName
		driverName = &v
	}

	addr := toOAPIDeliveryAddress(&d.AddressSnapshot)
	if addr == nil {
		addr = &oapi.OrderDeliveryAddress{}
	}

	return oapi.DeliveryResponse{
		Id:               d.ID,
		OrderId:          d.OrderID,
		OrderNumber:      d.OrderNumber,
		CustomerName:     d.CustomerName,
		CustomerPhone:    d.CustomerPhone,
		PaymentMethod:    oapi.PaymentMethod(d.PaymentMethod),
		PaymentStatus:    oapi.PaymentStatus(d.PaymentStatus),
		TotalCents:       d.TotalCents,
		ChangeForCents:   d.ChangeForCents,
		DriverId:         driverID,
		DriverName:       driverName,
		DeliveryZoneId:   zoneID,
		AddressSnapshot:  *addr,
		Status:           oapi.DeliveryStatus(d.Status),
		FeeCents:         d.FeeCents,
		EstimatedMinutes: d.EstimatedMinutes,
		FailureReason:    d.FailureReason,
		DispatchedAt:     d.DispatchedAt,
		DeliveredAt:      d.DeliveredAt,
		CreatedAt:        d.CreatedAt,
		UpdatedAt:        d.UpdatedAt,
	}
}

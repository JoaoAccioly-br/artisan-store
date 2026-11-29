package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

// CreateCustomerInput agrupa os dados para cadastro interno de cliente.
type CreateCustomerInput struct {
	Name  string
	Phone string
	Email string
	Notes string
}

// UpdateCustomerInput agrupa os campos editáveis de um cliente.
type UpdateCustomerInput struct {
	Name  *string
	Phone *string
	Email *string
	Notes *string
}

// CreateCustomerAddressInput agrupa os dados para adicionar um endereço a um cliente.
type CreateCustomerAddressInput struct {
	Street       string
	Number       string
	Complement   string
	Neighborhood string
	City         string
	State        string
	ZipCode      string
	Reference    string
	IsDefault    bool
}

// UpdateCustomerAddressInput agrupa os campos editáveis de um endereço de cliente.
type UpdateCustomerAddressInput struct {
	Street       *string
	Number       *string
	Complement   *string
	Neighborhood *string
	City         *string
	State        *string
	ZipCode      *string
	Reference    *string
	IsDefault    *bool
}

// CustomerService concentra cadastro, endereços, histórico de pedidos e anonimização LGPD de cliente.
type CustomerService struct {
	queries sqlc.Querier
	runInTx orderTxRunner
	log     *slog.Logger
	nowFunc func() time.Time
}

// NewCustomerService constrói uma instância de CustomerService validando suas dependências.
func NewCustomerService(pool *pgxpool.Pool, log *slog.Logger) (*CustomerService, error) {
	if pool == nil {
		return nil, errors.New("customer service requires database pool")
	}
	return newCustomerServiceWithQuerier(
		sqlc.New(pool),
		func(ctx context.Context, fn func(q sqlc.Querier) error) error {
			return repository.WithTx(ctx, pool, func(q *sqlc.Queries) error {
				return fn(q)
			})
		},
		log,
	), nil
}

func newCustomerServiceWithQuerier(queries sqlc.Querier, runInTx orderTxRunner, log *slog.Logger) *CustomerService {
	if log == nil {
		log = slog.Default()
	}
	return &CustomerService{
		queries: queries,
		runInTx: runInTx,
		log:     log,
		nowFunc: time.Now,
	}
}

// ListCustomers lista cadastros de cliente paginados com filtro textual opcional.
func (s *CustomerService) ListCustomers(
	ctx context.Context,
	search *string,
	includeAnonymized bool,
	page, pageSize int,
) ([]domain.Customer, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	var searchParam pgtype.Text
	if search != nil {
		trimmed := strings.TrimSpace(*search)
		if trimmed != "" {
			searchParam = pgtype.Text{String: trimmed, Valid: true}
		}
	}

	total, err := s.queries.CountCustomers(ctx, sqlc.CountCustomersParams{
		IncludeAnonymized: includeAnonymized,
		Search:            searchParam,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar cadastros de cliente", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListCustomers(ctx, sqlc.ListCustomersParams{
		IncludeAnonymized: includeAnonymized,
		Search:            searchParam,
		Limit:             int32(pageSize),
		Offset:            offset,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar cadastros de cliente", err)
	}

	out := make([]domain.Customer, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLCCustomer(r, nil))
	}
	return out, domain.NewPaginationMeta(page, pageSize, total), nil
}

// CreateCustomer cadastra um novo cliente validando unicidade de telefone/e-mail entre cadastros ativos.
func (s *CustomerService) CreateCustomer(ctx context.Context, input CreateCustomerInput) (*domain.Customer, error) {
	name := strings.TrimSpace(input.Name)
	phone := strings.TrimSpace(input.Phone)
	email := strings.TrimSpace(input.Email)
	notes := strings.TrimSpace(input.Notes)

	if err := validateCustomerFields(name, phone, email); err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, domain.NewInternalError("Erro ao gerar identificador do cliente", err)
	}

	row, err := s.queries.CreateCustomer(ctx, sqlc.CreateCustomerParams{
		ID:    id,
		Name:  name,
		Phone: phone,
		Email: email,
		Notes: notes,
	})
	if err != nil {
		if isPGUniqueViolation(err) {
			return nil, domain.NewConflictError("Já existe um cliente ativo com este telefone ou e-mail")
		}
		return nil, domain.NewInternalError("Erro ao cadastrar cliente", err)
	}

	c := mapSQLCCustomer(row, []domain.CustomerAddress{})
	return &c, nil
}

// GetCustomer busca detalhes de um cliente e seus endereços salvos.
func (s *CustomerService) GetCustomer(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error) {
	row, err := s.queries.GetCustomerByID(ctx, customerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Cliente não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar cliente", err)
	}

	addrRows, err := s.queries.ListCustomerAddresses(ctx, customerID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao carregar endereços do cliente", err)
	}

	addrs := make([]domain.CustomerAddress, 0, len(addrRows))
	for _, ar := range addrRows {
		addrs = append(addrs, mapSQLCCustomerAddress(ar))
	}

	c := mapSQLCCustomer(row, addrs)
	return &c, nil
}

// UpdateCustomer altera dados cadastrais de um cliente não anonimizado.
func (s *CustomerService) UpdateCustomer(ctx context.Context, customerID uuid.UUID, input UpdateCustomerInput) (*domain.Customer, error) {
	var updated domain.Customer

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		cur, err := q.GetCustomerByIDForUpdate(ctx, customerID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Cliente não encontrado")
			}
			return domain.NewInternalError("Erro ao bloquear cliente para atualização", err)
		}
		if cur.AnonymizedAt.Valid {
			return domain.NewConflictError("Cliente anonimizado não pode ser alterado")
		}

		name := cur.Name
		if input.Name != nil {
			name = strings.TrimSpace(*input.Name)
		}
		phone := cur.Phone
		if input.Phone != nil {
			phone = strings.TrimSpace(*input.Phone)
		}
		email := cur.Email
		if input.Email != nil {
			email = strings.TrimSpace(*input.Email)
		}
		notes := cur.Notes
		if input.Notes != nil {
			notes = strings.TrimSpace(*input.Notes)
		}

		if valErr := validateCustomerFields(name, phone, email); valErr != nil {
			return valErr
		}

		saved, updErr := q.UpdateCustomer(ctx, sqlc.UpdateCustomerParams{
			ID:    customerID,
			Name:  name,
			Phone: phone,
			Email: email,
			Notes: notes,
		})
		if updErr != nil {
			if isPGUniqueViolation(updErr) {
				return domain.NewConflictError("Já existe outro cliente ativo com este telefone ou e-mail")
			}
			return domain.NewInternalError("Erro ao atualizar cliente", updErr)
		}

		updated = mapSQLCCustomer(saved, nil)
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return &updated, nil
}

// ListCustomerOrders retorna o histórico paginado de pedidos de um cliente.
func (s *CustomerService) ListCustomerOrders(
	ctx context.Context,
	customerID uuid.UUID,
	page, pageSize int,
) ([]domain.Order, domain.PaginationMeta, error) {
	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	if _, getErr := s.queries.GetCustomerByID(ctx, customerID); getErr != nil {
		if errors.Is(getErr, pgx.ErrNoRows) {
			return nil, domain.PaginationMeta{}, domain.NewNotFoundError("Cliente não encontrado")
		}
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao consultar cliente", getErr)
	}

	total, err := s.queries.CountOrdersByCustomerID(ctx, pgtype.UUID{Bytes: customerID, Valid: true})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao contar pedidos do cliente", err)
	}

	offset, err := calcPaginationOffset(page, pageSize)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}

	rows, err := s.queries.ListOrdersByCustomerID(ctx, sqlc.ListOrdersByCustomerIDParams{
		CustomerID: pgtype.UUID{Bytes: customerID, Valid: true},
		Limit:      int32(pageSize),
		Offset:     offset,
	})
	if err != nil {
		return nil, domain.PaginationMeta{}, domain.NewInternalError("Erro ao listar pedidos do cliente", err)
	}

	orders, err := enrichOrdersBatch(ctx, s.queries, rows)
	if err != nil {
		return nil, domain.PaginationMeta{}, err
	}
	return orders, domain.NewPaginationMeta(page, pageSize, total), nil
}

// AnonymizeCustomer anonimiza dados pessoais do cliente e pedidos vinculados conforme a LGPD,
// preservando bairro/cidade/UF/CEP e valores financeiros históricos para relatórios. Idempotente.
func (s *CustomerService) AnonymizeCustomer(ctx context.Context, customerID uuid.UUID) (*domain.Customer, error) {
	now := s.nowFunc().UTC()
	var result domain.Customer

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		cur, err := q.GetCustomerByIDForUpdate(ctx, customerID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Cliente não encontrado")
			}
			return domain.NewInternalError("Erro ao bloquear cliente para anonimização", err)
		}

		if cur.AnonymizedAt.Valid {
			result = mapSQLCCustomer(cur, []domain.CustomerAddress{})
			return nil
		}

		anonRow, err := q.AnonymizeCustomerByID(ctx, sqlc.AnonymizeCustomerByIDParams{
			ID:           customerID,
			Name:         domain.AnonymizedCustomerName,
			AnonymizedAt: pgtype.Timestamptz{Time: now, Valid: true},
		})
		if err != nil {
			return domain.NewInternalError("Erro ao anonimizar cliente", err)
		}

		if err := q.DeleteCustomerAddressesByCustomerID(ctx, customerID); err != nil {
			return domain.NewInternalError("Erro ao remover endereços do cliente", err)
		}

		custUUID := pgtype.UUID{Bytes: customerID, Valid: true}
		if err := q.ScrubOrderCustomerPIIByCustomerID(ctx, sqlc.ScrubOrderCustomerPIIByCustomerIDParams{
			CustomerID:   custUUID,
			CustomerName: domain.AnonymizedCustomerName,
		}); err != nil {
			return domain.NewInternalError("Erro ao anonimizar dados pessoais nos pedidos do cliente", err)
		}

		if err := q.ScrubDeliveryAddressSnapshotByCustomerID(ctx, custUUID); err != nil {
			return domain.NewInternalError("Erro ao anonimizar endereços nas entregas do cliente", err)
		}

		result = mapSQLCCustomer(anonRow, []domain.CustomerAddress{})
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	s.log.Info("customer anonymized per LGPD", slog.String("customer_id", customerID.String()))
	return &result, nil
}

// ListCustomerAddresses lista todos os endereços salvos de um cliente.
func (s *CustomerService) ListCustomerAddresses(ctx context.Context, customerID uuid.UUID) ([]domain.CustomerAddress, error) {
	if _, err := s.queries.GetCustomerByID(ctx, customerID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("Cliente não encontrado")
		}
		return nil, domain.NewInternalError("Erro ao buscar cliente", err)
	}

	rows, err := s.queries.ListCustomerAddresses(ctx, customerID)
	if err != nil {
		return nil, domain.NewInternalError("Erro ao listar endereços do cliente", err)
	}

	out := make([]domain.CustomerAddress, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLCCustomerAddress(r))
	}
	return out, nil
}

// CreateCustomerAddress adiciona um novo endereço ao cliente, garantindo no máximo um endereço padrão.
func (s *CustomerService) CreateCustomerAddress(
	ctx context.Context,
	customerID uuid.UUID,
	input CreateCustomerAddressInput,
) (*domain.CustomerAddress, error) {
	street := strings.TrimSpace(input.Street)
	number := strings.TrimSpace(input.Number)
	complement := strings.TrimSpace(input.Complement)
	neighborhood := strings.TrimSpace(input.Neighborhood)
	city := strings.TrimSpace(input.City)
	state := strings.ToUpper(strings.TrimSpace(input.State))
	reference := strings.TrimSpace(input.Reference)

	zipDigits, err := validateAddressFields(street, number, neighborhood, city, state, input.ZipCode)
	if err != nil {
		return nil, err
	}

	var created domain.CustomerAddress
	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		cust, custErr := q.GetCustomerByIDForUpdate(ctx, customerID)
		if custErr != nil {
			if errors.Is(custErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Cliente não encontrado")
			}
			return domain.NewInternalError("Erro ao consultar cliente", custErr)
		}
		if cust.AnonymizedAt.Valid {
			return domain.NewConflictError("Cliente anonimizado não pode receber novos endereços")
		}

		if input.IsDefault {
			if clearErr := q.ClearDefaultCustomerAddress(ctx, customerID); clearErr != nil {
				return domain.NewInternalError("Erro ao atualizar endereço padrão anterior", clearErr)
			}
		}

		addrID, idErr := uuid.NewV7()
		if idErr != nil {
			return domain.NewInternalError("Erro ao gerar identificador do endereço", idErr)
		}

		row, insErr := q.CreateCustomerAddress(ctx, sqlc.CreateCustomerAddressParams{
			ID:           addrID,
			CustomerID:   customerID,
			Street:       street,
			Number:       number,
			Complement:   complement,
			Neighborhood: neighborhood,
			City:         city,
			State:        state,
			ZipCode:      zipDigits,
			Reference:    reference,
			IsDefault:    input.IsDefault,
		})
		if insErr != nil {
			return domain.NewInternalError("Erro ao cadastrar endereço do cliente", insErr)
		}

		created = mapSQLCCustomerAddress(row)
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return &created, nil
}

// UpdateCustomerAddress altera um endereço existente do cliente, mantendo unicidade de is_default.
func (s *CustomerService) UpdateCustomerAddress(
	ctx context.Context,
	customerID, addressID uuid.UUID,
	input UpdateCustomerAddressInput,
) (*domain.CustomerAddress, error) {
	var updated domain.CustomerAddress

	txErr := s.runInTx(ctx, func(q sqlc.Querier) error {
		cust, custErr := q.GetCustomerByIDForUpdate(ctx, customerID)
		if custErr != nil {
			if errors.Is(custErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Cliente não encontrado")
			}
			return domain.NewInternalError("Erro ao consultar cliente", custErr)
		}
		if cust.AnonymizedAt.Valid {
			return domain.NewConflictError("Cliente anonimizado não pode ter endereços alterados")
		}

		cur, addrErr := q.GetCustomerAddressByID(ctx, sqlc.GetCustomerAddressByIDParams{
			ID:         addressID,
			CustomerID: customerID,
		})
		if addrErr != nil {
			if errors.Is(addrErr, pgx.ErrNoRows) {
				return domain.NewNotFoundError("Endereço não encontrado")
			}
			return domain.NewInternalError("Erro ao buscar endereço do cliente", addrErr)
		}

		street := cur.Street
		if input.Street != nil {
			street = strings.TrimSpace(*input.Street)
		}
		number := cur.Number
		if input.Number != nil {
			number = strings.TrimSpace(*input.Number)
		}
		complement := cur.Complement
		if input.Complement != nil {
			complement = strings.TrimSpace(*input.Complement)
		}
		neighborhood := cur.Neighborhood
		if input.Neighborhood != nil {
			neighborhood = strings.TrimSpace(*input.Neighborhood)
		}
		city := cur.City
		if input.City != nil {
			city = strings.TrimSpace(*input.City)
		}
		state := cur.State
		if input.State != nil {
			state = strings.ToUpper(strings.TrimSpace(*input.State))
		}
		rawZip := cur.ZipCode
		if input.ZipCode != nil {
			rawZip = *input.ZipCode
		}
		reference := cur.Reference
		if input.Reference != nil {
			reference = strings.TrimSpace(*input.Reference)
		}
		isDefault := cur.IsDefault
		if input.IsDefault != nil {
			isDefault = *input.IsDefault
		}

		zipDigits, valErr := validateAddressFields(street, number, neighborhood, city, state, rawZip)
		if valErr != nil {
			return valErr
		}

		if isDefault && !cur.IsDefault {
			if clearErr := q.ClearDefaultCustomerAddress(ctx, customerID); clearErr != nil {
				return domain.NewInternalError("Erro ao atualizar endereço padrão anterior", clearErr)
			}
		}

		saved, updErr := q.UpdateCustomerAddress(ctx, sqlc.UpdateCustomerAddressParams{
			ID:           addressID,
			CustomerID:   customerID,
			Street:       street,
			Number:       number,
			Complement:   complement,
			Neighborhood: neighborhood,
			City:         city,
			State:        state,
			ZipCode:      zipDigits,
			Reference:    reference,
			IsDefault:    isDefault,
		})
		if updErr != nil {
			return domain.NewInternalError("Erro ao atualizar endereço do cliente", updErr)
		}

		updated = mapSQLCCustomerAddress(saved)
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	return &updated, nil
}

// DeleteCustomerAddress remove um endereço vinculado a um cliente.
func (s *CustomerService) DeleteCustomerAddress(ctx context.Context, customerID, addressID uuid.UUID) error {
	if _, err := s.queries.GetCustomerByID(ctx, customerID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NewNotFoundError("Cliente não encontrado")
		}
		return domain.NewInternalError("Erro ao buscar cliente", err)
	}

	deleted, err := s.queries.DeleteCustomerAddress(ctx, sqlc.DeleteCustomerAddressParams{
		ID:         addressID,
		CustomerID: customerID,
	})
	if err != nil {
		return domain.NewInternalError("Erro ao remover endereço do cliente", err)
	}
	if deleted == 0 {
		return domain.NewNotFoundError("Endereço não encontrado")
	}
	return nil
}

func resolveOrCreatePublicCustomerTx(ctx context.Context, q sqlc.Querier, name, phone, email string) (uuid.UUID, error) {
	phoneDigits := domain.NormalizePhoneDigits(phone)
	trimmedEmail := strings.TrimSpace(email)

	if id, found, err := lookupActiveCustomerByPhoneOrEmail(ctx, q, phoneDigits, trimmedEmail); err != nil {
		return uuid.Nil, err
	} else if found {
		return id, nil
	}

	custID, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, domain.NewInternalError("Erro ao gerar identificador do cliente", err)
	}
	created, err := q.CreateCustomerIfNotExists(ctx, sqlc.CreateCustomerIfNotExistsParams{
		ID:    custID,
		Name:  strings.TrimSpace(name),
		Phone: strings.TrimSpace(phone),
		Email: trimmedEmail,
		Notes: "",
	})
	if err == nil {
		return created.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, domain.NewInternalError("Erro ao registrar cliente do pedido", err)
	}

	// Outra transação concorrente criou o cliente ativo com o mesmo telefone ou e-mail; re-consulta após o commit dela.
	if id, found, lookupErr := lookupActiveCustomerByPhoneOrEmail(ctx, q, phoneDigits, trimmedEmail); lookupErr != nil {
		return uuid.Nil, lookupErr
	} else if found {
		return id, nil
	}

	return uuid.Nil, domain.NewInternalError("Erro ao resolver cliente concorrente do pedido", err)
}

func lookupActiveCustomerByPhoneOrEmail(
	ctx context.Context,
	q sqlc.Querier,
	phoneDigits, trimmedEmail string,
) (uuid.UUID, bool, error) {
	if phoneDigits != "" {
		existing, err := q.GetActiveCustomerByNormalizedPhone(ctx, phoneDigits)
		if err == nil {
			return existing.ID, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, false, domain.NewInternalError("Erro ao consultar cliente por telefone", err)
		}
	}

	if trimmedEmail != "" {
		existing, err := q.GetActiveCustomerByEmail(ctx, trimmedEmail)
		if err == nil {
			return existing.ID, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, false, domain.NewInternalError("Erro ao consultar cliente por e-mail", err)
		}
	}

	return uuid.Nil, false, nil
}

func validateCustomerFields(name, phone, email string) error {
	details := make(map[string]any)
	if utf8.RuneCountInString(name) < 2 {
		details["name"] = "nome deve ter pelo menos 2 caracteres"
	}
	if phone != "" && len(domain.NormalizePhoneDigits(phone)) < 8 {
		details["phone"] = "telefone deve conter ao menos 8 dígitos"
	}
	if email != "" && !isValidOptionalEmail(email) {
		details["email"] = "formato de e-mail inválido"
	}
	if len(details) > 0 {
		return domain.NewValidationError("Dados do cliente inválidos", details)
	}
	return nil
}

func validateAddressFields(street, number, neighborhood, city, state, rawZip string) (string, error) {
	details := make(map[string]any)
	if utf8.RuneCountInString(street) < 2 {
		details["street"] = "rua é obrigatória"
	}
	if number == "" {
		details["number"] = "número é obrigatório"
	}
	if utf8.RuneCountInString(neighborhood) < 2 {
		details["neighborhood"] = "bairro é obrigatório"
	}
	if utf8.RuneCountInString(city) < 2 {
		details["city"] = "cidade é obrigatória"
	}
	if len(state) != 2 {
		details["state"] = "UF deve ter 2 letras"
	}
	zipDigits, zipErr := domain.NormalizeCEP(rawZip)
	if zipErr != nil {
		details["zip_code"] = "CEP deve conter exatamente 8 dígitos"
	}
	if len(details) > 0 {
		return "", domain.NewValidationError("Dados de endereço inválidos", details)
	}
	return zipDigits, nil
}

func mapSQLCCustomer(row sqlc.Customer, addresses []domain.CustomerAddress) domain.Customer {
	if addresses == nil {
		addresses = []domain.CustomerAddress{}
	}
	return domain.Customer{
		ID:           row.ID,
		Name:         row.Name,
		Phone:        row.Phone,
		Email:        row.Email,
		Notes:        row.Notes,
		AnonymizedAt: pgTimestamptzToPtr(row.AnonymizedAt),
		Addresses:    addresses,
		CreatedAt:    row.CreatedAt.UTC(),
		UpdatedAt:    row.UpdatedAt.UTC(),
	}
}

func mapSQLCCustomerAddress(row sqlc.CustomerAddress) domain.CustomerAddress {
	return domain.CustomerAddress{
		ID:           row.ID,
		CustomerID:   row.CustomerID,
		Street:       row.Street,
		Number:       row.Number,
		Complement:   row.Complement,
		Neighborhood: row.Neighborhood,
		City:         row.City,
		State:        row.State,
		ZipCode:      row.ZipCode,
		Reference:    row.Reference,
		IsDefault:    row.IsDefault,
		CreatedAt:    row.CreatedAt.UTC(),
		UpdatedAt:    row.UpdatedAt.UTC(),
	}
}

func isPGUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode
}

package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/joao-accioly/artisan-store/api/internal/config"
	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
	"github.com/joao-accioly/artisan-store/api/internal/security"
)

const (
	seedAdminAdvisoryLockKey int64 = 732910482
	exampleSeedPassword            = "Admin#123456"
)

// SeedAdmin cria o primeiro usuário administrador caso a tabela users esteja vazia
// e as credenciais de seed tenham sido fornecidas na configuração.
// Usa pg_advisory_xact_lock para serializar réplicas concorrentes durante o boot.
func SeedAdmin(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config, hasher security.PasswordHasher, log *slog.Logger) error {
	email := strings.ToLower(strings.TrimSpace(cfg.SeedAdminEmail))
	password := cfg.SeedAdminPassword

	if email == "" && password == "" {
		return nil
	}
	if email == "" || password == "" {
		if log != nil {
			log.Warn("seed admin skipped: both SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD must be provided together")
		}
		return nil
	}

	// Fast path: evita validação/custo de Argon2id quando a base já possui usuários cadastrados.
	initialCount, err := sqlc.New(pool).CountUsers(ctx)
	if err != nil {
		return fmt.Errorf("count users for seed: %w", err)
	}
	if initialCount > 0 {
		return nil
	}

	if !isValidSeedEmail(email) {
		return fmt.Errorf("invalid SEED_ADMIN_EMAIL: malformed email address")
	}
	if len(strings.TrimSpace(password)) < 8 || len(password) > security.MaxPasswordBytes {
		return fmt.Errorf("invalid SEED_ADMIN_PASSWORD: must be between 8 and %d characters", security.MaxPasswordBytes)
	}
	if cfg.IsProduction() && password == exampleSeedPassword {
		return fmt.Errorf("invalid SEED_ADMIN_PASSWORD: default example password cannot be used in production")
	}

	name := strings.TrimSpace(cfg.SeedAdminName)
	if name == "" {
		name = "Administrador"
	}

	// Gera o hash Argon2id fora da transação para não segurar advisory lock durante CPU-bound hashing.
	hash, err := hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash seed admin password: %w", err)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("generate seed admin uuid: %w", err)
	}

	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin seed admin tx: %w", err)
	}
	defer func() {
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if rbErr := tx.Rollback(rbCtx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) && log != nil {
			log.Warn("seed admin rollback failed", slog.String("error", rbErr.Error()))
		}
	}()

	if _, lockErr := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", seedAdminAdvisoryLockKey); lockErr != nil {
		return fmt.Errorf("acquire seed admin advisory lock: %w", lockErr)
	}

	q := sqlc.New(tx)
	count, err := q.CountUsers(ctx)
	if err != nil {
		return fmt.Errorf("count users under seed lock: %w", err)
	}
	if count > 0 {
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit seed admin noop tx: %w", err)
		}
		return nil
	}

	if _, err := q.CreateUser(ctx, sqlc.CreateUserParams{
		ID:           id,
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         string(domain.RoleAdmin),
		Active:       true,
	}); err != nil {
		return fmt.Errorf("create seed admin user: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed admin tx: %w", err)
	}

	if log != nil {
		log.Info("seed admin user created", slog.String("email", email))
	}
	return nil
}

func isValidSeedEmail(email string) bool {
	if email == "" || len(email) > 254 || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return parsed.Address == email && strings.Contains(email, ".")
}

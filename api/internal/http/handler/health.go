package handler

import (
	"context"
	"time"

	"github.com/joao-accioly/artisan-store/api/internal/domain"
	"github.com/joao-accioly/artisan-store/api/internal/http/oapi"
)

// GetHealthz verifica a saúde da API e a conectividade com o PostgreSQL.
func (s *Server) GetHealthz(ctx context.Context, _ oapi.GetHealthzRequestObject) (oapi.GetHealthzResponseObject, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if s.db == nil {
		return oapi.GetHealthz503JSONResponse{
			Error: oapi.ErrorDetail{
				Code:    string(domain.CodeServiceUnavailable),
				Message: "Banco de dados não inicializado",
				Details: &map[string]any{"database": string(oapi.Down)},
			},
		}, nil
	}

	if err := s.db.Ping(pingCtx); err != nil {
		return oapi.GetHealthz503JSONResponse{
			Error: oapi.ErrorDetail{
				Code:    string(domain.CodeServiceUnavailable),
				Message: "Banco de dados indisponível",
				Details: &map[string]any{"database": string(oapi.Down)},
			},
		}, nil
	}

	return oapi.GetHealthz200JSONResponse{
		Status:    oapi.Ok,
		Database:  oapi.Up,
		Timestamp: time.Now().UTC(),
	}, nil
}

// GetReadyz verifica se a API está pronta para receber tráfego (fora de shutdown e com banco ativo).
func (s *Server) GetReadyz(ctx context.Context, _ oapi.GetReadyzRequestObject) (oapi.GetReadyzResponseObject, error) {
	if s.isReady != nil && !s.isReady() {
		return oapi.GetReadyz503JSONResponse{
			Error: oapi.ErrorDetail{
				Code:    string(domain.CodeServiceUnavailable),
				Message: "API em processo de encerramento",
				Details: &map[string]any{"draining": true},
			},
		}, nil
	}

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if s.db == nil {
		return oapi.GetReadyz503JSONResponse{
			Error: oapi.ErrorDetail{
				Code:    string(domain.CodeServiceUnavailable),
				Message: "Banco de dados não inicializado",
				Details: &map[string]any{"database": string(oapi.Down)},
			},
		}, nil
	}

	if err := s.db.Ping(pingCtx); err != nil {
		return oapi.GetReadyz503JSONResponse{
			Error: oapi.ErrorDetail{
				Code:    string(domain.CodeServiceUnavailable),
				Message: "Banco de dados indisponível",
				Details: &map[string]any{"database": string(oapi.Down)},
			},
		}, nil
	}

	return oapi.GetReadyz200JSONResponse{
		Status:    oapi.Ok,
		Database:  oapi.Up,
		Timestamp: time.Now().UTC(),
	}, nil
}

#!/usr/bin/env bash
set -euo pipefail

# Verifica cobertura mínima da camada de serviços da API (>= 70% por padrão).
# Executa toda a suíte da API instrumentando api/internal/service para incluir tanto
# testes unitários quanto testes de integração end-to-end que exercitam os services.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_DIR="${ROOT_DIR}/api"
MIN_COVERAGE="${MIN_SERVICE_COVERAGE:-70.0}"

if ! [[ "${MIN_COVERAGE}" =~ ^[0-9]+(\.[0-9]+)?$ ]]; then
  echo "ERRO: MIN_SERVICE_COVERAGE inválido: '${MIN_COVERAGE}' (use número decimal como 70.0)." >&2
  exit 1
fi

CLEANUP_COVER=0
if [ -n "${COVER_PROFILE:-}" ]; then
  COVER_FILE="${COVER_PROFILE}"
else
  COVER_FILE="$(mktemp "${TMPDIR:-/tmp}/artisan-service-coverage.XXXXXX.out")"
  CLEANUP_COVER=1
fi

cleanup() {
  if [ "${CLEANUP_COVER}" -eq 1 ]; then
    rm -f "${COVER_FILE}"
  fi
}
trap cleanup EXIT

cd "${API_DIR}"

echo "==> Executando testes da API com -race e medindo cobertura em ./internal/service/..."
# shellcheck disable=SC2086
go test -race -covermode=atomic -coverprofile="${COVER_FILE}" -coverpkg=./internal/service/... ${GO_TEST_ARGS:-./...}

echo ""
echo "==> Resumo de cobertura em internal/service:"
COVER_SUMMARY="$(LC_ALL=C go tool cover -func="${COVER_FILE}")"
TOTAL_LINE="$(printf '%s\n' "${COVER_SUMMARY}" | grep '^total:' || true)"
printf '%s\n' "${TOTAL_LINE}"
TOTAL_PCT="$(printf '%s\n' "${TOTAL_LINE}" | awk '{gsub(/%/, "", $3); print $3}')"

if ! [[ "${TOTAL_PCT}" =~ ^[0-9]+(\.[0-9]+)?$ ]]; then
  echo "ERRO: não foi possível extrair o percentual total de cobertura de ${COVER_FILE}." >&2
  exit 1
fi

echo "==> Cobertura total em internal/service: ${TOTAL_PCT}% (mínimo exigido: ${MIN_COVERAGE}%)"

PASS="$(LC_ALL=C awk -v actual="${TOTAL_PCT}" -v min="${MIN_COVERAGE}" 'BEGIN { print (actual + 0 >= min + 0) ? "1" : "0" }')"
if [ "${PASS}" != "1" ]; then
  echo "FALHA: cobertura em internal/service (${TOTAL_PCT}%) abaixo do mínimo de ${MIN_COVERAGE}%." >&2
  exit 1
fi

echo "OK: cobertura em internal/service atinge o mínimo exigido (>= ${MIN_COVERAGE}%)."


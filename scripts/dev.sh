#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# Sobe o ambiente de desenvolvimento completo em um único comando:
#   1. PostgreSQL (Docker Compose) com espera ativa até ficar saudável
#   2. API Central Go (http://localhost:8080)
#   3. Loja Online Nuxt 3 (http://localhost:3000)
# Para abrir o app Desktop nativo (Wails v2), execute `make dev-desktop` em outro terminal.
# ==============================================================================

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

if [ ! -f .env ]; then
  echo "==> Arquivo .env não encontrado; criando a partir de .env.example..."
  cp .env.example .env
fi

# Lê uma chave do .env sem usar `source`/`eval` (suporta valores com espaços não escapados).
read_dotenv_var() {
  local key="$1"
  local file="${2:-.env}"
  [ -f "${file}" ] || return 0
  local line="" value=""
  while IFS= read -r line || [ -n "${line}" ]; do
    line="${line%$'\r'}"
    case "${line}" in
      "${key}="*)
        value="${line#*=}"
        ;;
    esac
  done < "${file}"
  if [ "${#value}" -ge 2 ]; then
    case "${value}" in
      \"*\") value="${value#\"}" ; value="${value%\"}" ;;
      \'*\') value="${value#\'}" ; value="${value%\'}" ;;
    esac
  fi
  printf '%s' "${value}"
}

if [ -z "${POSTGRES_USER:-}" ]; then
  POSTGRES_USER="$(read_dotenv_var POSTGRES_USER .env)"
fi
if [ -z "${POSTGRES_DB:-}" ]; then
  POSTGRES_DB="$(read_dotenv_var POSTGRES_DB .env)"
fi
if [ -z "${API_PORT:-}" ]; then
  API_PORT="$(read_dotenv_var API_PORT .env)"
fi
POSTGRES_USER="${POSTGRES_USER:-doceria}"
POSTGRES_DB="${POSTGRES_DB:-doceria}"
API_PORT="${API_PORT:-8080}"

echo "==> Subindo PostgreSQL via docker compose..."
docker compose up -d postgres

echo "==> Aguardando PostgreSQL ficar pronto (user=${POSTGRES_USER}, db=${POSTGRES_DB})..."
for attempt in $(seq 1 30); do
  if docker compose exec -T postgres pg_isready -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" >/dev/null 2>&1; then
    break
  fi
  if [ "${attempt}" -eq 30 ]; then
    echo "ERRO: PostgreSQL não respondeu após 30 tentativas." >&2
    exit 1
  fi
  sleep 1
done

API_PID=""
WEB_PID=""
CLEANED_UP=0

prefix_stream() {
  local prefix="$1"
  local line=""
  while IFS= read -r line || [ -n "${line}" ]; do
    printf '[%s] %s\n' "${prefix}" "${line}"
  done
}

terminate_tree() {
  local pid="$1"
  [ -n "${pid}" ] || return 0
  # Cada processo de serviço inicia em seu próprio process group (set -m),
  # permitindo encerrar go run/servidor compilado e npm/nuxt filhos de uma vez.
  kill -TERM -- "-${pid}" 2>/dev/null || kill -TERM "${pid}" 2>/dev/null || true
}

force_kill_tree() {
  local pid="$1"
  [ -n "${pid}" ] || return 0
  kill -KILL -- "-${pid}" 2>/dev/null || kill -KILL "${pid}" 2>/dev/null || true
}

cleanup() {
  if [ "${CLEANED_UP}" -eq 1 ]; then
    return 0
  fi
  CLEANED_UP=1
  trap - INT TERM EXIT

  if [ -n "${API_PID}" ] || [ -n "${WEB_PID}" ]; then
    echo ""
    echo "==> Encerrando API e Web Storefront..."
    terminate_tree "${WEB_PID}"
    terminate_tree "${API_PID}"

    local i alive
    for i in 1 2 3 4 5 6 7 8 9 10; do
      alive=0
      if [ -n "${API_PID}" ] && kill -0 "${API_PID}" 2>/dev/null; then alive=1; fi
      if [ -n "${WEB_PID}" ] && kill -0 "${WEB_PID}" 2>/dev/null; then alive=1; fi
      [ "${alive}" -eq 0 ] && break
      sleep 0.5
    done

    if [ -n "${API_PID}" ] && kill -0 "${API_PID}" 2>/dev/null; then
      force_kill_tree "${API_PID}"
    fi
    if [ -n "${WEB_PID}" ] && kill -0 "${WEB_PID}" 2>/dev/null; then
      force_kill_tree "${WEB_PID}"
    fi
    wait 2>/dev/null || true
  fi
}

on_int() {
  cleanup
  exit 130
}

on_term() {
  cleanup
  exit 143
}

trap on_int INT
trap on_term TERM
trap cleanup EXIT

echo "==> Iniciando API Go (http://localhost:${API_PORT}) e Loja Nuxt (http://localhost:3000)..."
echo "    Dica: para abrir o app Desktop Wails v2, rode 'make dev-desktop' em outro terminal."
echo ""

# Habilita job control para isolar cada serviço no seu próprio process group (PGID == PID)
# e usa process substitution (> >(...)) para que $! aponte para o processo real, não para um pipe.
set -m
(
  cd "${ROOT_DIR}/api"
  exec go run ./cmd/server
) > >(prefix_stream api) 2>&1 &
API_PID=$!

(
  cd "${ROOT_DIR}/web"
  exec npm run dev
) > >(prefix_stream web) 2>&1 &
WEB_PID=$!
set +m

# Encerra ambos os processos caso um deles finalize (compatível com Bash 3.2+ e 5.1+).
EXIT_CODE=0
if [ "${BASH_VERSINFO[0]}" -gt 5 ] || { [ "${BASH_VERSINFO[0]}" -eq 5 ] && [ "${BASH_VERSINFO[1]}" -ge 1 ]; }; then
  wait -n "${API_PID}" "${WEB_PID}" || EXIT_CODE=$?
else
  while kill -0 "${API_PID}" 2>/dev/null && kill -0 "${WEB_PID}" 2>/dev/null; do
    sleep 0.5
  done
  if ! kill -0 "${API_PID}" 2>/dev/null; then
    wait "${API_PID}" || EXIT_CODE=$?
  else
    wait "${WEB_PID}" || EXIT_CODE=$?
  fi
fi

exit "${EXIT_CODE}"

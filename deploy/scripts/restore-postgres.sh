#!/bin/sh
set -eu

# ==============================================================================
# Rotina de restauração segura de backup PostgreSQL (.dump formato custom)
# Uso:
#   ./deploy/scripts/restore-postgres.sh /caminho/arquivo.dump [--yes]
# ==============================================================================

usage() {
  echo "Uso: $0 <caminho-do-arquivo.dump> [--yes]" >&2
  exit 1
}

[ "$#" -ge 1 ] || usage

DUMP_FILE="$1"
AUTO_CONFIRM="${2:-}"

if [ ! -f "${DUMP_FILE}" ]; then
  echo "ERRO: arquivo de backup não encontrado: ${DUMP_FILE}" >&2
  exit 1
fi

CHECKSUM_FILE="${DUMP_FILE}.sha256"
if [ -f "${CHECKSUM_FILE}" ] && command -v sha256sum >/dev/null 2>&1; then
  echo "==> Verificando integridade SHA-256..."
  (cd "$(dirname "${DUMP_FILE}")" && sha256sum -c "$(basename "${CHECKSUM_FILE}")")
fi

echo "==> Validando estrutura do dump com pg_restore --list..."
pg_restore --list "${DUMP_FILE}" >/dev/null

if [ "${AUTO_CONFIRM}" != "--yes" ]; then
  printf "ATENÇÃO: esta operação sobrescreverá objetos no banco de destino. Digite 'RESTORE' para continuar: "
  read -r ANSWER
  if [ "${ANSWER}" != "RESTORE" ]; then
    echo "Operação cancelada pelo usuário." >&2
    exit 1
  fi
fi

echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] Iniciando restauração a partir de ${DUMP_FILE}..."

if [ -n "${DATABASE_URL:-}" ]; then
  pg_restore --clean --if-exists --no-owner --no-privileges --single-transaction --dbname="${DATABASE_URL}" "${DUMP_FILE}"
else
  pg_restore --clean --if-exists --no-owner --no-privileges --single-transaction --dbname="${PGDATABASE:-doceria}" "${DUMP_FILE}"
fi

echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] Restauração concluída com sucesso."

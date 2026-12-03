#!/bin/sh
set -eu

# ==============================================================================
# Rotina de backup lógico do PostgreSQL (pg_dump formato custom comprimido)
# Compatível com POSIX sh (funciona no container postgres:16-alpine e em hosts Linux).
#
# Variáveis suportadas:
#   DATABASE_URL ou PGHOST/PGPORT/PGUSER/PGPASSWORD/PGDATABASE
#   BACKUP_DIR             Diretório local de destino (padrão: ./backups)
#   BACKUP_RETENTION_DAYS  Dias de retenção local (padrão: 14)
#   BACKUP_S3_URI          Destino S3/R2 opcional (ex.: s3://bucket/postgres)
#   BACKUP_S3_ENDPOINT     Endpoint customizado S3/R2 opcional
# ==============================================================================

BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-14}"
S3_URI="${BACKUP_S3_URI:-}"
S3_ENDPOINT="${BACKUP_S3_ENDPOINT:-}"

case "${RETENTION_DAYS}" in
  ''|*[!0-9]*)
    echo "ERRO: BACKUP_RETENTION_DAYS deve ser um inteiro não negativo (recebido: '${RETENTION_DAYS}')" >&2
    exit 1
    ;;
esac

umask 077
mkdir -p "${BACKUP_DIR}"

TIMESTAMP="$(date -u +%Y%m%dT%H%M%SZ)"
DB_LABEL="${PGDATABASE:-doceria}"
FINAL_FILE="${BACKUP_DIR}/${DB_LABEL}_${TIMESTAMP}.dump"
TMP_FILE="${FINAL_FILE}.tmp.$$"
CHECKSUM_FILE="${FINAL_FILE}.sha256"

cleanup() {
  rm -f "${TMP_FILE}"
}
trap cleanup EXIT INT TERM

echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] Iniciando backup do PostgreSQL -> ${FINAL_FILE}"

if [ -n "${DATABASE_URL:-}" ]; then
  pg_dump --format=custom --compress=6 --no-owner --no-privileges --file="${TMP_FILE}" "${DATABASE_URL}"
else
  pg_dump --format=custom --compress=6 --no-owner --no-privileges --file="${TMP_FILE}"
fi

# Valida integridade estrutural do arquivo dump antes de promovê-lo.
pg_restore --list "${TMP_FILE}" >/dev/null

mv "${TMP_FILE}" "${FINAL_FILE}"
trap - EXIT INT TERM

if command -v sha256sum >/dev/null 2>&1; then
  (cd "${BACKUP_DIR}" && sha256sum "$(basename "${FINAL_FILE}")" > "$(basename "${CHECKSUM_FILE}")")
fi

SIZE_BYTES="$(wc -c < "${FINAL_FILE}" | tr -d ' ')"
echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] Backup concluído e verificado (${SIZE_BYTES} bytes): ${FINAL_FILE}"

# Envio off-site opcional para S3 / Cloudflare R2
if [ -n "${S3_URI}" ]; then
  if ! command -v aws >/dev/null 2>&1; then
    echo "ERRO: BACKUP_S3_URI configurado, mas o binário 'aws' não está instalado." >&2
    exit 1
  fi
  S3_TARGET="${S3_URI%/}/$(basename "${FINAL_FILE}")"
  echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] Enviando backup off-site -> ${S3_TARGET}"
  if [ -n "${S3_ENDPOINT}" ]; then
    aws --endpoint-url "${S3_ENDPOINT}" s3 cp "${FINAL_FILE}" "${S3_TARGET}"
    if [ -f "${CHECKSUM_FILE}" ]; then
      aws --endpoint-url "${S3_ENDPOINT}" s3 cp "${CHECKSUM_FILE}" "${S3_TARGET}.sha256"
    fi
  else
    aws s3 cp "${FINAL_FILE}" "${S3_TARGET}"
    if [ -f "${CHECKSUM_FILE}" ]; then
      aws s3 cp "${CHECKSUM_FILE}" "${S3_TARGET}.sha256"
    fi
  fi
fi

# Rotação local por idade
if [ "${RETENTION_DAYS}" -gt 0 ]; then
  find "${BACKUP_DIR}" -maxdepth 1 -type f \( -name '*.dump' -o -name '*.dump.sha256' \) -mtime "+${RETENTION_DAYS}" -delete
fi

echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] Rotina de backup finalizada com sucesso."

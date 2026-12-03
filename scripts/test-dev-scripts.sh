#!/usr/bin/env bash
set -euo pipefail

# Testes de regressão para scripts/dev.sh e make dev-desktop:
# 1. Rejeita Node.js < 22 com mensagem acionável (sem fallback nvm disponível).
# 2. Seleciona automaticamente Node.js >= 22 via ~/.nvm quando o PATH está em Node 18.
# 3. `make dev-desktop` informa instruções claras quando `wails` não está instalado.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

mkdir -p "${TMP_DIR}/bin-old" "${TMP_DIR}/fake-home/.nvm/versions/node/v24.99.0/bin"

cat > "${TMP_DIR}/bin-old/node" <<'EOF'
#!/usr/bin/env sh
echo "v18.20.8"
EOF
chmod +x "${TMP_DIR}/bin-old/node"

cat > "${TMP_DIR}/fake-home/.nvm/versions/node/v24.99.0/bin/node" <<'EOF'
#!/usr/bin/env sh
echo "v24.99.0"
EOF
chmod +x "${TMP_DIR}/fake-home/.nvm/versions/node/v24.99.0/bin/node"

# Fake docker que falha de propósito após a validação do Node para provar que a checagem passou.
cat > "${TMP_DIR}/bin-old/docker" <<'EOF'
#!/usr/bin/env sh
echo "FAKE_DOCKER_REACHED"
exit 42
EOF
chmod +x "${TMP_DIR}/bin-old/docker"

echo "==> [1/3] Testando rejeição de Node < 22 sem fallback nvm..."
set +e
OUT1="$(HOME="${TMP_DIR}/empty-home" NVM_DIR="${TMP_DIR}/empty-home/.nvm" PATH="${TMP_DIR}/bin-old:/usr/bin:/bin" bash "${ROOT_DIR}/scripts/dev.sh" 2>&1)"
RC1=$?
set -e
if [ "${RC1}" -eq 0 ]; then
  echo "FALHA: esperado erro para Node v18.20.8, mas retornou 0" >&2
  exit 1
fi
case "${OUT1}" in
  *"Node.js >= 22"*"v18.20.8"*) ;;
  *)
    echo "FALHA: mensagem esperada sobre Node.js >= 22 não encontrada. Saída:" >&2
    echo "${OUT1}" >&2
    exit 1
    ;;
esac

echo "==> [2/3] Testando fallback automático de Node >= 22 via NVM_DIR..."
set +e
OUT2="$(HOME="${TMP_DIR}/fake-home" NVM_DIR="${TMP_DIR}/fake-home/.nvm" PATH="${TMP_DIR}/bin-old:/usr/bin:/bin" bash "${ROOT_DIR}/scripts/dev.sh" 2>&1)"
RC2=$?
set -e
if [ "${RC2}" -ne 42 ]; then
  echo "FALHA: esperado chegar no fake docker (exit 42) após fallback do nvm, obtido ${RC2}. Saída:" >&2
  echo "${OUT2}" >&2
  exit 1
fi
case "${OUT2}" in
  *"v24.99.0"*"FAKE_DOCKER_REACHED"*) ;;
  *)
    echo "FALHA: fallback automático do nvm não reportado corretamente. Saída:" >&2
    echo "${OUT2}" >&2
    exit 1
    ;;
esac

echo "==> [3/4] Testando diagnóstico acionável em make dev-desktop sem wails instalado..."
set +e
OUT3="$(cd "${ROOT_DIR}" && GOPATH="${TMP_DIR}/empty-gopath" PATH="/usr/local/go/bin:/usr/bin:/bin" make dev-desktop 2>&1)"
RC3=$?
set -e
if [ "${RC3}" -eq 0 ]; then
  echo "FALHA: make dev-desktop deveria falhar quando wails está ausente" >&2
  exit 1
fi
case "${OUT3}" in
  *"CLI 'wails' não encontrada"*"make tools"*) ;;
  *)
    echo "FALHA: mensagem acionável de wails ausente não encontrada. Saída:" >&2
    echo "${OUT3}" >&2
    exit 1
    ;;
esac

echo "==> [4/4] Verificando que desktop/frontend/wailsjs/ está ignorado em .gitignore e .prettierignore..."
grep -Fq "desktop/frontend/wailsjs/" "${ROOT_DIR}/.gitignore"
grep -Fq "desktop/frontend/wailsjs/" "${ROOT_DIR}/.prettierignore"

echo "OK: todos os 4 testes de regressão passaram."

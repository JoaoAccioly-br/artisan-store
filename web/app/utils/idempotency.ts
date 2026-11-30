export interface CartFingerprintItem {
  productVariantId: string
  quantity: number
  notes?: string
}

export interface IdempotencyKeyState {
  key: string
  fingerprint: string
}

/**
 * Gera uma chave UUID para o cabeçalho Idempotency-Key com fallback seguro em ambientes sem crypto.randomUUID.
 */
export function generateIdempotencyKey(): string {
  if (typeof globalThis.crypto !== 'undefined') {
    if (typeof globalThis.crypto.randomUUID === 'function') {
      return globalThis.crypto.randomUUID()
    }
    if (typeof globalThis.crypto.getRandomValues === 'function') {
      const bytes = new Uint8Array(16)
      globalThis.crypto.getRandomValues(bytes)
      // Ajusta bits de versão (4) e variante (RFC 4122)
      bytes[6] = ((bytes[6] ?? 0) & 0x0f) | 0x40
      bytes[8] = ((bytes[8] ?? 0) & 0x3f) | 0x80
      const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
      return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
    }
  }

  const randPart = (): string =>
    Math.floor(Math.random() * 0xffffffff)
      .toString(16)
      .padStart(8, '0')
  return `${randPart()}-${randPart().slice(0, 4)}-4${randPart().slice(0, 3)}-a${randPart().slice(0, 3)}-${randPart()}${randPart().slice(0, 4)}`
}

/**
 * Gera um identificador determinístico do conteúdo atual da sacola para reutilizar a mesma Idempotency-Key em retentativas.
 */
export function buildCartFingerprint(items: CartFingerprintItem[]): string {
  return [...items]
    .map((item) => ({
      id: item.productVariantId,
      qty: item.quantity,
      notes: (item.notes ?? '').trim(),
    }))
    .sort((a, b) => a.id.localeCompare(b.id) || a.notes.localeCompare(b.notes))
    .map((item) => `${item.id}:${item.qty}:${item.notes}`)
    .join('|')
}

/**
 * Mantém a Idempotency-Key estável enquanto o conteúdo do carrinho não mudar; gera nova chave ao alterar itens/quantidades.
 */
export function resolveOrderIdempotencyKey(
  current: IdempotencyKeyState | null,
  items: CartFingerprintItem[],
): IdempotencyKeyState {
  const fingerprint = buildCartFingerprint(items)
  if (current && current.fingerprint === fingerprint && current.key.length >= 8) {
    return current
  }
  return {
    key: generateIdempotencyKey(),
    fingerprint,
  }
}

let sharedAudioCtx: AudioContext | null = null

function getAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') return null
  const Ctor =
    window.AudioContext ||
    (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!Ctor) return null

  if (!sharedAudioCtx) {
    sharedAudioCtx = new Ctor()
  }
  if (sharedAudioCtx.state === 'suspended') {
    void sharedAudioCtx.resume().catch(() => {})
  }
  return sharedAudioCtx
}

/**
 * Reproduz um aviso sonoro suave de dois tons via Web Audio API para novos pedidos.
 */
export function playNewOrderChime(): void {
  try {
    const ctx = getAudioContext()
    if (!ctx) return

    const now = ctx.currentTime
    const notes = [659.25, 880] // Mi5 -> Lá5
    notes.forEach((freq, idx) => {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(freq, now + idx * 0.13)

      gain.gain.setValueAtTime(0.0001, now + idx * 0.13)
      gain.gain.exponentialRampToValueAtTime(0.14, now + idx * 0.13 + 0.02)
      gain.gain.exponentialRampToValueAtTime(0.0001, now + idx * 0.13 + 0.28)

      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start(now + idx * 0.13)
      osc.stop(now + idx * 0.13 + 0.3)
    })
  } catch {
    // Web Audio indisponível no ambiente atual; ignora silenciosamente.
  }
}

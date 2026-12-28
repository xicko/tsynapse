export const awayAfter = 2 * 60 * 1_000;

const signs = ['pointerdown', 'pointermove', 'wheel', 'keydown', 'focus'] as const;

export function onSign(notice: () => void): () => void {
  for (const sign of signs) window.addEventListener(sign, notice, { passive: true });
  return () => {
    for (const sign of signs) window.removeEventListener(sign, notice);
  };
}

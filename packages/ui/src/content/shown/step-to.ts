const far = 10;

const steps: Readonly<Record<string, (index: number, last: number) => number>> = {
  ArrowRight: (index) => index + 1,
  ArrowUp: (index) => index + 1,
  increment: (index) => index + 1,
  ArrowLeft: (index) => index - 1,
  ArrowDown: (index) => index - 1,
  decrement: (index) => index - 1,
  PageUp: (index) => index + far,
  PageDown: (index) => index - far,
  Home: () => 0,
  End: (_, last) => last,
};

export function stepTo(key: string, index: number, last: number): number | undefined {
  const wanted = steps[key]?.(index, last);
  return wanted === undefined ? undefined : Math.min(last, Math.max(0, wanted));
}

const mirrored: Readonly<Record<string, string>> = {
  ArrowRight: 'ArrowLeft',
  ArrowLeft: 'ArrowRight',
};

export const inDirection = (key: string, isMirrored: boolean): string =>
  (isMirrored ? mirrored[key] : undefined) ?? key;

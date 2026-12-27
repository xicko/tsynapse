import type { Box } from './place-beside';

type Measured = { readonly getBoundingClientRect: () => Box };

function isMeasured(element: unknown): element is Measured {
  return typeof element === 'object' && element !== null && 'getBoundingClientRect' in element;
}

export function boxOf(element: unknown): Box | undefined {
  if (!isMeasured(element)) return undefined;
  const { left, top, width, height } = element.getBoundingClientRect();
  return { left, top, width, height };
}

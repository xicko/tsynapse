import type { Box } from './place-beside';

type Measured = { readonly getBoundingClientRect: () => Box | undefined };

function isMeasured(element: unknown): element is Measured {
  return typeof element === 'object' && element !== null && 'getBoundingClientRect' in element;
}

export function boxOf(element: unknown): Box | undefined {
  const box = isMeasured(element) ? element.getBoundingClientRect() : undefined;
  return box && { left: box.left, top: box.top, width: box.width, height: box.height };
}

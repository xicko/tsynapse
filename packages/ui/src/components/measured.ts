import type { Box } from './place-beside';

type Measured = { readonly getBoundingClientRect: () => Box };

function isMeasured(element: unknown): element is Measured {
  return typeof element === 'object' && element !== null && 'getBoundingClientRect' in element;
}

export const boxOf = (element: unknown): Box | undefined =>
  isMeasured(element) ? element.getBoundingClientRect() : undefined;

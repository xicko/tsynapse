export type Axis = 'x' | 'y';

const rounding = 1;

export const sides = {
  x: {
    start: 'left',
    size: 'width',
    seen: 'clientWidth',
    whole: 'scrollWidth',
    at: 'scrollLeft',
    pointer: 'clientX',
    overflow: 'overflowX',
  },
  y: {
    start: 'top',
    size: 'height',
    seen: 'clientHeight',
    whole: 'scrollHeight',
    at: 'scrollTop',
    pointer: 'clientY',
    overflow: 'overflowY',
  },
} as const;

export function hiddenLength(node: HTMLElement, axis: Axis): number {
  const { whole, seen } = sides[axis];
  const hidden = node[whole] - node[seen];
  return hidden > rounding ? hidden : 0;
}

export function axesOf(node: HTMLElement): readonly Axis[] {
  const wide = hiddenLength(node, 'x') > 0;
  const tall = hiddenLength(node, 'y') > 0;
  if (!wide && !tall) return [];
  const { overflowX, overflowY } = getComputedStyle(node);
  const axes: Axis[] = [];
  if (wide && scrolls(overflowX)) axes.push('x');
  if (tall && scrolls(overflowY)) axes.push('y');
  return axes.length > 0 && hidesItsScrollbar(node) ? [] : axes;
}

const scrolls = (overflow: string) => overflow === 'auto' || overflow === 'scroll';

const hidesItsScrollbar = (node: HTMLElement) =>
  getComputedStyle(node, '::-webkit-scrollbar').display === 'none';

export function isMirrored(node: HTMLElement, axis: Axis): boolean {
  const { a, d } = new DOMMatrixReadOnly(getComputedStyle(node).transform);
  return (axis === 'x' ? a : d) < 0;
}

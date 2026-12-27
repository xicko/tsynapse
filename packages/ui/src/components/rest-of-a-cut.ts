import { useLayoutEffect, type RefObject } from 'react';
import type { TamaguiTextElement } from 'tamagui';

const dots = '…';

export function lettersThatFit(
  count: number,
  widthOf: (letters: number) => number,
  room: number,
): number {
  let fits = 0;
  let tooMany = count + 1;
  while (tooMany - fits > 1) {
    const tried = Math.floor((fits + tooMany) / 2);
    if (widthOf(tried) <= room) fits = tried;
    else tooMany = tried;
  }
  return fits;
}

function widthOfDots(element: HTMLElement): number {
  const pen = document.createElement('canvas').getContext('2d');
  if (!pen) return 0;
  pen.font = getComputedStyle(element).font;
  return pen.measureText(dots).width;
}

function restOf(start: HTMLElement): number {
  const text = start.firstChild;
  if (!(text instanceof Text) || start.scrollWidth <= start.clientWidth) return 0;
  const range = document.createRange();
  range.setStart(text, 0);
  const widthOf = (letters: number) => {
    range.setEnd(text, letters);
    return range.getBoundingClientRect().width;
  };
  const room = start.getBoundingClientRect().width - widthOfDots(start);
  return Math.max(0, room - widthOf(lettersThatFit(text.length, widthOf, room)));
}

type Part = RefObject<TamaguiTextElement | null>;

export function useClosedCut(start: Part, end: Part, name: string, isMirrored: boolean): void {
  useLayoutEffect(() => {
    const [first, last] = [start.current, end.current];
    if (!(first instanceof HTMLElement) || !(last instanceof HTMLElement)) return undefined;
    const close = () => {
      const rest = restOf(first);
      const moves = isMirrored ? first : last;
      moves.style.transform = rest ? `translateX(${isMirrored ? rest : -rest}px)` : '';
    };
    const watching = new ResizeObserver(close);
    watching.observe(first);
    return () => watching.disconnect();
  }, [start, end, name, isMirrored]);
}

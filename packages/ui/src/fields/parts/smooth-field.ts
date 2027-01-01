import { motion, settle } from '../../theme/motion';

const isCalm = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
const isInLastLine = ({ value, selectionEnd }: HTMLTextAreaElement) =>
  !value.slice(selectionEnd).includes('\n');

const scrolls = (around: Element) => /auto|scroll/.test(getComputedStyle(around).overflowY);

function reachesPastTheEdge(field: HTMLTextAreaElement): boolean {
  const { bottom } = field.getBoundingClientRect();
  if (bottom > innerHeight) return true;
  let around = field.parentElement;
  while (around && !(scrolls(around) && bottom > around.getBoundingClientRect().bottom)) {
    around = around.parentElement;
  }
  return around !== null;
}

export type Moving = { readonly height: () => number; readonly end: () => void };

export function moveHeight(
  field: HTMLTextAreaElement,
  from: number,
  onEnd: () => void,
): Moving | undefined {
  const to = field.offsetHeight;
  if (Math.abs(to - from) < 1 || isCalm() || reachesPastTheEdge(field)) return undefined;
  const { overflowY } = field.style;
  field.style.overflowY = 'hidden';
  const moving = field.animate([{ height: `${from}px` }, { height: `${to}px` }], {
    duration: motion.quick,
    easing: `cubic-bezier(${settle.join(',')})`,
  });
  if (isInLastLine(field)) field.scrollTop = field.scrollHeight;
  const end = () => {
    moving.cancel();
    field.style.overflowY = overflowY;
  };
  moving.onfinish = () => {
    end();
    onEnd();
  };
  return { height: () => field.offsetHeight, end };
}

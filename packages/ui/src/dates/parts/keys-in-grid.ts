import { useRef, type KeyboardEvent } from 'react';

export type Step = 'before' | 'after' | 'above' | 'below';

const steps: Readonly<Record<string, Step>> = {
  ArrowUp: 'above',
  ArrowDown: 'below',
};

const sideways = {
  ltr: { ArrowLeft: 'before', ArrowRight: 'after' },
  rtl: { ArrowLeft: 'after', ArrowRight: 'before' },
} as const satisfies Record<string, Readonly<Record<string, Step>>>;

export function stepOf(key: string, direction: 'ltr' | 'rtl'): Step | undefined {
  const across: Readonly<Record<string, Step>> = sideways[direction];
  return across[key] ?? steps[key];
}

type KeyPress = Pick<KeyboardEvent, 'key' | 'shiftKey'>;

export function useKeysInGrid(onKey: (press: KeyPress, grid: HTMLElement | null) => boolean) {
  const box = useRef<HTMLElement>(null);
  const keys = {
    ref: box as never,
    onKeyDown: (event: KeyboardEvent) => {
      if (event.metaKey || event.ctrlKey || event.altKey) return;
      if (onKey(event, box.current)) event.preventDefault();
    },
  } as object;
  return { box, keys };
}

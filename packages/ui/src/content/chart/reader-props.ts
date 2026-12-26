import type { ReactNode } from 'react';

export type ReaderProps = {
  readonly label: string;
  readonly said: string;
  readonly places: readonly number[];
  readonly index: number;
  readonly height: number;
  readonly onRead: (index: number | undefined) => void;
  readonly children: ReactNode;
};

const steps: Readonly<Record<string, (index: number, last: number) => number>> = {
  ArrowRight: (index) => index + 1,
  ArrowUp: (index) => index + 1,
  increment: (index) => index + 1,
  ArrowLeft: (index) => index - 1,
  ArrowDown: (index) => index - 1,
  decrement: (index) => index - 1,
  PageUp: (index) => index + 10,
  PageDown: (index) => index - 10,
  Home: () => 0,
  End: (_, last) => last,
};

export function stepTo(key: string, index: number, last: number): number | undefined {
  const wanted = steps[key]?.(index, last);
  return wanted === undefined ? undefined : Math.min(last, Math.max(0, wanted));
}

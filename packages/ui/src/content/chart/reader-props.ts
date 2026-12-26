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

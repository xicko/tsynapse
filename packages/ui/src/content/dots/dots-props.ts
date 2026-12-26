import type { ReactNode } from 'react';

export type DotsProps = {
  readonly label: string;
  readonly said: string;
  readonly index: number;
  readonly count: number;
  readonly hasDots: boolean;
  readonly isMirrored: boolean;
  readonly onChoose: (index: number) => void;
  readonly children: ReactNode;
};

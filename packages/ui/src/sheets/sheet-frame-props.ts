import type { ReactNode } from 'react';

export type SheetForm = 'dialog' | 'wide' | 'panel';

export type SheetFrameProps = {
  readonly id: string;
  readonly title: string;
  readonly inWideWindow: SheetForm;
  readonly fillsPhone: boolean;
  readonly scrolls: boolean;
  readonly header: ReactNode;
  readonly children: ReactNode;
  readonly onClose: () => void;
};

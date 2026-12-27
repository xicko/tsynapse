import { EmptyState } from '@tsynapse/ui';
import type { ReactElement } from 'react';

import { QuietCat } from '@/characters/quiet-cat';

export type EmptyWords = {
  readonly title: string;
  readonly message: string;
  readonly isPlain?: boolean;
  readonly step?: ReactElement;
};

export function EmptyPage({ title, message, isPlain = false, step }: EmptyWords) {
  return (
    <EmptyState
      picture={isPlain ? undefined : <QuietCat scene="fallsAsleep" />}
      title={title}
      message={message}
    >
      {step}
    </EmptyState>
  );
}

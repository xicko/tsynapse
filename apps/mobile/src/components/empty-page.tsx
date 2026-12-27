import { EmptyState } from '@tsynapse/ui';

import { QuietCat } from '@/features/devices/characters/quiet-cat';

export type EmptyWords = {
  readonly title: string;
  readonly message: string;
  readonly isPlain?: boolean;
};

export function EmptyPage({ title, message, isPlain = false }: EmptyWords) {
  return (
    <EmptyState
      picture={isPlain ? undefined : <QuietCat scene="fallsAsleep" />}
      title={title}
      message={message}
    />
  );
}

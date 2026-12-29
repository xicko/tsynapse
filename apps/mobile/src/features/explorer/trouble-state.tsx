import { t } from '@lingui/core/macro';
import { Button, EmptyState } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import type { Trouble } from './troubles';

type TroubleStateProps = {
  readonly trouble: Trouble;
  readonly onRetry: () => void;
  readonly children?: ReactNode;
};

export function TroubleState({ trouble, onRetry, children }: TroubleStateProps) {
  const { title, message, mayHelpAgain } = trouble;
  return (
    <EmptyState title={title} message={message}>
      {children}
      {mayHelpAgain ? <Button onPress={onRetry}>{t`Retry`}</Button> : null}
    </EmptyState>
  );
}

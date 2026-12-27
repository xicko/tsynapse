import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';

import { Notice } from '@/components/notice';

type NotShownProps = { readonly onRetry: () => void };

export function NotShown({ onRetry }: NotShownProps) {
  return (
    <Notice tone="error" title={t`Could not show this here. A download still works.`}>
      <Button self="flex-start" onPress={onRetry}>{t`Try again`}</Button>
    </Notice>
  );
}

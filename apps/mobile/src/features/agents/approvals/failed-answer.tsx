import { t } from '@lingui/core/macro';
import { Notice } from '@/components/notice';
import { asksPhone } from '@/features/approvers/use-approvers';
import { failureMessage } from '@/hub/failure';

import { wasAnsweredBefore } from './approval-queries';

export function FailedAnswer({ error }: { readonly error: unknown }) {
  if (!error || asksPhone(error)) return null;
  return (
    <Notice
      tone="error"
      title={
        wasAnsweredBefore(error) ? t`Your answer did not count` : t`Your answer was not confirmed`
      }
      message={failureMessage(error)}
    />
  );
}

import { t } from '@lingui/core/macro';

import { wasRefused } from '@/features/agents/refused';
import { failureMessage } from '@/hub/failure';

import { Notice } from './notice';

type FailureProps = { readonly what: string; readonly error: unknown };

export function Failure({ what, error }: FailureProps) {
  if (!error) return null;
  return (
    <Notice
      tone="error"
      title={wasRefused(error) ? t`${what}: failed` : t`${what}: not confirmed`}
      message={failureMessage(error)}
    />
  );
}

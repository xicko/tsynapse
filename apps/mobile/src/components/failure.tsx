import { wasRefused } from '@/features/agents/refused';
import { failureMessage } from '@/hub/failure';

import { Notice } from './notice';

type FailureProps = { readonly what: string; readonly error: unknown };

export function Failure({ what, error }: FailureProps) {
  if (!error) return null;
  return (
    <Notice
      tone="error"
      title={wasRefused(error) ? `${what}: failed` : `${what}: not confirmed`}
      message={failureMessage(error)}
    />
  );
}

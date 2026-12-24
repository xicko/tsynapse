import { failureMessage } from '@/hub/failure';

import { Notice } from '../notice';

import { wasAnsweredBefore } from './approval-queries';

export function FailedAnswer({ error }: { readonly error: unknown }) {
  if (!error) return null;
  return (
    <Notice
      tone="error"
      title={
        wasAnsweredBefore(error) ? 'Your answer did not count' : 'Your answer was not confirmed'
      }
      message={failureMessage(error)}
    />
  );
}

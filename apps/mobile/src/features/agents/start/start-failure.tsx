import { t } from '@lingui/core/macro';

import { Notice } from '@/components/notice';
import { failureMessage, fieldErrors } from '@/hub/failure';
import { wasRefused } from '@/hub/refused';

export function StartFailure({ error }: { readonly error: unknown }) {
  if (!error) return null;
  const refused = wasRefused(error);
  const fields = Object.entries(fieldErrors(error)).filter(([field]) => field !== 'prompt');
  return (
    <Notice
      tone="error"
      title={refused ? t`Nothing was started` : t`Not confirmed`}
      message={[
        failureMessage(error),
        ...fields.map(([field, message]) => `${field}: ${message}`),
        refused ? '' : t`Look at the list of agents before you start again.`,
      ]
        .filter(Boolean)
        .join('\n')}
    />
  );
}

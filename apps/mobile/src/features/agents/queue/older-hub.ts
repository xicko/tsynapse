import { t } from '@lingui/core/macro';
import { ApiError } from '@tsynapse/api';

import { hubTooOld } from '@/hub/needs-update';
import { hasUnknownProperty } from '@/hub/unknown-property';

const olderHub = t`${hubTooOld} Or send the message now.`;

export function explainOlderHub(error: unknown): never {
  if (hasUnknownProperty(error)) throw new ApiError(422, { type: 'about:blank', detail: olderHub });
  throw error;
}

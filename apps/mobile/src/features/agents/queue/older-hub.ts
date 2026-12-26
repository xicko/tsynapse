import { ApiError } from '@tsynapse/api';

import { hasUnknownProperty } from '@/hub/unknown-property';

const olderHub =
  'The hub is older than this app and cannot keep a message until the turn has ended. Update it, or send the message now.';

export function explainOlderHub(error: unknown): never {
  if (hasUnknownProperty(error)) throw new ApiError(422, { type: 'about:blank', detail: olderHub });
  throw error;
}

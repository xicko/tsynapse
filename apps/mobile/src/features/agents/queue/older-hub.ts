import { ApiError } from '@tsynapse/api';

const olderHub =
  'The hub is older than this app and cannot keep a message until the turn has ended. Update it, or send the message now.';

export function explainOlderHub(error: unknown): never {
  const isUnknown =
    error instanceof ApiError &&
    error.status === 422 &&
    error.problem?.errors?.some(({ message }) => message?.includes('unexpected property'));
  if (isUnknown) throw new ApiError(422, { type: 'about:blank', detail: olderHub });
  throw error;
}

import { ApiError } from '@tsynapse/api';

import { hubTooOld } from './needs-update';
import { hasUnknownProperty } from './unknown-property';

const unknownKinds: readonly unknown[] = [
  'urn:tsynapse:unknown-route',
  'urn:tsynapse:unknown-parameter',
];

function isUnknownToHub(error: unknown): boolean {
  if (!(error instanceof ApiError)) return false;
  const { status, problem } = error;
  return (
    hasUnknownProperty(error) ||
    unknownKinds.includes(problem?.type) ||
    (status === 404 && problem?.detail?.startsWith('no route for ') === true) ||
    (status === 422 &&
      problem?.errors?.some(({ message }) => message === 'unknown query parameter') === true)
  );
}

export function explainOlderHub(error: unknown): never {
  if (!isUnknownToHub(error)) throw error;
  throw new ApiError(422, { type: 'about:blank', detail: hubTooOld });
}

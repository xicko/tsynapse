import { ApiError } from '@tsynapse/api';

const unknownProperty = 'urn:tsynapse:unknown-property';

export function hasUnknownProperty(error: unknown): boolean {
  if (!(error instanceof ApiError) || error.status !== 422) return false;
  const { type, errors = [] } = error.problem ?? {};
  return (
    type === unknownProperty ||
    errors?.some(({ message }) => message?.includes('unexpected property') === true) === true
  );
}

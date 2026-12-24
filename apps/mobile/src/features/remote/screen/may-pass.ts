import { ApiError } from '@tsynapse/api';

import { isObstacle, kindOf } from '../obstacles';

const lasting = new Set(['older-node', 'unconfirmed-port', 'no-port', 'not-allowed', 'unpaired']);

export function mayPass(error: unknown, wasLive: boolean): boolean {
  const kind = kindOf(error);
  if (kind !== undefined && lasting.has(kind)) return false;
  if (isObstacle(error)) return wasLive;
  return !(error instanceof ApiError) || error.status >= 500;
}

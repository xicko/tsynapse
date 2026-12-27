import { showToast } from '@tsynapse/ui';

import { failureMessage, isUnreachable } from './failure';

export function failureLook(failed: string, error: unknown, unsure?: string) {
  return unsure !== undefined && isUnreachable(error)
    ? ({ title: unsure, tone: 'warning' } as const)
    : ({ title: failed, tone: 'error' } as const);
}

export function showFailure(failed: string, error: unknown, unsure?: string): void {
  showToast({ ...failureLook(failed, error, unsure), message: failureMessage(error) });
}

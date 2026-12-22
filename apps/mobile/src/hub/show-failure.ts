import { showToast } from '@tsynapse/ui';

import { failureMessage } from './failure';

export function showFailure(title: string, error: unknown): void {
  showToast({ title, message: failureMessage(error), tone: 'error' });
}

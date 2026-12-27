import { t } from '@lingui/core/macro';
import type { Trouble } from './types';

export class RecognitionError extends Error {
  constructor(readonly trouble: Trouble) {
    super(t`The speech recognition of the phone gave no text: ${trouble}`);
    this.name = 'RecognitionError';
  }
}

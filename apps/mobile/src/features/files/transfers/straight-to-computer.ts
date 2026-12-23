import { createApi, type Api, type Introduction } from '@tsynapse/api';
import { Platform } from 'react-native';

import { fetchWithoutRedirectsWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';

import type { UploadRecord } from './transfer';

const answerLimit = 6_000;

class AnotherComputerError extends Error {
  constructor() {
    super('Something else answers at the address of that computer.');
    this.name = 'AnotherComputerError';
  }
}

export function mayReachComputers(): boolean {
  return Platform.OS !== 'web' || window.location.protocol !== 'https:';
}

type Wanted = {
  readonly recipientId: string;
  readonly directKey: string;
  readonly sha256: string;
};

export function introduce(
  api: Api,
  { name, sizeBytes }: UploadRecord,
  { recipientId, directKey, sha256 }: Wanted,
  signal: AbortSignal,
) {
  return unwrap(
    api.POST('/upload-introductions', {
      params: { header: { 'Idempotency-Key': directKey } },
      body: { recipientId, name, sizeBytes, sha256 },
      signal,
    }),
  );
}

export function computerApi({ computerUrl, senderKey, receiverKey }: Introduction): Api {
  const api = createApi({ hubUrl: computerUrl, fetch: fetchWithoutRedirectsWithin(answerLimit) });
  api.use({
    onRequest: ({ request }) => {
      request.headers.set('Authorization', `Bearer ${senderKey}`);
      return request;
    },
    onResponse: ({ response }) => {
      if (response.headers.get('Upload-Receiver') !== receiverKey) throw new AnotherComputerError();
      return undefined;
    },
  });
  return api;
}

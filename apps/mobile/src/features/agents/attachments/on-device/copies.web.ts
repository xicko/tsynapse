import { t } from '@lingui/core/macro';
import { unknownType } from '../attachment';

import type { Sending } from './types';

type Copy = { readonly content: Blob; readonly address: string };

const copies = new Map<string, Copy>();

export function keepBlob(key: string, content: Blob): void {
  dropCopy(key);
  copies.set(key, { content, address: URL.createObjectURL(content) });
}

export const hasCopy = (key: string) => copies.has(key);

export const addressOfCopy = (key: string) => copies.get(key)?.address;

export function dropCopy(key: string): void {
  const copy = copies.get(key);
  if (copy) URL.revokeObjectURL(copy.address);
  copies.delete(key);
}

export function dropUnknownCopies(known: ReadonlySet<string>): void {
  for (const key of [...copies.keys()]) if (!known.has(key)) dropCopy(key);
}

export function sendCopy(key: string, { signal, onProgress }: Sending) {
  return ({ url }: Request): Promise<Response> =>
    new Promise((resolve, reject) => {
      const request = new XMLHttpRequest();
      const cancel = () => request.abort();
      const lost = () => reject(new TypeError(t`The upload did not reach the hub.`));
      request.open('POST', url);
      request.setRequestHeader('Content-Type', unknownType);
      request.upload.onprogress = ({ loaded, total }) => onProgress(loaded / Math.max(total, 1));
      request.onload = () => {
        const type = request.getResponseHeader('content-type') ?? '';
        const headers = { 'content-type': type };
        resolve(new Response(request.responseText, { status: request.status, headers }));
      };
      request.onerror = lost;
      request.onabort = lost;
      request.onloadend = () => signal.removeEventListener('abort', cancel);
      signal.addEventListener('abort', cancel);
      request.send(copies.get(key)?.content ?? null);
    });
}

import { createCopyFolder } from '@/features/files/on-device/copy-folder';

import { unknownType } from '../attachment';

import type { Sending } from './types';

const { copyOf, ...changes } = createCopyFolder('attachments', ['ImagePicker', 'ImageManipulator']);

export const { placeForCopy, dropCopy, dropUnknownCopies } = changes;

export const hasCopy = (key: string) => copyOf(key).exists;

export function addressOfCopy(key: string): string | undefined {
  const copy = copyOf(key);
  return copy.exists ? copy.uri : undefined;
}

export function sendCopy(key: string, { signal, onProgress }: Sending) {
  return async ({ url }: Request): Promise<Response> => {
    const { body, status, headers } = await copyOf(key).upload(url, {
      headers: { 'Content-Type': unknownType },
      sessionType: 'foreground',
      signal,
      onProgress: ({ bytesSent, totalBytes }) => onProgress(bytesSent / Math.max(totalBytes, 1)),
    });
    return new Response(body, { status, headers });
  };
}

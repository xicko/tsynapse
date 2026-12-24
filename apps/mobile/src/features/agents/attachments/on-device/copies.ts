import { Directory, File, Paths } from 'expo-file-system';

import { unknownType } from '../attachment';

import type { Sending } from './types';

const leftByPickers = ['ImagePicker', 'ImageManipulator'];

const copies = () => new Directory(Paths.cache, 'attachments');
const copyOf = (key: string) => new File(copies(), key);

export function placeForCopy(key: string): File {
  copies().create({ intermediates: true, idempotent: true });
  return copyOf(key);
}

export const hasCopy = (key: string) => copyOf(key).exists;

export function addressOfCopy(key: string): string | undefined {
  const copy = copyOf(key);
  return copy.exists ? copy.uri : undefined;
}

export function dropCopy(key: string): void {
  const copy = copyOf(key);
  if (copy.exists) copy.delete();
}

export function dropUnknownCopies(known: ReadonlySet<string>): void {
  for (const name of leftByPickers) {
    const left = new Directory(Paths.cache, name);
    if (left.exists) left.delete();
  }
  if (!copies().exists) return;
  for (const { name } of copies().list()) if (!known.has(name)) dropCopy(name);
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

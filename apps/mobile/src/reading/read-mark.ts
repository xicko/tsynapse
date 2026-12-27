import { useSyncExternalStore } from 'react';

import { useHub } from '@/hub/hub-session';
import { storage } from '@/storage/storage';

const between = '\n';

export const readMarkOf = (hubUrl: string, kind: 'note', within?: string) =>
  ['read-through', hubUrl, kind, ...(within === undefined ? [] : [within])].join('/');

function watch(onChange: () => void): () => void {
  const listener = storage.addOnValueChangedListener(onChange);
  return () => listener.remove();
}

export function useReadMarks(
  kind: 'note',
  places: readonly (string | undefined)[],
): readonly string[] {
  const { hubUrl } = useHub();
  const read = () =>
    places.map((within) => storage.getString(readMarkOf(hubUrl, kind, within)) ?? '').join(between);
  return useSyncExternalStore(watch, read, read).split(between);
}

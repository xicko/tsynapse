import { useMMKVString } from 'react-native-mmkv';

import { useHub } from '@/hub/hub-session';
import { storage } from '@/storage/storage';

export const readMarkOf = (hubUrl: string, kind: 'note', within?: string) =>
  ['read-through', hubUrl, kind, ...(within === undefined ? [] : [within])].join('/');

export function useReadThrough(kind: 'note', within?: string): string {
  return useMMKVString(readMarkOf(useHub().hubUrl, kind, within), storage)[0] ?? '';
}

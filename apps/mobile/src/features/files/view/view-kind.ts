import type { File as HubFile } from '@tsynapse/api';

export type ViewKind = 'picture' | 'video' | 'sound' | 'text' | 'document';

const kinds: readonly (readonly [string, ViewKind])[] = [
  ['image/', 'picture'],
  ['video/', 'video'],
  ['audio/', 'sound'],
  ['text/', 'text'],
  ['application/pdf', 'document'],
];

export function viewKindOf({
  viewType,
  sizeBytes,
}: Pick<HubFile, 'viewType' | 'sizeBytes'>): ViewKind | undefined {
  if (!viewType || sizeBytes === 0) return undefined;
  return kinds.find(([start]) => viewType.startsWith(start))?.[1];
}

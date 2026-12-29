import type { ViewKind } from '@/features/files/view/view-kind';
import { kindOf, type FileKind } from '@/features/files/file-kind';

const types: Readonly<Record<ViewKind, string>> = {
  picture: 'image/*',
  video: 'video/*',
  sound: 'audio/*',
  text: 'text/plain',
  document: 'application/pdf',
};

const kinds: Partial<Record<FileKind, ViewKind>> = {
  image: 'picture',
  video: 'video',
  audio: 'sound',
  pdf: 'document',
  code: 'text',
};

const drawnAsText = /\.svg$/i;
const drawnNowhere = /\.tiff?$/i;
const isPlain = /\.(txt|md|log|csv|tsv|conf|cfg|ini|env|properties)$|^\.?[^.]+$/i;

export const viewTypeOf = (kind: ViewKind): string => types[kind];

export function viewKindByName(name: string): ViewKind | undefined {
  if (drawnNowhere.test(name)) return undefined;
  if (drawnAsText.test(name) || isPlain.test(name)) return 'text';
  return kinds[kindOf(name)];
}

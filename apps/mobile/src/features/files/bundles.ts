import type { ChosenFile } from './on-device/types';
import { newId, type SentGroup } from './transfers/transfer';

const mostLooseAlone = 3;
const longestName = 255;

export type PackedFile = {
  readonly file: ChosenFile;
  readonly folder?: string | undefined;
  readonly key?: string;
};

export type Bundle = {
  readonly group?: SentGroup;
  readonly files: readonly PackedFile[];
};

const totalOf = (files: readonly PackedFile[]) =>
  files.reduce((sum, { file }) => sum + file.sizeBytes, 0);

function groupOf(name: string, files: readonly PackedFile[], fromFolder: boolean): Bundle {
  const count = files.length;
  const group = { key: newId('group'), name, count, sizeBytes: totalOf(files), fromFolder };
  return { group, files };
}

export function foldersIn(
  files: readonly ChosenFile[],
): ReadonlyMap<string, readonly PackedFile[]> {
  const folders = new Map<string, PackedFile[]>();
  for (const file of files) {
    if (file.folder === undefined) continue;
    const [top = '', ...inside] = file.folder.split('/');
    const packed = { file, folder: inside.join('/') || undefined };
    folders.set(top, [...(folders.get(top) ?? []), packed]);
  }
  return folders;
}

export const looseIn = (files: readonly ChosenFile[]) =>
  files.filter(({ folder }) => folder === undefined);

function nameFor({ name }: ChosenFile, count: number): string {
  const others = ` and ${count - 1} more`;
  return Array.from(name)
    .slice(0, longestName - others.length)
    .join('')
    .concat(others);
}

const foldersOf = (files: readonly ChosenFile[]) =>
  [...foldersIn(files)].map(([name, inside]) => groupOf(name, inside, true));

export function bundlesOf(files: readonly ChosenFile[]): readonly Bundle[] {
  const loose = looseIn(files).map((file) => ({ file }));
  const [first] = loose;
  const folders = foldersOf(files);
  if (!first) return folders;
  if (loose.length <= mostLooseAlone) return [{ files: loose }, ...folders];
  return [groupOf(nameFor(first.file, loose.length), loose, false), ...folders];
}

export function bundlesInPlace(files: readonly ChosenFile[]): readonly Bundle[] {
  const loose = looseIn(files).map((file) => ({ file, key: newId('request') }));
  return [...(loose.length > 0 ? [{ files: loose }] : []), ...foldersOf(files)];
}

export const keysOf = (bundles: readonly Bundle[]): readonly string[] =>
  bundles.flatMap(({ group, files }) =>
    group ? [group.key] : files.flatMap(({ key }) => key ?? []),
  );

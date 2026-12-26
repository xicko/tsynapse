import type { AgentFolder } from '@tsynapse/api';

const shown = 8;
const fullPath = /^(?:[/~]|[A-Za-z]:[\\/])/;

export const isFullPath = (text: string) => fullPath.test(text.trim());

export function isWithin(root: string, folder: string): boolean {
  if (folder === root) return true;
  const separator = root.includes('\\') ? '\\' : '/';
  const inside = root.endsWith(separator) ? root : `${root}${separator}`;
  if (separator === '/') return folder.startsWith(inside);
  return `${folder}${separator}`.toLowerCase().startsWith(inside.toLowerCase());
}

export function findFolders(
  folders: readonly Pick<AgentFolder, 'path'>[],
  typed: string,
  listed: readonly string[],
): readonly string[] {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
  return folders
    .map(({ path }) => path)
    .filter((path) => !listed.includes(path))
    .filter((path) => words.every((word) => path.toLowerCase().includes(word)))
    .slice(0, shown);
}

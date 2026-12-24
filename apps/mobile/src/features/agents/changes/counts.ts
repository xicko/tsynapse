import type { AgentFolderChanges } from '@tsynapse/api';

export function filesText(count: number): string {
  return `${count.toLocaleString('en')} ${count === 1 ? 'file' : 'files'}`;
}

export function countOfFiles({ files, unlisted }: AgentFolderChanges): number {
  return files.length + unlisted;
}

export function nameAndFolder(path: string): { readonly name: string; readonly folder: string } {
  const at = path.lastIndexOf('/');
  return { name: path.slice(at + 1), folder: path.slice(0, Math.max(at, 0)) };
}

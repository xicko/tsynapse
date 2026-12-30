import { t } from '@lingui/core/macro';

const longestFolder = 255;

export const suggestedFolder = (deviceName: string | undefined): string =>
  [t`Photos`, deviceName?.replaceAll('/', ' ').trim()].filter(Boolean).join('/');

export function folderFrom(typed: string): string | undefined {
  const names = typed.split(/[/\\]/).map((name) => name.trim());
  const isFolder = names.every((name) => name !== '' && name !== '.' && name !== '..');
  const folder = names.join('/');
  return isFolder && folder.length <= longestFolder ? folder : undefined;
}

import { plural } from '@lingui/core/macro';
import type { UnfinishedCodePush } from '@tsynapse/api';

import { inAList } from '@/language/in-a-list';

import { filesText } from '../changes/counts';
import { joined, namedFirst } from '../text/named-first';
import { revealHidden } from '../text/plain-text';

const reasons = {
  large: 'too large',
  secret: 'looks like a secret',
  filter: 'needs a filter of Git',
  repository: 'a repository of its own',
} as const;

export function pushQuestion(push: UnfinishedCodePush): string {
  const { address, branch, commits, files, fileCount, omitted, omittedCount } = push;
  const sent = inAList([
    ...(fileCount > 0 ? [filesText(fileCount)] : []),
    ...(commits > 0 ? [plural(commits, { one: '# commit', other: '# commits' })] : []),
  ]);
  const staying = omitted.map(({ path, reason }) => `${path} (${reasons[reason]})`);
  return [
    `This sends ${sent} to ${address}, as the new branch ${revealHidden(branch)}.`,
    ...(fileCount > 0 ? [`Files: ${namedFirst(files, fileCount)}.`] : []),
    ...(omittedCount > 0 ? [`Not sent: ${namedFirst(staying, omittedCount)}.`] : []),
    'The folder and its branch stay as they are.',
  ].join('\n\n');
}

import { plural, t } from '@lingui/core/macro';
import type { UnfinishedCodePush } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
import { inAList } from '@/sentences/in-a-list';

import { filesText } from '../changes/counts';
import { namedFirst } from '../text/named-first';

const reasons = {
  large: t`too large`,
  secret: t`looks like a secret`,
  filter: t`needs a filter of Git`,
  repository: t`a repository of its own`,
} as const;

export function pushQuestion(push: UnfinishedCodePush): string {
  const { address, branch, commits, files, fileCount, omitted, omittedCount } = push;
  const sent = inAList([
    ...(fileCount > 0 ? [filesText(fileCount)] : []),
    ...(commits > 0 ? [plural(commits, { one: '# commit', other: '# commits' })] : []),
  ]);
  const staying = omitted.map(({ path, reason }) => `${path} (${reasons[reason]})`);
  const target = revealHidden(branch);
  const [going, left] = [namedFirst(files, fileCount), namedFirst(staying, omittedCount)];
  return [
    t`This sends ${sent} to ${address}, as the new branch ${target}.`,
    ...(fileCount > 0 ? [t`Files: ${going}.`] : []),
    ...(omittedCount > 0 ? [t`Not sent: ${left}.`] : []),
    t`The folder and its branch stay as they are.`,
  ].join('\n\n');
}

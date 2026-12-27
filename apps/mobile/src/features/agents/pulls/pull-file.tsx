import { t } from '@lingui/core/macro';
import type { AgentPullRequestFile } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { memo } from 'react';
import { YStack } from 'tamagui';

import { FileFold } from '../changes/file-fold';
import { DiffView } from '../sessions/steps/diff-view';

type PullFileProps = {
  readonly id: string;
  readonly file: AgentPullRequestFile;
  readonly open: boolean;
  readonly onToggle: (path: string) => void;
};

function withoutLines({ hidden, kind }: AgentPullRequestFile): string {
  if (hidden === 'binary') return t`This is not text, so there are no lines to compare.`;
  if (hidden === 'large') return t`It changed too much for GitHub to send its lines.`;
  return kind === 'move' ? t`Its lines are the same.` : t`It has no changed lines.`;
}

export const PullFile = memo(function PullFile({ id, file, open, onToggle }: PullFileProps) {
  return (
    <FileFold file={file} open={open} onToggle={onToggle}>
      <YStack gap="$2">
        {file.diff || file.omitted || file.from ? (
          <DiffView id={`${id}/${file.path}`} change={file} isOnlyOne />
        ) : null}
        {file.diff || file.omitted ? null : (
          <Text fontSize="$2" color="$textMuted">
            {withoutLines(file)}
          </Text>
        )}
      </YStack>
    </FileFold>
  );
});

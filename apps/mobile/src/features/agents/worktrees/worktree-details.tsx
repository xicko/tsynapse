import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { FolderX } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { Fact } from '@/components/facts';
import { Notice } from '@/components/notice';

import { startHref } from '../agent-routes';
import { isRunning } from '../overview/arrange-sessions';

import { useWorktreeRemoval } from './use-worktree-removal';

type SessionProps = { readonly session: AgentSession };

export function WorktreeFacts({ session: { worktree } }: SessionProps) {
  if (!worktree) return null;
  const { directory, branch = '?', from, removed } = worktree;
  if (!directory)
    return (
      <Fact label={t`Worktree`} icon="worktrees">
        {t`Not made`}
      </Fact>
    );
  return (
    <>
      <Fact label={t`Worktree`} icon="worktrees" code={!removed}>
        {removed ? t`Removed` : directory}
      </Fact>
      <Fact label={t`Branch`} icon="branch" code>{t`${branch} from ${from}`}</Fact>
    </>
  );
}

export function RemoveWorktree({ session }: SessionProps) {
  const { askAndRemove, isPending } = useWorktreeRemoval(session);
  if (!session.worktree?.directory || session.worktree.removed) return null;
  const blocked = isRunning(session);
  return (
    <YStack items="flex-start" gap="$2" pt="$2">
      <Button
        icon={FolderX}
        busy={isPending}
        disabled={blocked}
        onPress={() => void askAndRemove()}
      >
        {t`Remove the worktree`}
      </Button>
      {blocked ? (
        <Text fontSize="$2" color="$textMuted">
          {t`Stop the agent first to remove its worktree.`}
        </Text>
      ) : null}
    </YStack>
  );
}

export function WorktreeGone({ session }: SessionProps) {
  return (
    <YStack gap="$2">
      <Notice
        title={t`The worktree was removed`}
        message={t`This session cannot continue without it. A new one can begin with the same prompt.`}
      />
      <Button onPress={() => router.push(startHref(session.id))}>{t`Start again`}</Button>
    </YStack>
  );
}

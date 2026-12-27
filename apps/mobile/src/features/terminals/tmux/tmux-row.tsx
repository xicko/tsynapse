import { t } from '@lingui/core/macro';
import type { TmuxSession } from '@tsynapse/api';
import { X } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';
import { useNow } from '@/time/use-now';

import { confirmEnd } from './confirm-end';
import { useEndTmux } from './tmux-queries';
import { sessionDetails, sessionTitle } from './tmux-text';

type TmuxRowProps = {
  readonly session: TmuxSession;
  readonly computer: string;
  readonly busy: boolean;
  readonly onOpen: () => void;
};

export function TmuxRow({ session, computer, busy, onOpen }: TmuxRowProps) {
  const ending = useEndTmux(session);
  const name = sessionTitle(session);
  const details = sessionDetails(session, useNow());

  const end = async () => {
    if (!(await confirmEnd({ name, computer, session }))) return;
    await ending
      .mutateOnce()
      ?.catch((error: unknown) => showFailure(t`Could not end “${name}”`, error));
  };

  return (
    <XStack gap="$2">
      <Button
        flex={1}
        minW={0}
        height="auto"
        minH="$row"
        px="$3"
        py="$2"
        justify="flex-start"
        aria-label={t`Open the tmux session ${name} on ${computer}, ${details}`}
        busy={busy}
        onPress={onOpen}
      >
        <YStack flex={1} minW={0} gap="$0.5">
          <Text fontWeight="600" text="left" numberOfLines={1}>
            {busy ? t`Opening ${name}…` : name}
          </Text>
          <Text fontSize="$2" color="$textMuted" text="left" numberOfLines={2}>
            {details}
          </Text>
        </YStack>
      </Button>
      <Button
        width="$row"
        height="auto"
        minH="$row"
        p={0}
        icon={X}
        aria-label={t`End the tmux session ${name} on ${computer}`}
        busy={ending.isPending}
        onPress={() => void end()}
      />
    </XStack>
  );
}

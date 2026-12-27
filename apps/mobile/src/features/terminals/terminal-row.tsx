import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import { X } from '@tamagui/lucide-icons';
import { Button, confirm, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/features/agents/text/plain-text';
import { useComputers } from '@/features/agents/use-computers';
import { ComputerMark } from '@/features/devices/computer-mark';
import { showFailure } from '@/hub/show-failure';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useCloseTerminal } from './terminals-queries';
import { sessionTitle } from './tmux/tmux-text';

type TerminalRowProps = {
  readonly terminal: Terminal;
  readonly computer: string;
  readonly title: string;
  readonly active: boolean;
  readonly onShow: () => void;
  readonly onClosed: () => void;
};

type Closing = { readonly computer: string; readonly running?: string | undefined };

export function confirmClose({ computer, running }: Closing): Promise<boolean> {
  return confirm({
    title: t`Close this terminal?`,
    message: running
      ? t`${{ program: revealHidden(running) }} runs in it on ${computer} and is ended.`
      : t`Programs that still run in it on ${computer} are ended.`,
    confirmLabel: t`Close terminal`,
    icon: 'power',
    because: 'lost',
  });
}

export function TerminalRow({
  terminal,
  computer,
  title,
  active,
  onShow,
  onClosed,
}: TerminalRowProps) {
  const closing = useCloseTerminal(terminal.id);
  const computers = useComputers();
  const { directory, createdAt, running, away, tmux, deviceId, nodeId } = terminal;
  const os = deviceId ? 'android' : computers.get(nodeId)?.os;
  const since = t`since ${{ time: clockTime(createdAt, useNow()) }}`;
  const details = [
    deviceId ? t`live over ADB` : '',
    away ? t`computer away` : '',
    tmux ? `tmux ${sessionTitle(tmux)}` : title,
    running ? t`${{ program: revealHidden(running) }} runs` : '',
    since,
    directory ? revealHidden(directory) : '',
  ]
    .filter(Boolean)
    .join(' · ');

  const close = async () => {
    if (!tmux && !(await confirmClose({ computer, running }))) return;
    await closing
      .mutateOnce()
      ?.then(onClosed, (error: unknown) => showFailure(t`Could not close the terminal`, error));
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
        look={active ? 'selected' : 'secondary'}
        aria-label={`${computer}, ${details}`}
        aria-current={active ? 'true' : undefined}
        onPress={onShow}
        icon={<ComputerMark id={deviceId ?? nodeId} os={os} />}
      >
        <YStack flex={1} minW={0} gap="$0.5">
          <Text fontWeight="600" text="left" numberOfLines={1}>
            {computer}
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
        aria-label={
          tmux
            ? t`Leave the tmux session ${{ name: sessionTitle(tmux) }} on ${computer}`
            : t`Close the terminal on ${computer}, ${since}`
        }
        busy={closing.isPending}
        onPress={() => void close()}
      />
    </XStack>
  );
}

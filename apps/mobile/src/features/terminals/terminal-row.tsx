import type { Terminal } from '@tsynapse/api';
import { X } from '@tamagui/lucide-icons';
import { confirm } from '@tsynapse/ui';
import { Button, Spinner, Text, XStack, YStack } from 'tamagui';

import { clockTime } from '@/features/agents/time';
import { revealHidden } from '@/features/agents/text/plain-text';
import { showFailure } from '@/hub/show-failure';

import { useCloseTerminal } from './terminals-queries';

type TerminalRowProps = {
  readonly terminal: Terminal;
  readonly computer: string;
  readonly title: string;
  readonly active: boolean;
  readonly onShow: () => void;
  readonly onClosed: () => void;
};

export function confirmClose(computer: string): Promise<boolean> {
  return confirm({
    title: 'Close this terminal?',
    message: `Programs that still run in it on ${computer} are ended.`,
    confirmLabel: 'Close terminal',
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
  const { directory, createdAt } = terminal;
  const since = `since ${clockTime(createdAt)}`;
  const details = [title, since, directory ? revealHidden(directory) : '']
    .filter(Boolean)
    .join(' · ');

  const close = async () => {
    if (!(await confirmClose(computer))) return;
    closing.mutate(undefined, {
      onSuccess: onClosed,
      onError: (error) => showFailure('Could not close the terminal', error),
    });
  };

  return (
    <XStack gap="$2">
      <Button
        flex={1}
        minW={0}
        height="auto"
        minH={52}
        px="$3"
        py="$2"
        justify="flex-start"
        themeInverse={active}
        aria-label={`${computer}, ${details}`}
        aria-current={active ? 'true' : undefined}
        onPress={onShow}
      >
        <YStack flex={1} minW={0} gap={2}>
          <Text fontWeight="600" text="left" numberOfLines={1}>
            {computer}
          </Text>
          <Text fontSize="$2" color="$color10" text="left" numberOfLines={2}>
            {details}
          </Text>
        </YStack>
      </Button>
      <Button
        width={52}
        height="auto"
        minH={52}
        p={0}
        icon={closing.isPending ? <Spinner size="small" color="$color" /> : X}
        aria-label={`Close the terminal on ${computer}, ${since}`}
        aria-busy={closing.isPending}
        onPress={() => void close()}
      />
    </XStack>
  );
}

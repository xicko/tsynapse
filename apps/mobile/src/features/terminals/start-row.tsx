import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { FolderOpen } from '@tamagui/lucide-icons';
import { Button, Card, SmoothHeight, Swap, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { ComputerMark } from '@/features/devices/computer-mark';
import { useWakeThen, type Waking } from '@/features/devices/waking/use-wake-then';
import { WakeThenButton } from '@/features/devices/waking/wake-then-button';
import { WakingNote } from '@/features/devices/waking/waking-note';
import { UnusableComputer } from '@/features/nodes/unusable-computer';

import { notOffered, type Host } from './hosts';

type OffHostProps = Pick<Host, 'node'> & { readonly outlook: string | undefined };
type SleepingHostProps = OffHostProps & { readonly waking: Waking };

function SleepingHost({ node, outlook, waking }: SleepingHostProps) {
  return (
    <Card p="$3">
      <XStack gap="$3" items="center">
        <ComputerMark id={node.id} os={node.os} />
        <YStack flex={1} minW={0}>
          <Text fontWeight="600" numberOfLines={1}>
            {node.displayName}
          </Text>
          <Text fontSize="$2" color="$textMuted">
            {[t`Off`, outlook].filter(Boolean).join('. ')}
          </Text>
        </YStack>
      </XStack>
      <WakeThenButton
        waking={waking}
        wake={t`Wake and open`}
        join={t`Open when it is on`}
        label={node.displayName}
      />
      <WakingNote waking={waking} />
    </Card>
  );
}

type StartRowProps = {
  readonly host: Host;
  readonly busy: boolean;
  readonly here: boolean;
  readonly outlook: string | undefined;
  readonly onOpen: () => void;
  readonly onChooseFolder: () => void;
};

type UsableHostProps = Omit<StartRowProps, 'here' | 'outlook'>;

type OpenButtonProps = {
  readonly on: Pick<Device, 'id' | 'os' | 'displayName'>;
  readonly busy: boolean;
  readonly onOpen: () => void;
};

export function OpenButton({ on: { id, os, displayName: name }, busy, onOpen }: OpenButtonProps) {
  return (
    <Button
      flex={1}
      minW={0}
      height="auto"
      minH="$row"
      px="$3"
      justify="flex-start"
      icon={<ComputerMark id={id} os={os} />}
      aria-label={t`Open a terminal on ${name}`}
      busy={busy}
      onPress={onOpen}
    >
      <Button.Text grow={1} text="left" numberOfLines={1}>
        {busy ? t`Opening on ${name}…` : name}
      </Button.Text>
    </Button>
  );
}

function UsableHost({ host: { node }, busy, onOpen, onChooseFolder }: UsableHostProps) {
  const name = node.displayName;
  return (
    <XStack gap="$2">
      <OpenButton on={node} busy={busy} onOpen={onOpen} />
      <Button
        width="$row"
        height="auto"
        minH="$row"
        p={0}
        icon={FolderOpen}
        aria-label={t`Open in a folder on ${name}`}
        onPress={onChooseFolder}
      />
    </XStack>
  );
}

export function StartRow({ here, outlook, ...rest }: StartRowProps) {
  const { node, obstacle, sleeps = false } = rest.host;
  const waking = useWakeThen({
    computers: [node.id],
    isReady: () => obstacle === undefined,
    about: node.id,
    here,
    then: t`Then the terminal opens by itself.`,
    go: rest.onOpen,
  });
  const shown = waking.waiting || sleeps ? 'asleep' : obstacle ? 'unusable' : 'usable';
  return (
    <SmoothHeight>
      <YStack gap="$2">
        <Swap at={shown}>
          {shown === 'asleep' ? (
            <SleepingHost node={node} outlook={outlook} waking={waking} />
          ) : obstacle ? (
            <UnusableComputer
              node={node}
              obstacle={obstacle}
              notOffered={notOffered}
              outlook={outlook}
            />
          ) : (
            <UsableHost {...rest} />
          )}
        </Swap>
        {shown === 'asleep' ? null : <WakingNote waking={waking} />}
      </YStack>
    </SmoothHeight>
  );
}

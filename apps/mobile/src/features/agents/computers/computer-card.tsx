import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Button, Card, Name, oneLineOrTwo, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { systemOf } from '@/features/devices/device-facts';
import { DeviceMark } from '@/features/devices/device-mark';
import { powerStateOf } from '@/features/devices/power/power-view';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useComputerActions, type ComputerAction } from './computer-actions';

function stateOf(device: Device, now: number): string {
  const { online, lastSeenAt } = device;
  if (online || !lastSeenAt) return online ? t`Online` : t`Offline`;
  return t`Offline, seen ${{ timeAgo: timeAgo(lastSeenAt, now) }}`;
}

type ActionButtonProps = { readonly action: ComputerAction; readonly computer: string };

function ActionButton({ action, computer }: ActionButtonProps) {
  const { label, icon, blocked, busy = false, run } = action;
  return (
    <Button
      {...(icon ? { icon } : {})}
      busy={busy}
      disabled={blocked !== undefined}
      aria-label={`${label}, ${computer}`}
      onPress={run}
    >
      {label}
    </Button>
  );
}

type ComputerButtonsProps = { readonly device: Device; readonly directory?: string };

export function ComputerButtons({ device, directory }: ComputerButtonsProps) {
  const actions = useComputerActions(device, directory);
  const reason = actions.find(({ blocked }) => blocked !== undefined)?.blocked;
  if (actions.length === 0) return null;
  return (
    <YStack gap="$2">
      <XStack gap="$2" flexWrap="wrap">
        {actions.map((action) => (
          <ActionButton key={action.name} action={action} computer={device.displayName} />
        ))}
      </XStack>
      {reason ? (
        <Text fontSize="$2" color="$textMuted">
          {`${reason}.`}
        </Text>
      ) : null}
    </YStack>
  );
}

export function ComputerCard({ device }: { readonly device: Device }) {
  const now = useNow();
  const state = powerStateOf(device) ?? stateOf(device, now);
  return (
    <Card p="$3" gap="$3" role="group" aria-label={device.displayName}>
      <XStack gap="$3" items="center">
        <DeviceMark device={device} />
        <YStack flex={1} minW={0}>
          <Name fontWeight="600" lines={1}>
            {device.displayName}
          </Name>
          <Text fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
            {`${state} · ${systemOf(device)}`}
          </Text>
        </YStack>
      </XStack>
      <ComputerButtons device={device} />
    </Card>
  );
}

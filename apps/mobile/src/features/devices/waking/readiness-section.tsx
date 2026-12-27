import type { Device, WakeCheck, WakeReadiness } from '@tsynapse/api';
import { CircleAlert, CircleCheck, CircleHelp } from '@tamagui/lucide-icons';
import { Card, scale, Section } from '@tsynapse/ui';
import { Text, View, XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
import { useNode } from '@/features/nodes/nodes-queries';
import { timeAgo } from '@/time/format-time';

import { CopyButton } from '../copy-button';
import { isComputer } from '../device-facts';

import { fixOf, unreadOf } from './readiness';

const looks = {
  ready: { icon: CircleCheck, color: '$successText', title: 'Ready to wake' },
  'not-ready': { icon: CircleAlert, color: '$warningText', title: 'Not ready to wake' },
  unknown: { icon: CircleHelp, color: '$textMuted', title: 'Not known whether it can wake' },
} as const;

const firmware =
  'Nothing can tell from here whether its BIOS or UEFI leaves the network card on. Try it once while somebody is there.';
const afterShutdown = 'A Mac wakes from sleep, but not after it was shut down.';
const nothingRead = 'Known once the computer was on with tsynapse up to date.';
const notOffered = 'tsynapse is not set up for waking there.';

type FixRowProps = {
  readonly check: WakeCheck;
  readonly device: Device;
  readonly number?: number;
};

function FixRow({ check, device, number }: FixRowProps) {
  const { title, help, command } = fixOf(check, device);
  return (
    <YStack gap="$1">
      <Text fontSize="$3" fontWeight="600">
        {number === undefined ? title : `${number}. ${title}`}
      </Text>
      <Text fontSize="$2" color="$textMuted">
        {help}
      </Text>
      {command ? (
        <XStack items="center" gap="$2" pl="$3" bg="$control" rounded="$4">
          <PlainText code flex={1} minW={0} fontSize="$2">
            {command}
          </PlainText>
          <CopyButton iconOnly label="Copy the command" text={command} />
        </XStack>
      ) : null}
    </YStack>
  );
}

function Checks({
  device,
  readiness,
}: {
  readonly device: Device;
  readonly readiness: WakeReadiness;
}) {
  const missing = readiness.checks.filter(({ state }) => state === 'missing');
  const limited = readiness.checks.filter(({ state }) => state === 'limited');
  const unread = unreadOf(readiness.checks);
  return (
    <>
      {missing.map((check, index) => (
        <FixRow
          key={check.name}
          check={check}
          device={device}
          {...(missing.length > 1 ? { number: index + 1 } : {})}
        />
      ))}
      {limited.map((check) => (
        <FixRow key={check.name} check={check} device={device} />
      ))}
      {unread.length > 0 ? (
        <Text fontSize="$2" color="$textMuted">
          {`It could not read ${unread.join(', ')}.`}
        </Text>
      ) : null}
    </>
  );
}

type ReadinessSectionProps = { readonly device: Device; readonly now: number };

export function ReadinessSection({ device, now }: ReadinessSectionProps) {
  const { wakeReadiness: readiness, wakeHelp, hostsHub } = device;
  const node = useNode(device.id);
  if (!isComputer(device) || hostsHub || !wakeHelp) return null;
  const { icon: Icon, color, title } = looks[readiness?.state ?? 'unknown'];
  const whyUnread = !node || node.capabilities.includes('wake') ? nothingRead : notOffered;
  const isMac = readiness?.checks.some(({ name }) => name === 'network-access');
  return (
    <Section label="Waking">
      <Card gap="$3">
        <XStack gap="$3" items="center">
          <View shrink={0}>
            <Icon size={scale.icon.large} color={color} />
          </View>
          <YStack flex={1} minW={0}>
            <Text fontSize="$3" fontWeight="600">
              {title}
            </Text>
            <Text fontSize="$2" color="$textMuted">
              {readiness ? `Read ${timeAgo(readiness.readAt, now)}` : whyUnread}
            </Text>
          </YStack>
        </XStack>
        {readiness ? <Checks device={device} readiness={readiness} /> : null}
        {readiness ? (
          <Text fontSize="$2" color="$textMuted">
            {isMac ? afterShutdown : firmware}
          </Text>
        ) : null}
      </Card>
    </Section>
  );
}

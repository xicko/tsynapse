import { t } from '@lingui/core/macro';
import type { Device, WakeCheck, WakeReadiness } from '@tsynapse/api';
import { CircleAlert, CircleCheck, CircleHelp } from '@tamagui/lucide-icons';
import { Card, scale, Section, Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { CommandToCopy } from '@/components/copy-button';
import { useNode } from '@/features/nodes/nodes-queries';
import { timeAgo } from '@/time/format-time';

import { isComputer } from '../device-facts';

import { fixOf, unreadOf, whyUnread } from './readiness';

const looks = {
  ready: { icon: CircleCheck, color: '$successText', title: t`Ready to wake` },
  'not-ready': { icon: CircleAlert, color: '$warningText', title: t`Not ready to wake` },
  unknown: { icon: CircleHelp, color: '$textMuted', title: t`Not known whether it can wake` },
} as const;

const firmware = t`Nobody can see from here whether its BIOS or UEFI leaves the network card on. Try it once while somebody is there.`;
const program = 'tsyn';
const afterShutdown = t`A Mac wakes from sleep, but not after it was shut down.`;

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
      {command ? <CommandToCopy command={command} /> : null}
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
          {t`It could not read ${{ join: unread.join(', ') }}.`}
        </Text>
      ) : null}
    </>
  );
}

function WakesNobody() {
  return (
    <YStack gap="$1">
      <Text fontSize="$3" fontWeight="600">
        {t`It cannot wake other computers`}
      </Text>
      <Text fontSize="$2" color="$textMuted">
        {t`macOS does not let tsynapse use the local network. Allow ${{ program }} under System Settings > Privacy & Security > Local Network.`}
      </Text>
    </YStack>
  );
}

type ReadinessSectionProps = { readonly device: Device; readonly now: number };

export function ReadinessSection({ device, now }: ReadinessSectionProps) {
  const { wakeReadiness: readiness, wakeHelp, hostsHub, cannotWakeOthers } = device;
  const node = useNode(device.id);
  if (!isComputer(device) || hostsHub || !wakeHelp) {
    return cannotWakeOthers ? (
      <Section label={t`Waking`}>
        <Card>
          <WakesNobody />
        </Card>
      </Section>
    ) : null;
  }
  const { icon: Icon, color, title } = looks[readiness?.state ?? 'unknown'];
  const isMac = readiness?.checks.some(({ name }) => name === 'network-access');
  return (
    <Section label={t`Waking`}>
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
              {readiness ? t`Read ${{ timeAgo: timeAgo(readiness.readAt, now) }}` : whyUnread(node)}
            </Text>
          </YStack>
        </XStack>
        {readiness ? <Checks device={device} readiness={readiness} /> : null}
        {readiness ? (
          <Text fontSize="$2" color="$textMuted">
            {isMac ? afterShutdown : firmware}
          </Text>
        ) : null}
        {cannotWakeOthers ? <WakesNobody /> : null}
      </Card>
    </Section>
  );
}

import { plural, t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { MapPin, ScanEye } from '@tamagui/lucide-icons';
import { endGoesBelow, oneLineOrTwo, scale, StatusDot, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { PixelRatio } from 'react-native';
import { XStack } from 'tamagui';

import { shortTime, timeAgo } from '@/time/format-time';

import { batteryState } from './battery-facts';
import { LevelMark } from './battery-mark';
import { hasBattery, inUseNow, mainAddress, ownerOf, systemOf } from './device-facts';
import { powerStateOf } from './power/power-view';
import { wakeResultOf } from './wake-result';

const quiet = { fontSize: '$2', color: '$textMuted', text: 'left' } as const;
const isSaid = (part: string | false | undefined): part is string => Boolean(part);
const heightOfALine = () => scale.lineHeight['2'] * PixelRatio.getFontScale();

export function workOf(agents: number): string {
  return plural(agents, { one: '# agent is working', other: '# agents are working' });
}

function stateOf(device: Device, agents: number, now: number): string {
  const { online, lastSeenAt, inUseSince } = device;
  const powerState = powerStateOf(device);
  if (powerState) return powerState;
  if (!online) {
    if (wakeResultOf(device)?.open === true) return t`Waking…`;
    return lastSeenAt ? t`Seen ${{ timeAgo: timeAgo(lastSeenAt, now) }}` : t`Never seen`;
  }
  if (!inUseSince) return agents > 0 ? workOf(agents) : t`Online`;
  const work = agents > 0 && plural(agents, { one: '# agent', other: '# agents' });
  return [inUseNow, work].filter(Boolean).join(' · ');
}

function aboutOf(device: Device, usualOwner: string | undefined, now: number): readonly string[] {
  const { battery, belongsToOther, config, facts, online } = device;
  const isOld = online && battery && batteryState(battery, now) === 'old';
  const hasOtherOwner = usualOwner !== undefined && ownerOf(device) !== usualOwner;
  const parts = [
    isOld && shortTime(battery.measuredAt, now),
    (belongsToOther || hasOtherOwner) && ownerOf(device),
    facts?.model,
    systemOf(device),
    !facts?.model && mainAddress(device),
    !config.batterySyncEnabled && hasBattery(device) && t`Battery sync off`,
  ];
  return [...new Set(parts.filter(isSaid))];
}

function OnlyWhole({ parts }: { readonly parts: readonly string[] }) {
  const lines = oneLineOrTwo();
  return (
    <XStack
      {...textBeforeAnEnd()}
      minH={heightOfALine()}
      maxH={lines * heightOfALine()}
      flexWrap="wrap"
      content="flex-start"
      columnGap="$1"
      overflow="hidden"
    >
      {parts.map((part, index) => (
        <Text key={part} {...quiet} numberOfLines={lines} maxW="100%">
          {index === 0 ? part : `· ${part}`}
        </Text>
      ))}
    </XStack>
  );
}

type DeviceLinesProps = {
  readonly device: Device;
  readonly usualOwner: string | undefined;
  readonly now: number;
  readonly agents: number;
  readonly hasMockLocation: boolean;
};

export function DeviceLines({
  device,
  usualOwner,
  now,
  agents,
  hasMockLocation,
}: DeviceLinesProps) {
  const { battery, online } = device;
  return (
    <>
      <XStack items="center" gap="$1.5">
        <StatusDot tone={online ? 'success' : 'neutral'} />
        <Text {...quiet} numberOfLines={oneLineOrTwo()} shrink={1} minW={0}>
          {stateOf(device, agents, now)}
        </Text>
        {device.controlledBy ? (
          <ScanEye aria-hidden testID="controlled" size="$icon.small" shrink={0} color="$accent" />
        ) : null}
        {hasMockLocation ? (
          <MapPin aria-hidden testID="mocked" size="$icon.small" shrink={0} color="$accent" />
        ) : null}
      </XStack>
      <XStack {...endGoesBelow} items="center" columnGap="$2">
        {battery ? <LevelMark battery={battery} now={now} /> : null}
        <OnlyWhole parts={aboutOf(device, usualOwner, now)} />
      </XStack>
    </>
  );
}

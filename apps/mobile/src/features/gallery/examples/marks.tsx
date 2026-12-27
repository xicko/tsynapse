import { Bot, File, Laptop } from '@tamagui/lucide-icons';
import {
  Badge,
  type BadgeTone,
  ChosenMark,
  oneOff,
  PlatformIcon,
  type RingState,
  scale,
  StateRing,
  StatusDot,
  Text,
  TextPart,
} from '@tsynapse/ui';
import { Avatar } from '@tsynapse/ui/show/avatar';
import { Keys } from '@tsynapse/ui/show/keys';
import { XStack, YStack } from 'tamagui';

import { Character } from '@/characters/character';
import { characters } from '@/characters/characters';
import { PlainText } from '@/components/plain-text-view';
import { OnlineBadge } from '@/features/devices/device-badges';
import { DeviceMark } from '@/features/devices/device-mark';
import { FileBadge, IconBadge } from '@/features/files/file-badge';
import { AppIcon } from '@/features/notifications/app-icon';

import type { Examples } from '../catalog';
import { InLine, type ShownProps, State } from '../example';
import { deviceWith } from '../mock-parts';

const withHiddenLetters = 'pay\u200bpal and \u202egnp.exe';
const systems = ['windows', 'macOS', 'linux', 'android', 'iOS'];

const nights = [0, 1, 2, 3, 4].map((second) => `2026-12-27T10:00:0${second}Z`);
const characterStates = ['online', 'inUse', 'working', 'offline', 'glad', 'waking'] as const;

function FileBadges({ data }: ShownProps) {
  return (
    <InLine>
      <FileBadge name="report.pdf" mediaType="application/pdf" />
      <FileBadge name="picture.png" mediaType="image/png" picture={data.picture} />
      <FileBadge name="film.mp4" mediaType="video/mp4" />
      <FileBadge name="unknown" />
      <IconBadge icon={File} />
    </InLine>
  );
}

function AppIcons({ data }: ShownProps) {
  return (
    <InLine>
      {data.items.slice(0, 8).map(({ key, title }) => (
        <AppIcon key={key} name={title} url={undefined} />
      ))}
      <AppIcon name="With a picture" url={data.picture} />
    </InLine>
  );
}

function Characters() {
  return (
    <InLine>
      {characters.slice(0, 6).map((character, index) => (
        <Character
          key={character.name}
          character={character}
          state={characterStates[index % characterStates.length] ?? 'online'}
        />
      ))}
      {characters.slice(6, 12).map((character, index) => (
        <Character
          key={character.name}
          character={character}
          state={characterStates[index % characterStates.length] ?? 'online'}
          small={index < 3 ? 'row' : 'line'}
        />
      ))}
      {characters
        .slice(0, 1)
        .flatMap((character) =>
          nights.map((night) => (
            <Character key={night} character={character} state="offline" asleepSince={night} />
          )),
        )}
    </InLine>
  );
}

function DeviceMarks({ data }: ShownProps) {
  const name = data.items[0]?.title ?? '';
  return (
    <InLine>
      {systems.map((os) => (
        <DeviceMark key={os} device={deviceWith(name, os)} />
      ))}
      <DeviceMark device={deviceWith(name, 'linux', false)} />
    </InLine>
  );
}

function OnlineBadges() {
  return (
    <InLine>
      <OnlineBadge online />
      <OnlineBadge online isInUse />
      <OnlineBadge online={false} />
    </InLine>
  );
}

const textSizes = ['$0.5', '$1', '$2', '$3', '$4', '$5', '$6', '$7'] as const;

const iconSizes = ['$icon.small', '$icon.standard', '$icon.large'] as const;

function measuresOf(size: (typeof textSizes)[number]): string {
  const step = size.slice(1) as keyof typeof scale.fontSize;
  return `${size}, ${scale.fontSize[step]} in ${scale.lineHeight[step]}`;
}

function Texts({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      {textSizes.map((size) => (
        <State key={size} name={measuresOf(size)}>
          <Text fontSize={size}>
            {data.line} <TextPart fontWeight="600">{data.labels[0]}</TextPart>
          </Text>
        </State>
      ))}
    </YStack>
  );
}

function PlainTexts({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      <PlainText>{data.line}</PlainText>
      <State name="code">
        <PlainText code>{data.address}</PlainText>
      </State>
      <State name="hidden letters become visible">
        <PlainText>{withHiddenLetters}</PlainText>
      </State>
    </YStack>
  );
}

function Icons() {
  return (
    <InLine>
      {iconSizes.map((size) => (
        <State key={size} name={size}>
          <Bot size={size} color="$color" />
        </State>
      ))}
    </InLine>
  );
}

const tones: readonly BadgeTone[] = [
  'neutral',
  'accent',
  'info',
  'success',
  'warning',
  'danger',
  'violet',
  'cyan',
];

const rings: readonly RingState[] = ['waiting', 'working', 'done', 'failed', 'stopped'];

const platforms = ['windows', 'macos', 'linux', 'android', 'unknown'];

const large = oneOff(28, 'large enough to judge its lines');

function Badges({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      {tones.map((tone) => (
        <XStack key={tone} flexWrap="wrap" gap="$2">
          {data.labels.map((label, index) => (
            <Badge key={index} tone={tone}>
              {label}
            </Badge>
          ))}
        </XStack>
      ))}
      <State name="with a number">
        <Badge tone="accent">{data.count.toLocaleString()}</Badge>
      </State>
    </YStack>
  );
}

function Dots() {
  return (
    <XStack gap="$3">
      {tones.map((tone) => (
        <StatusDot key={tone} tone={tone} label={tone} />
      ))}
    </XStack>
  );
}

function Rings() {
  return (
    <XStack gap="$4" flexWrap="wrap">
      {rings.map((state) => (
        <YStack key={state} items="center" gap="$1">
          <StateRing state={state} size={large} />
          <Text fontSize="$1" color="$textMuted">
            {state}
          </Text>
        </YStack>
      ))}
    </XStack>
  );
}

function Platforms() {
  return (
    <XStack gap="$4" flexWrap="wrap">
      {platforms.map((platform) => (
        <YStack key={platform} items="center" gap="$1">
          <PlatformIcon platform={platform} />
          <Text fontSize="$1" color="$textMuted">
            {platform}
          </Text>
        </YStack>
      ))}
    </XStack>
  );
}

const mostAvatars = 12;

function Avatars({ data }: ShownProps) {
  return (
    <InLine>
      <Avatar size="large" name={data.address} picture={data.picture} />
      {data.items.slice(0, mostAvatars).map(({ key, title }) => (
        <Avatar key={key} name={title} />
      ))}
      <Avatar square name="App" label="The app" />
      <Avatar square name="Laptop" icon={<Laptop size="$icon.large" color="$color" />} />
      <Avatar size="small" name="Small one" />
    </InLine>
  );
}

function BusyAvatar({ data }: ShownProps) {
  return <Avatar name={data.address} picture="data:image/png;base64,AAAA" />;
}

const wayToSearch = [['Ctrl', 'K']];

const manyWays = [['⌘', '⇧', 'P'], ['/'], ['Shift', 'F10']];

export const examples: Examples<'marks'> = {
  Text: { Shown: Texts, states: 'only shows' },
  PlainText: { Shown: PlainTexts, states: 'only shows' },
  Keys: {
    Shown: () => (
      <InLine>
        <Keys ways={wayToSearch} />
        <Keys ways={manyWays} />
      </InLine>
    ),
    states: 'only shows',
  },
  Badge: { Shown: Badges, states: 'only shows' },
  StatusDot: { Shown: Dots, states: 'only shows' },
  StateRing: { Shown: Rings, states: 'only shows' },
  ChosenMark: { Shown: () => <ChosenMark size={large} />, states: 'only shows' },
  Avatar: {
    Shown: Avatars,
    states: {
      disabled: 'it only shows',
      busy: BusyAvatar,
      error: BusyAvatar,
      empty: () => <Avatar name="" />,
    },
  },
  PlatformIcon: { Shown: Platforms, states: 'only shows' },
  'Icon sizes': { Shown: Icons, states: 'only shows' },
  FileBadge: { Shown: FileBadges, states: 'only shows' },
  AppIcon: { Shown: AppIcons, states: 'only shows' },
  Character: { Shown: Characters, states: 'only shows' },
  DeviceMark: { Shown: DeviceMarks, states: 'only shows' },
  OnlineBadge: { Shown: OnlineBadges, states: 'only shows' },
};

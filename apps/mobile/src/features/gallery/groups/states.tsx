import {
  Badge,
  type BadgeTone,
  Button,
  ChosenMark,
  EmptyState,
  ErrorState,
  LoadingState,
  OfflineState,
  oneOff,
  PlatformIcon,
  Problem,
  type RingState,
  StaleNotice,
  StateRing,
  StatusDot,
  Text,
} from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { NeedsUpdate } from '@/components/needs-update';
import { Notice } from '@/components/notice';

import { nothingHappens, State, type ShownProps, type SpecimenGroup } from '../specimen';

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

function Page({ children }: { readonly children: ReactNode }) {
  return (
    <View
      minH="$12"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      rounded="$4"
      overflow="hidden"
    >
      {children}
    </View>
  );
}

function Loading({ data }: ShownProps) {
  return (
    <Page>
      <LoadingState message={data.line} />
    </Page>
  );
}

function Empty({ data }: ShownProps) {
  return (
    <Page>
      <EmptyState title={data.line} message={data.text}>
        <Button onPress={nothingHappens}>{data.labels[0]}</Button>
      </EmptyState>
    </Page>
  );
}

function TooOld({ data }: ShownProps) {
  return (
    <Page>
      <NeedsUpdate computer={data.line} />
    </Page>
  );
}

function Failed({ data }: ShownProps) {
  return (
    <Page>
      <ErrorState title={data.line} message={data.problem} onRetry={nothingHappens} />
    </Page>
  );
}

function Offline({ data }: ShownProps) {
  return (
    <Page>
      <OfflineState title={data.line} message={data.problem} onRetry={nothingHappens} />
    </Page>
  );
}

function Stale({ data }: ShownProps) {
  return <StaleNotice message={data.problem} onRetry={nothingHappens} />;
}

function Problems({ data }: ShownProps) {
  return (
    <YStack gap="$2">
      <Problem>{data.problem}</Problem>
      <Problem tone="warning">{data.problem}</Problem>
    </YStack>
  );
}

function Notices({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      <Notice title={data.line} message={data.text} />
      <Notice title={data.line} message={data.problem} tone="error">
        <Button onPress={nothingHappens}>{data.labels[0]}</Button>
      </Notice>
      <Failure what={data.labels[0] ?? ''} error={new Error(data.problem)} />
    </YStack>
  );
}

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

export const states: SpecimenGroup = {
  title: 'States and marks',
  specimens: [
    { name: 'LoadingState', Shown: Loading },
    { name: 'EmptyState', Shown: Empty },
    { name: 'NeedsUpdate', Shown: TooOld },
    { name: 'ErrorState', Shown: Failed },
    { name: 'OfflineState', Shown: Offline },
    { name: 'StaleNotice', Shown: Stale },
    { name: 'Problem', Shown: Problems },
    { name: 'Notice', also: ['Failure'], Shown: Notices },
    { name: 'Badge', Shown: Badges },
    { name: 'StatusDot', Shown: Dots },
    { name: 'StateRing', Shown: Rings },
    { name: 'ChosenMark', Shown: () => <ChosenMark size={large} /> },
    { name: 'PlatformIcon', Shown: Platforms },
  ],
};

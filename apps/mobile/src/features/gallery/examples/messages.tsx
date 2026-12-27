import {
  Button,
  Card,
  EmptyState,
  ErrorState,
  LoadingState,
  OfflineState,
  Problem,
  showToast,
  StaleNotice,
} from '@tsynapse/ui';
import { LoadingShape, Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonCard } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup, SkeletonRows } from '@tsynapse/ui/show/skeleton-rows';
import { Waiting } from '@tsynapse/ui/show/waiting';
import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { EmptyPage } from '@/components/empty-page';
import { Failure } from '@/components/failure';
import { NeedsUpdate } from '@/components/needs-update';
import { Notice } from '@/components/notice';
import { SendingLine } from '@/components/sending-line';

import type { Examples } from '../catalog';
import { nothingHappens, type ShownProps } from '../example';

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

function EmptyPages({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      <Page>
        <EmptyPage title={data.line} message={data.text} />
      </Page>
      <Page>
        <EmptyPage isPlain title={data.line} message={data.text} />
      </Page>
    </YStack>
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

function Toasts({ data }: ShownProps) {
  const [label = ''] = data.labels;
  return (
    <XStack gap="$2" flexWrap="wrap">
      <Button onPress={() => showToast({ title: data.line })}>Only a title</Button>
      <Button onPress={() => showToast({ title: data.line, message: data.text })}>
        With a message
      </Button>
      <Button onPress={() => showToast({ title: data.line, message: data.text, tone: 'info' })}>
        Something began
      </Button>
      <Button
        onPress={() => showToast({ title: data.line, message: data.problem, tone: 'warning' })}
      >
        Not sure
      </Button>
      <Button onPress={() => showToast({ title: data.line, message: data.problem, tone: 'error' })}>
        A problem
      </Button>
      <Button
        onPress={() => showToast({ title: data.line, action: { label, onPress: nothingHappens } })}
      >
        With a button
      </Button>
    </XStack>
  );
}

const asksAgain = {
  disabled: 'one can always ask again',
  busy: 'the page shows that it loads',
  error: 'it is the error itself',
  empty: 'without a problem it is not there',
};

export const examples: Examples<'messages'> = {
  showToast: {
    Shown: Toasts,
    states: {
      disabled: 'it is there for a moment, or not at all',
      busy: 'one says that something began, and the next how it ended',
      error: 'it has a tone for a problem',
      empty: 'it always has a title',
    },
  },
  Notice: { Shown: Notices, states: 'only shows' },
  Problem: { Shown: Problems, states: 'only shows' },
  StaleNotice: { Shown: Stale, states: asksAgain },
  LoadingState: { Shown: Loading, states: 'only shows' },
  Waiting: {
    Shown: ({ data }) => (
      <YStack gap="$3">
        <Waiting label={data.line} />
        <Waiting wordless label="Waiting without words" />
        <Waiting atOnce label="Seen at once" />
      </YStack>
    ),
    states: 'only shows',
  },
  SendingLine: { Shown: SendingLine, states: 'only shows' },
  Skeleton: {
    Shown: () => (
      <LoadingShape label="Loading a card">
        <Card>
          <XStack gap="$3" items="center">
            <Skeleton width="$7" height="$7" rounded="$round" />
            <YStack flex={1}>
              <SkeletonText size="$4" />
              <SkeletonText size="$2" lines={2} at={1} />
            </YStack>
          </XStack>
        </Card>
      </LoadingShape>
    ),
    states: 'only shows',
  },
  SkeletonRows: {
    Shown: () => (
      <YStack gap="$3">
        <SkeletonRows icon label="Loading devices" rows={3} />
        <SkeletonRows icon={36} label="Loading notes" rows={2} detail={false} />
        <LoadingShape label="Loading apps">
          <SkeletonGroup heading icon detail={3} end={48} rows={2} />
        </LoadingShape>
      </YStack>
    ),
    states: 'only shows',
  },
  SkeletonCard: {
    Shown: () => (
      <LoadingShape label="Loading todos">
        <SkeletonCard lines={['$4', '$2', '$2']} buttons={2} />
      </LoadingShape>
    ),
    states: 'only shows',
  },
  EmptyState: { Shown: Empty, states: 'only shows' },
  EmptyPage: { Shown: EmptyPages, states: 'only shows' },
  ErrorState: { Shown: Failed, states: asksAgain },
  OfflineState: { Shown: Offline, states: asksAgain },
  NeedsUpdate: { Shown: TooOld, states: 'only shows' },
};

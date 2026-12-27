import type { Settings } from '@tsynapse/api';
import { Reveal, Swap, Text } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { useState } from 'react';
import { ScrollView, View, YStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { useSettings } from '@/features/settings/settings-queries';
import { GroupedList } from '@/queries/grouped-list';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { withData, withRows } from '@/queries/with-data';
import { useNow } from '@/time/use-now';

import { ClipComposer } from './clip-composer';
import { ClipboardProblem } from './clipboard-problem';
import { useClips } from './clip-queries';
import { ClipRow } from './clip-row';
import { entriesOf, groupsOf } from './copied-groups';
import { KeptHere } from './kept-here';
import { usePins } from './pin-queries';
import { PinRow } from './pin-row';
import { PictureRow } from './picture-row';
import { PinnedGroup } from './pinned-group';
import { SearchRow } from './search-row';
import { SendTileRow } from './send-tile-row';
import { ShareSwitch } from './share-switch';
import { TakeCopiesRow } from './take-copies-row';
import { useDeviceName } from './use-device-name';

const wholePage = { flex: 1 };

const nothingYet = {
  title: 'Nothing here yet',
  message: 'What you copy is here for a day.',
};

const nothingElse = { ...nothingYet, title: 'No other texts', isPlain: true };

type PartProps = { readonly settings: Settings };

function NotShared({ settings }: PartProps) {
  return (
    <ScrollView>
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <YStack gap="$3" px="$1">
          <Text role="heading" fontSize="$6" fontWeight="600">
            One clipboard for all your devices
          </Text>
          <Text fontSize="$3" color="$textMuted">
            What you copy on a computer goes to all your devices.
          </Text>
        </YStack>
        <ShareSwitch settings={settings} />
        <PinnedGroup />
      </PageColumn>
    </ScrollView>
  );
}

function Shared({ settings }: PartProps) {
  const [typed, setTyped] = useState('');
  const search = useSettled(typed.trim());
  const now = useNow();
  const clips = useClips(search, settings.clipboardPictures !== undefined);
  const pinned = usePins();
  const { data: pins = [], isOffered: canPin, isFetched: knowsPins } = pinned;
  const missesPins = useTellMissing(pinned, 'pinned texts');
  const nameOf = useDeviceName();
  const entries = knowsPins && clips.data ? entriesOf(pins, clips.data, search, now) : undefined;
  const nothingFound = {
    title: 'Nothing found',
    message: `No text here has "${search}" in it.`,
    isPlain: true,
  };

  const header = (
    <YStack gap="$3" pb="$4">
      <YStack gap="$2">
        <ClipComposer withPictures={settings.clipboardPictures === true} />
        <ClipboardProblem />
      </YStack>
      <KeptHere now={now} />
      <Reveal open={typed !== '' || entries?.length !== 0} inGap="$3">
        <SearchRow typed={typed} onType={setTyped} />
      </Reveal>
      <View>
        <ShareSwitch settings={settings} />
        <TakeCopiesRow />
        <SendTileRow />
      </View>
    </YStack>
  );
  return (
    <GroupedList
      query={withRows(clips, entries)}
      header={header}
      headerStays
      loading="Loading what you copied…"
      shape={<SkeletonGroup heading end={18} />}
      failed="Could not load what you copied"
      empty={search ? nothingFound : missesPins ? nothingElse : nothingYet}
      keyOf={({ id }) => id}
      groupsOf={(items) => groupsOf(items, now)}
      renderItem={({ clip, pin }) =>
        pin ? (
          <PinRow pin={pin} device={nameOf(pin)} />
        ) : clip.picture ? (
          <PictureRow clip={clip} picture={clip.picture} device={nameOf(clip)} now={now} />
        ) : (
          <ClipRow clip={clip} device={nameOf(clip)} now={now} canPin={canPin} />
        )
      }
    />
  );
}

export function CopiedScreen() {
  const { query, settings } = useSettings();
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={withData(query, settings)}
        loading="Looking at your clipboard…"
        failed="Could not load your clipboard"
      >
        {(current) => {
          if (current.clipboardShared === undefined) {
            return <NeedsUpdate />;
          }
          return (
            <Swap at={current.clipboardShared ? 'on' : 'off'} style={wholePage}>
              {current.clipboardShared ? (
                <Shared settings={current} />
              ) : (
                <NotShared settings={current} />
              )}
            </Swap>
          );
        }}
      </QueryView>
    </View>
  );
}

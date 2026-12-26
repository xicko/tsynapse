import type { Settings } from '@tsynapse/api';
import { EmptyState, Reveal, Swap } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView, Text, View, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { useSettings } from '@/features/settings/settings-queries';
import { GroupedList } from '@/queries/grouped-list';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { ClipComposer } from './clip-composer';
import { ClipboardProblem } from './clipboard-problem';
import { useClips } from './clip-queries';
import { ClipRow } from './clip-row';
import { entriesOf, groupsOf } from './copied-groups';
import { KeptHere } from './kept-here';
import { usePins } from './pin-queries';
import { PinRow } from './pin-row';
import { PinnedGroup } from './pinned-group';
import { SearchRow } from './search-row';
import { SendTileRow } from './send-tile-row';
import { ShareSwitch } from './share-switch';
import { TakeCopiesRow } from './take-copies-row';
import { useDeviceName } from './use-device-name';

const wholePage = { flex: 1 };

const rules = [
  'What you copy on a computer with the tsynapse app goes to all your devices by itself, and into the clipboard of an Android phone. From a phone or a browser you send it here, and in a terminal with "tsyn copy". An Android phone can also send a text from the share menu, from the menu of a marked text and with a tile.',
  'The hub sees the text. It keeps it for a day in its memory, never on its disk and in no backup. A text that you pin is the exception: it stays on the disk until you remove it.',
  'A password, a key or a one-time code is held back until you send it yourself. A password that is made of ordinary words looks like any other text, so do not copy such a one while this is on.',
];

const nothingYet = {
  title: 'Nothing here yet',
  message: 'What you copy on a computer with the app, or send from any device, is here for a day.',
};

type PartProps = { readonly settings: Settings };

function NotShared({ settings }: PartProps) {
  return (
    <ScrollView>
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <YStack gap="$3" px="$1">
          <Text role="heading" fontSize="$6" fontWeight="600">
            One clipboard for all your devices
          </Text>
          {rules.map((rule) => (
            <Text key={rule} fontSize="$3" color="$textMuted">
              {rule}
            </Text>
          ))}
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
  const clips = useClips(search);
  const { data: pins = [], isOffered: canPin } = usePins();
  const nameOf = useDeviceName();
  const entries = clips.data && entriesOf(pins, clips.data, search, now);
  const nothingFound = { title: 'Nothing found', message: `No text here has "${search}" in it.` };

  const header = (
    <YStack gap="$3" pb="$4">
      <YStack gap="$2">
        <ClipComposer />
        <ClipboardProblem />
      </YStack>
      <KeptHere now={now} />
      <Reveal open={typed !== '' || entries?.length !== 0} inGap="$3">
        <SearchRow typed={typed} onType={setTyped} />
      </Reveal>
      <View>
        <ShareSwitch settings={settings} />
        <SendTileRow />
      </View>
    </YStack>
  );
  return (
    <>
      <PageColumn kind="list" pt={pageEdge} gap="$3">
        <YStack gap="$2">
          <ClipComposer />
          <ClipboardProblem />
        </YStack>
        <KeptHere now={now} />
        <Reveal open={typed !== '' || entries?.length !== 0} inGap="$3">
          <SearchRow typed={typed} onType={setTyped} />
        </Reveal>
      </PageColumn>
      <GroupedList
        query={{ ...clips, data: entries }}
        header={
          <View pb="$4">
            <ShareSwitch settings={settings} />
            <TakeCopiesRow />
            <SendTileRow />
          </View>
        }
        loading="Loading what you copied…"
        failed="Could not load what you copied"
        empty={search ? nothingFound : nothingYet}
        keyOf={({ id }) => id}
        groupsOf={(items) => groupsOf(items, now)}
        renderItem={({ clip, pin }) =>
          clip ? (
            <ClipRow clip={clip} device={nameOf(clip)} now={now} canPin={canPin} />
          ) : (
            <PinRow pin={pin} device={nameOf(pin)} />
          )
        }
      />
    </>
  );
}

export function CopiedScreen() {
  const { settings, error, refetch } = useSettings();
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={{ data: settings, error, refetch }}
        loading="Looking at your clipboard…"
        failed="Could not load your clipboard"
      >
        {(current) => {
          if (current.clipboardShared === undefined) {
            return (
              <EmptyState
                title="The hub needs an update"
                message="It runs an older version of tsynapse, which cannot share a clipboard."
              />
            );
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

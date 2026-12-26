import type { Clip, Settings } from '@tsynapse/api';
import { EmptyState, Reveal, Swap } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView, Text, View, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { useSettings } from '@/features/settings/settings-queries';
import { GroupedList } from '@/queries/grouped-list';
import { QueryView } from '@/queries/query-view';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { dayName } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ClipComposer } from './clip-composer';
import { ClipboardProblem } from './clipboard-problem';
import { useClips } from './clip-queries';
import { ClipRow } from './clip-row';
import { isKept } from './clip-text';
import { KeptHere } from './kept-here';
import { SearchRow } from './search-row';
import { ShareSwitch } from './share-switch';

const wholePage = { flex: 1 };

const rules = [
  'What you copy on a computer with the tsynapse app goes to all your devices by itself. From a phone or a browser you send it here, and in a terminal with "tsyn copy".',
  'The hub sees the text. It keeps it for a day in its memory, never on its disk and in no backup.',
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
      </PageColumn>
    </ScrollView>
  );
}

function byDay(clips: readonly Clip[], now: number) {
  const days = new Map<string, Clip[]>();
  for (const clip of clips) {
    const day = dayName(clip.copiedAt, now);
    days.set(day, [...(days.get(day) ?? []), clip]);
  }
  return [...days].map(([label, items]) => ({ label, items }));
}

function Shared({ settings }: PartProps) {
  const [typed, setTyped] = useState('');
  const search = useSettled(typed.trim());
  const now = useNow();
  const clips = useClips(search);
  const { devices } = useTailnetDevices();
  const kept = clips.data?.filter((clip) => isKept(clip, now));
  const nameOf = ({ deviceId, deviceName }: Clip) =>
    devices.find(({ id }) => id === deviceId)?.displayName ?? deviceName;
  const nothingFound = { title: 'Nothing found', message: `No text here has "${search}" in it.` };

  return (
    <>
      <PageColumn kind="list" pt={pageEdge} gap="$3">
        <YStack gap="$2">
          <ClipComposer />
          <ClipboardProblem />
        </YStack>
        <KeptHere now={now} />
        <Reveal open={typed !== '' || kept?.length !== 0} inGap="$3">
          <SearchRow typed={typed} onType={setTyped} />
        </Reveal>
      </PageColumn>
      <GroupedList
        query={{ ...clips, data: kept }}
        header={
          <View pb="$4">
            <ShareSwitch settings={settings} />
          </View>
        }
        loading="Loading what you copied…"
        failed="Could not load what you copied"
        empty={search ? nothingFound : nothingYet}
        keyOf={({ id }) => id}
        groupsOf={(items) => byDay(items, now)}
        renderItem={(clip) => <ClipRow clip={clip} device={nameOf(clip)} now={now} />}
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

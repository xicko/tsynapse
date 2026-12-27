import { ScrollingBody, shadow } from '@tsynapse/ui';
import { focusOn, SearchLine, type SearchLineInput } from '@tsynapse/ui/fields/search-line';
import { useEffect, useRef, useState, type KeyboardEvent } from 'react';
import { Modal, StyleSheet, useWindowDimensions } from 'react-native';
import { Text, View, YStack } from 'tamagui';

import { closeSheets } from '@/navigation/close-sheets';

import type { Entry } from './entry';
import { EntryRow } from './entry-row.web';
import { usePaletteStore } from './palette-store';
import { useEntryGroups } from './use-entries';

const listId = 'palette-entries';
const optionIdOf = (place: number) => `palette-entry-${place}`;

async function choose({ id, blocked, staysHere, run }: Entry): Promise<void> {
  if (blocked !== undefined) return;
  const { hide, remember } = usePaletteStore.getState();
  hide();
  remember(id);
  if (!staysHere) await closeSheets();
  run();
}

function useReturnsTheFocus(): void {
  const [before] = useState(() => document.activeElement);
  useEffect(
    () => () => {
      if (before instanceof HTMLElement && before.isConnected)
        before.focus({ preventScroll: true });
    },
    [before],
  );
}

function nextPlace(key: string, place: number, count: number): number | undefined {
  if (key === 'ArrowDown') return (place + 1) % count;
  if (key === 'ArrowUp') return (place - 1 + count) % count;
  if (key === 'PageDown') return Math.min(place + 8, count - 1);
  if (key === 'PageUp') return Math.max(place - 8, 0);
  return undefined;
}

function messageOf(shown: number, isPending: boolean, isMissing: boolean): string | undefined {
  if (isMissing) return 'The hub did not answer. Some entries are missing.';
  if (shown > 0) return undefined;
  return isPending ? 'Looking…' : 'Nothing found';
}

function PaletteWindow({ onClose }: { readonly onClose: () => void }) {
  const { height } = useWindowDimensions();
  const [typed, setTyped] = useState('');
  const [place, setPlace] = useState(0);
  const { groups, isPending, isMissing } = useEntryGroups(typed);
  const field = useRef<SearchLineInput>(null);
  const shown = groups.flatMap(({ entries }) => entries);
  const chosen = Math.min(place, Math.max(shown.length - 1, 0));
  const message = messageOf(shown.length, isPending, isMissing);
  useEffect(() => focusOn(field), []);

  const type = (text: string) => {
    setTyped(text);
    setPlace(0);
  };

  const onKeyDownCapture = (event: KeyboardEvent) => {
    const { key, nativeEvent } = event;
    if (nativeEvent.isComposing) return;
    const next = shown.length > 0 ? nextPlace(key, chosen, shown.length) : undefined;
    const entry = shown[chosen];
    if (key === 'Enter' && entry) void choose(entry);
    else if (next !== undefined) setPlace(next);
    else if (!['Tab', 'Enter', 'Escape'].includes(key)) return;
    event.preventDefault();
    event.stopPropagation();
  };

  const keys = { onKeyDownCapture } as object;
  return (
    <View style={StyleSheet.absoluteFill} items="center" px="$4" {...keys}>
      <View
        testID="palette-backdrop"
        aria-hidden
        animation="quick"
        animateOnly={['opacity']}
        enterStyle={{ opacity: 0 }}
        opacity={1}
        style={StyleSheet.absoluteFill}
        bg="$veil"
        onPress={onClose}
      />
      <YStack
        role="dialog"
        aria-modal
        aria-label="Search"
        animation="quick"
        animateOnly={['opacity']}
        enterStyle={{ opacity: 0 }}
        opacity={1}
        mt={Math.round(height * 0.15)}
        width="100%"
        maxW="$width.wide"
        maxH={Math.round(height * 0.7)}
        bg="$raised"
        rounded="$4"
        borderWidth="$line.hairline"
        borderColor="$borderColor"
        overflow="hidden"
        boxShadow={shadow.dialog}
      >
        <XStack items="center" shrink={0} px="$4" gap="$3">
          <Search size="$icon.standard" color="$textMuted" />
          <Input
            ref={field as never}
            unstyled
            flex={1}
            minW={0}
            height="$bar"
            fontSize="$4"
            color="$color"
            placeholderTextColor="$textMuted"
            placeholder="Search pages, devices, files and actions"
            role="combobox"
            aria-label="Search"
            aria-expanded
            aria-controls={listId}
            aria-autocomplete="list"
            aria-activedescendant={shown.length > 0 ? optionIdOf(chosen) : undefined}
            autoCorrect={false}
            autoCapitalize="none"
            maxLength={200}
            value={typed}
            onChangeText={type}
            style={{ outlineStyle: 'none' as never }}
          />
        </XStack>
        <ScrollingBody
          id={listId}
          role={'listbox' as never}
          aria-label="Entries"
          borderTopWidth="$line.hairline"
          borderColor="$borderColor"
        >
          <YStack px="$2" pb="$2">
            {groups.map(({ title, entries }) => (
              <YStack key={title ?? 'found'} role="group" aria-label={title ?? 'Found'} pt="$2">
                {title ? (
                  <Text
                    aria-hidden
                    px="$3"
                    py="$1.5"
                    fontSize="$2"
                    fontWeight="600"
                    color="$textMuted"
                  >
                    {title}
                  </Text>
                ) : null}
                {entries.map((entry) => {
                  const own = shown.indexOf(entry);
                  return (
                    <EntryRow
                      key={entry.id}
                      entry={entry}
                      optionId={optionIdOf(own)}
                      chosen={own === chosen}
                      saysKind={!title}
                      onPoint={() => setPlace(own)}
                      onChoose={() => void choose(entry)}
                    />
                  );
                })}
              </YStack>
            ))}
          </YStack>
        </ScrollingBody>
        {message ? (
          <Text role="status" px="$4" py="$3" fontSize="$3" color="$textMuted">
            {message}
          </Text>
        ) : null}
      </YStack>
    </View>
  );
}

export function Palette() {
  const { hide } = usePaletteStore();
  useReturnsTheFocus();
  return (
    <Modal transparent visible animationType="none" onRequestClose={hide}>
      <PaletteWindow onClose={hide} />
    </Modal>
  );
}

import { Search } from '@tamagui/lucide-icons';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { Input, ScrollView, Text, XStack, YStack } from 'tamagui';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import type { PanelEntry } from './panel-entries';
import { PanelFooter } from './panel-footer.web';
import { panelKeyOf, type PanelKey } from './panel-keys';
import { PanelQuestion } from './panel-question';
import { optionIdOf, PanelRow, type PointerPlace } from './panel-row.web';
import { PanelStrips } from './panel-strips';
import { usePanelActions } from './use-panel-actions';
import { usePanelLists } from './use-panel-lists';

const listId = 'panel-entries';
const nothingYet = 'What you copy on any of your devices is here for a day.';

type PanelListProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

function useChoice(entries: readonly PanelEntry[], first: number) {
  const [chosenId, setChosenId] = useState<string>();
  const found = entries.findIndex(({ id }) => id === chosenId);
  const place = found >= 0 ? found : Math.min(first, Math.max(entries.length - 1, 0));
  const choose = (next: number) =>
    setChosenId(entries[Math.max(0, Math.min(next, entries.length - 1))]?.id);
  return { place, chosen: entries[place], choose, forget: () => setChosenId(undefined) };
}

function usePointer(point: (place: number) => void) {
  const last = useRef<string>(undefined);
  const onPointer = (place: number, { screenX, screenY }: PointerPlace) => {
    const here = `${screenX} ${screenY}`;
    const moved = last.current !== undefined && last.current !== here;
    last.current = here;
    if (moved) point(place);
  };
  const forgetPointer = () => {
    last.current = undefined;
  };
  return { onPointer, forgetPointer };
}

function useWindowKeys(run: (event: KeyboardEvent) => void): void {
  const press = useEffectEvent(run);
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => press(event);
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, []);
}

function useWindowTurns(onShown: () => void, onLeft: () => void): void {
  const shown = useEffectEvent(onShown);
  const left = useEffectEvent(onLeft);
  useEffect(() => {
    const onFocus = () => shown();
    const onBlur = () => left();
    window.addEventListener('focus', onFocus);
    window.addEventListener('blur', onBlur);
    return () => {
      window.removeEventListener('focus', onFocus);
      window.removeEventListener('blur', onBlur);
    };
  }, []);
}

const isInMenu = ({ target }: KeyboardEvent) =>
  target instanceof Element && target.closest('[role=menu]') !== null;

function Heading({ children }: { readonly children: string }) {
  return (
    <Text aria-hidden px="$3" pt="$2" pb="$1" fontSize="$2" fontWeight="600" color="$textMuted">
      {children}
    </Text>
  );
}

export function PanelList({ shell, state }: PanelListProps) {
  const field = useRef<HTMLInputElement>(null);
  const [typed, setTyped] = useState('');
  const { pinned, copied, isPending, canPin, refresh } = usePanelLists(typed);
  const entries = [...pinned, ...copied];
  const { place, chosen, choose, forget } = useChoice(
    entries,
    typed || copied.length === 0 ? 0 : pinned.length,
  );
  const { onPointer, forgetPointer } = usePointer(choose);
  const { question, answer, take, pin, remove, clear } = usePanelActions(shell);

  const type = (text: string) => {
    setTyped(text);
    forget();
  };
  const removeChosen = (entry: PanelEntry) => {
    if (entry.id === chosen?.id) choose(place === entries.length - 1 ? place - 1 : place + 1);
    remove(entry);
  };

  const act = (key: PanelKey) => {
    if (key.kind === 'leave') {
      if (question) answer(false);
      else void shell.hidePanel();
    } else if (key.kind === 'move') {
      choose(place + key.by);
    } else if (key.kind === 'take') {
      if (question) {
        answer(true);
        return;
      }
      const entry = key.place === undefined ? chosen : entries[key.place];
      if (entry) take(entry);
    } else if (chosen && key.kind === 'pin' && canPin) {
      pin(chosen);
    } else if (chosen && key.kind === 'delete') {
      removeChosen(chosen);
    }
  };

  useWindowKeys((event) => {
    if (isInMenu(event)) return;
    const key = panelKeyOf(event, typed);
    if (!key) {
      field.current?.focus();
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (event.repeat && key.kind !== 'move') return;
    act(key);
  });

  useWindowTurns(
    () => {
      field.current?.focus();
      refresh();
    },
    () => {
      forgetPointer();
      type('');
      answer(false);
    },
  );
  useEffect(() => field.current?.focus(), []);

  const row = (entry: PanelEntry, own: number) => (
    <PanelRow
      key={entry.id}
      entry={entry}
      place={own}
      chosen={own === place}
      canPin={canPin}
      onPointer={onPointer}
      onTake={take}
      onPin={pin}
      onDelete={removeChosen}
    />
  );
  const nothing = typed ? 'Nothing found' : isPending ? 'Looking…' : nothingYet;

  return (
    <>
      <XStack
        shrink={0}
        items="center"
        gap="$3"
        px="$4"
        borderBottomWidth={1}
        borderColor="$borderColor"
      >
        <Search size={18} color="$textMuted" />
        <Input
          ref={field as never}
          unstyled
          flex={1}
          minW={0}
          height={48}
          fontFamily="$body"
          fontSize="$4"
          color="$color"
          placeholderTextColor="$textMuted"
          placeholder="Search what you copied"
          role="combobox"
          aria-label="Search what you copied"
          aria-expanded
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={chosen ? optionIdOf(place) : undefined}
          autoCorrect={false}
          autoCapitalize="none"
          maxLength={100}
          value={typed}
          onChangeText={type}
          style={{ outlineStyle: 'none' as never }}
        />
      </XStack>
      <PanelStrips shell={shell} state={state} />
      <ScrollView flex={1} minH={0}>
        <YStack
          id={listId}
          role={'listbox' as never}
          aria-label="What you copied"
          px="$1.5"
          pb={100}
        >
          {pinned.length > 0 ? <Heading>Pinned</Heading> : null}
          {pinned.map(row)}
          {copied.length > 0 ? <Heading>{typed ? 'Found' : 'Copied'}</Heading> : null}
          {copied.map((entry, own) => row(entry, pinned.length + own))}
        </YStack>
        {entries.length === 0 ? (
          <Text role="status" px="$6" py="$8" fontSize="$3" color="$textMuted" text="center">
            {nothing}
          </Text>
        ) : null}
      </ScrollView>
      <PanelQuestion question={question} onAnswer={answer} />
      <PanelFooter shell={shell} state={state} canClear={copied.length > 0} onClear={clear} />
    </>
  );
}

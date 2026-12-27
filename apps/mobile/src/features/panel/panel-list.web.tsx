import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { focusOn, SearchLine, type SearchLineInput } from '@tsynapse/ui/fields/search-line';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { ScrollView, YStack } from 'tamagui';

import { spaceBelow } from '@/components/page-column';
import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import { canBePinned, type PanelEntry } from './panel-entries';
import { PanelFooter } from './panel-footer.web';
import { panelKeyOf, type PanelKey } from './panel-keys';
import { PanelQuestion } from './panel-question';
import { optionIdOf, PanelRow, type PointerPlace } from './panel-row.web';
import { PanelStrips } from './panel-strips';
import { usePanelActions } from './use-panel-actions';
import { usePanelLists } from './use-panel-lists';
import { useWindowTurns } from './use-window-turns.web';

const listId = 'panel-entries';
const notLoaded = t`Could not load what you copied.`;
const nothingYet = t`What you copy is here for a day.`;

type PanelListProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
  readonly withPictures: boolean;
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

function useWindowKeys(run: (event: KeyboardEvent, isHeld: boolean) => void) {
  const down = useRef<string>(undefined);
  const press = useEffectEvent((event: KeyboardEvent) => {
    const isHeld = event.repeat && down.current === event.code;
    down.current = event.code;
    run(event, isHeld);
  });
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => press(event);
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, []);
  return () => {
    down.current = undefined;
  };
}

const isIn = (part: 'menu' | 'alertdialog', { target }: KeyboardEvent) =>
  target instanceof Element && target.closest(`[role=${part}]`) !== null;

function Heading({ children }: { readonly children: string }) {
  return (
    <Text aria-hidden px="$3" pt="$2" pb="$1" fontSize="$2" fontWeight="600" color="$textMuted">
      {children}
    </Text>
  );
}

export function PanelList({ shell, state, withPictures }: PanelListProps) {
  const field = useRef<SearchLineInput>(null);
  const [typed, setTyped] = useState('');
  const { pinned, copied, isPending, misses, canPin, refresh } = usePanelLists(typed, withPictures);
  const entries = [...pinned, ...copied];
  const { place, chosen, choose, forget } = useChoice(
    entries,
    typed || copied.length === 0 ? 0 : pinned.length,
  );
  const { onPointer, forgetPointer } = usePointer(choose);
  const { question, answer, take, loadingId, stopLoading, pin, remove, clear } =
    usePanelActions(shell);

  const type = (text: string) => {
    setTyped(text);
    forget();
  };
  const removeChosen = (entry: PanelEntry) => {
    if (entry.id === chosen?.id) choose(place === entries.length - 1 ? place - 1 : place + 1);
    remove(entry);
  };

  const reply = (agreed: boolean) => {
    answer(agreed);
    focusOn(field);
  };

  const act = (key: PanelKey) => {
    if (key.kind === 'leave') {
      if (question) reply(false);
      else void shell.hidePanel();
    } else if (key.kind === 'move') {
      choose(place + key.by);
    } else if (key.kind === 'take') {
      if (question) return;
      const entry = key.place === undefined ? chosen : entries[key.place];
      if (entry) take(entry);
    } else if (chosen && key.kind === 'pin' && canPin) {
      pin(chosen);
    } else if (chosen && key.kind === 'delete') {
      removeChosen(chosen);
    }
  };

  const forgetKeys = useWindowKeys((event, isHeld) => {
    if (isIn('menu', event)) return;
    if (isIn('alertdialog', event) && event.key !== 'Escape') return;
    const key = panelKeyOf(event, typed);
    if (!key) {
      focusOn(field);
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (isHeld && key.kind !== 'move') return;
    act(key);
  });

  useWindowTurns(
    () => {
      focusOn(field);
      refresh();
    },
    () => {
      forgetPointer();
      forgetKeys();
      type('');
      answer(false);
      stopLoading();
    },
  );
  useEffect(() => focusOn(field), []);

  const row = (entry: PanelEntry, own: number) => (
    <PanelRow
      key={entry.id}
      entry={entry}
      place={own}
      chosen={own === place}
      loading={entry.id === loadingId}
      canPin={canPin}
      onPointer={onPointer}
      onTake={take}
      onPin={pin}
      onDelete={removeChosen}
    />
  );
  const nothing = misses
    ? notLoaded
    : isPending
      ? t`Looking…`
      : typed
        ? t`Nothing found`
        : nothingYet;

  return (
    <>
      <SearchLine
        label={t`Search what you copied`}
        maxLength={100}
        value={typed}
        listId={listId}
        pointedAt={chosen ? optionIdOf(place) : undefined}
        field={field}
        onChange={type}
      />
      <PanelStrips shell={shell} state={state} />
      <ScrollView flex={1} minH={0}>
        <YStack
          id={listId}
          role={'listbox' as never}
          aria-label={t`What you copied`}
          px="$1.5"
          pb={spaceBelow}
        >
          {pinned.length > 0 ? <Heading>{t`Pinned`}</Heading> : null}
          {pinned.map(row)}
          {copied.length > 0 ? (
            <Heading>
              {typed
                ? t`Found`
                : t({ message: 'Copied', context: 'the page with what was copied' })}
            </Heading>
          ) : null}
          {copied.map((entry, own) => row(entry, pinned.length + own))}
        </YStack>
        {entries.length === 0 ? (
          <Text role="status" px="$6" py="$8" fontSize="$3" color="$textMuted" text="center">
            {nothing}
          </Text>
        ) : null}
      </ScrollView>
      <PanelQuestion question={question} onAnswer={reply} />
      <PanelFooter
        shell={shell}
        state={state}
        pastes={state.pastesNow && chosen?.isSensitive !== true}
        pins={canPin && (!chosen || canBePinned(chosen))}
        canClear={copied.length > 0}
        onClear={clear}
      />
    </>
  );
}

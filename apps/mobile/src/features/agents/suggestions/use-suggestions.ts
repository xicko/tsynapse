import { useEffect, useId, useState } from 'react';
import { Platform, type LayoutChangeEvent } from 'react-native';

import { useDraft } from '@/drafts/use-draft';

import { caretIn, type ChangeEvent } from './caret-in';
import type { SuggestionPlace } from './place';
import { showOption } from './show-option';
import type { Suggestion } from './suggestion';
import { complete, tokenAt } from './token';
import { useFound } from './use-found';

const hasKeys = Platform.OS === 'web';

type Selection = { readonly start: number; readonly end: number };
type SelectionEvent = { readonly nativeEvent: { readonly selection: Selection } };

function usePlacedCaret() {
  const [placed, setPlaced] = useState<Selection>();
  useEffect(() => {
    if (!placed) return undefined;
    const timer = setTimeout(() => setPlaced(undefined), 0);
    return () => clearTimeout(timer);
  }, [placed]);
  return { placed, place: (caret: number) => setPlaced({ start: caret, end: caret }) };
}

export function useSuggestions(
  where: SuggestionPlace | undefined,
  draftName: string,
  initial?: string,
) {
  const { text, setText } = useDraft(draftName, initial);
  const [caret, setCaret] = useState(0);
  const [isFocused, setFocused] = useState(false);
  const [dismissedAt, setDismissedAt] = useState<number>();
  const [marked, setMarked] = useState({ query: '', index: 0 });
  const [fieldHeight, setFieldHeight] = useState(0);
  const { placed, place } = usePlacedCaret();
  const listId = useId();

  const token = isFocused ? tokenAt(text, caret) : undefined;
  if (dismissedAt !== undefined && isFocused && token?.start !== dismissedAt) {
    setDismissedAt(undefined);
  }
  const { items, note } = useFound(where, token?.start === dismissedAt ? undefined : token);
  const isOpen = items.length > 0 || note !== undefined;
  const index =
    marked.query === token?.query ? Math.min(marked.index, Math.max(items.length - 1, 0)) : 0;
  const optionId = (at: number) => `${listId}-${at}`;

  const choose = ({ insert }: Suggestion) => {
    if (!token) return;
    const written = complete(text, token, insert);
    setText(written.text);
    setCaret(written.caret);
    place(written.caret);
  };

  const mark = (at: number) => {
    setMarked({ query: token?.query ?? '', index: at });
    showOption(optionId(at));
  };

  const takesKey = (key: string): boolean => {
    if (!hasKeys || !isOpen) return false;
    if (key === 'Escape') {
      setDismissedAt(token?.start);
      return true;
    }
    const chosen = items[index];
    if (!chosen) return false;
    if (key === 'ArrowDown') mark((index + 1) % items.length);
    else if (key === 'ArrowUp') mark((index + items.length - 1) % items.length);
    else if (key === 'Enter' || key === 'Tab') choose(chosen);
    else return false;
    return true;
  };

  const asCombobox =
    hasKeys && isOpen
      ? {
          role: 'combobox',
          'aria-expanded': true,
          'aria-haspopup': 'listbox',
          'aria-autocomplete': 'list',
          'aria-controls': listId,
          ...(items.length > 0 ? { 'aria-activedescendant': optionId(index) } : {}),
        }
      : {};
  const field: object = {
    onFocus: () => setFocused(true),
    onBlur: () => setFocused(false),
    onChange: (event: ChangeEvent) => setCaret((before) => caretIn(event) ?? before),
    onSelectionChange: ({ nativeEvent }: SelectionEvent) => setCaret(nativeEvent.selection.end),
    ...(placed ? { selection: placed } : {}),
    ...asCombobox,
  };

  return {
    label: token?.kind === 'file' ? 'Files' : 'Commands',
    items,
    note,
    isOpen,
    listId,
    optionId,
    markedIndex: hasKeys ? index : undefined,
    fieldHeight,
    choose,
    forField: {
      field,
      takesKey,
      onLayout: ({ nativeEvent }: LayoutChangeEvent) =>
        setFieldHeight(Math.round(nativeEvent.layout.height)),
    },
  };
}

export type Suggestions = ReturnType<typeof useSuggestions>;

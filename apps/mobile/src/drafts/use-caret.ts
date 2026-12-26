import type { TextInputSelectionChangeEvent } from 'react-native';

import { useHub } from '@/hub/hub-session';

import { rememberCaret, usePlacedCaret } from './caret-store';

export function useCaret(name: string) {
  const { hubUrl } = useHub();
  const draft = `${hubUrl}/${name}`;
  const selection = usePlacedCaret(draft);
  return {
    ...(selection ? { selection } : {}),
    onSelectionChange: ({ nativeEvent }: TextInputSelectionChangeEvent) =>
      rememberCaret(draft, nativeEvent.selection.end),
  };
}

import type { AgentSession } from '@tsynapse/api';
import { createContext, use, type ReactNode } from 'react';
import { View } from 'tamagui';

import { useHoldsHead } from '../room/room-to-read';

import { placeOf } from './place';
import { SuggestionsAbove } from './suggestion-list';
import { useSuggestions, type Suggestions } from './use-suggestions';

type ForField = Suggestions['forField'];

const OfField = createContext<ForField>({
  field: {},
  isFocused: false,
  takesKey: () => false,
  onLayout: () => undefined,
});

export const useSuggestionField = (): ForField => use(OfField);

type SuggestionAreaProps = {
  readonly session: AgentSession;
  readonly draftName: string;
  readonly children: ReactNode;
};

export function SuggestionArea({ session, draftName, children }: SuggestionAreaProps) {
  const suggestions = useSuggestions(placeOf(session), draftName);
  useHoldsHead('typing', suggestions.isTyping);
  return (
    <OfField value={suggestions.forField}>
      <View flex={1} minH={0}>
        {children}
        {suggestions.isOpen ? <SuggestionsAbove suggestions={suggestions} /> : null}
      </View>
    </OfField>
  );
}

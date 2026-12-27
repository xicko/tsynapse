import { useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';

import type { Host } from '@/features/terminals/hosts';

import { InOrderOfAnswers } from './in-order-of-answers';
import { NotSearched } from './not-searched';

type SearchedComputersProps = {
  readonly hosts: readonly Host[];
  readonly words: string;
  readonly renderAnswer: (node: Host['node']) => ReactElement;
};

export function SearchedComputers({ hosts, words, renderAnswer }: SearchedComputersProps) {
  return (
    <InOrderOfAnswers
      looking="Searching"
      looked="Searched"
      round={words}
      items={hosts}
      computerOf={({ node }) => node}
      isAsked={({ obstacle }) => obstacle === undefined}
      renderItem={({ node }) => renderAnswer(node)}
      after={<NotSearched hosts={hosts} here={useIsFocused()} />}
    />
  );
}

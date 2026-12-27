import { Reveal } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { useState, type ReactElement } from 'react';

import type { Host } from '@/features/terminals/hosts';

import { InOrderOfAnswers } from './in-order-of-answers';
import { NotSearched } from './not-searched';

type SearchedComputersProps = {
  readonly hosts: readonly Host[];
  readonly words: string;
  readonly renderAnswer: (node: Host['node']) => ReactElement;
};

const idOf = ({ node }: Host) => node.id;
const isAsked = ({ obstacle }: Host) => obstacle === undefined;

export function SearchedComputers({ hosts, words, renderAnswer }: SearchedComputersProps) {
  const [searchedAtFirst] = useState(() => new Set(hosts.filter(isAsked).map(idOf)));
  return (
    <InOrderOfAnswers
      round={words}
      items={hosts}
      idOf={idOf}
      isAsked={isAsked}
      renderItem={(host) => (
        <Reveal
          key={host.node.id}
          open={isAsked(host)}
          appears={!searchedAtFirst.has(host.node.id)}
          follows
          inGap="$5"
        >
          {renderAnswer(host.node)}
        </Reveal>
      )}
      after={<NotSearched hosts={hosts} here={useIsFocused()} />}
    />
  );
}

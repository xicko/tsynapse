import { useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';

import type { Host } from '@/features/terminals/hosts';

import { InOrderOfAnswers } from './in-order-of-answers';
import { NotSearched } from './not-searched';

type SearchedComputersProps = {
  readonly hosts: readonly Host[];
  readonly words: string;
  readonly renderQuestion: (node: Host['node']) => ReactElement;
  readonly renderAnswer: (node: Host['node']) => ReactElement;
};

const idOf = ({ node }: Host) => node.id;
const isAsked = ({ obstacle }: Host) => obstacle === undefined;

export function SearchedComputers({
  hosts,
  words,
  renderQuestion,
  renderAnswer,
}: SearchedComputersProps) {
  const [searchedAtFirst] = useState(() => new Set(hosts.filter(isAsked).map(idOf)));
  return (
    <InOrderOfAnswers
      looking="Searching"
      looked="Searched"
      round={words}
      items={hosts}
      idOf={idOf}
      isAsked={isAsked}
      renderQuestion={({ node }) => renderQuestion(node)}
      renderItem={(host) => (
        <Reveal
          key={host.node.id}
          open={isAsked(host)}
          appears={!searchedAtFirst.has(host.node.id)}
          follows={!searchedAtFirst.has(host.node.id)}
          inGap="$5"
        >
          {renderAnswer(host.node)}
        </Reveal>
      )}
      after={<NotSearched hosts={hosts} here={useIsFocused()} />}
    />
  );
}

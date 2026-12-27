import { Reveal } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { useState, type ReactElement } from 'react';

import type { Host } from '@/features/terminals/hosts';

import { NotSearched } from './not-searched';

function useFirstOrder(hosts: readonly Host[]): readonly Host[] {
  const [known, setKnown] = useState<readonly string[]>([]);
  const added = hosts.map(({ node }) => node.id).filter((id) => !known.includes(id));
  const order = added.length > 0 ? [...known, ...added] : known;
  if (order !== known) setKnown(order);
  return order.flatMap((id) => hosts.find(({ node }) => node.id === id) ?? []);
}

type SearchedComputersProps = {
  readonly hosts: readonly Host[];
  readonly renderAnswer: (node: Host['node']) => ReactElement;
};

export function SearchedComputers({ hosts, renderAnswer }: SearchedComputersProps) {
  const inOrder = useFirstOrder(hosts);
  const [searchedAtFirst] = useState(
    () => new Set(hosts.flatMap(({ node, obstacle }) => (obstacle ? [] : [node.id]))),
  );
  return (
    <>
      {inOrder.map(({ node, obstacle }) => (
        <Reveal
          key={node.id}
          open={obstacle === undefined}
          appears={!searchedAtFirst.has(node.id)}
          follows
          inGap="$5"
        >
          {renderAnswer(node)}
        </Reveal>
      ))}
      <NotSearched hosts={inOrder} here={useIsFocused()} />
    </>
  );
}

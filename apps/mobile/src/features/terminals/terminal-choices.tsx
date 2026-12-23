import type { Terminal } from '@tsynapse/api';
import { EmptyState, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';

import { hostsOf, newestFirst } from './hosts';
import { usePlaceName } from './places';
import { StartRow } from './start-row';
import { TerminalRow } from './terminal-row';

export type TerminalTitles = Readonly<Record<string, string>>;

type TerminalChoicesProps = {
  readonly terminals: readonly Terminal[];
  readonly titles: TerminalTitles;
  readonly activeId?: string | undefined;
  readonly openingOn?: string | undefined;
  readonly onShow: (terminalId: string) => void;
  readonly onClosed: (terminalId: string) => void;
  readonly onOpen: (nodeId: string) => void;
  readonly onChooseFolder: (nodeId: string) => void;
};

export function TerminalChoices({
  terminals,
  titles,
  activeId,
  openingOn,
  onShow,
  onClosed,
  onOpen,
  onChooseFolder,
}: TerminalChoicesProps) {
  const nameOfPlace = usePlaceName();
  return (
    <YStack gap="$5">
      {terminals.length > 0 ? (
        <Section label="Open terminals">
          {newestFirst(terminals).map((terminal) => (
            <TerminalRow
              key={terminal.id}
              terminal={terminal}
              computer={nameOfPlace(terminal)}
              title={titles[terminal.id] ?? ''}
              active={terminal.id === activeId}
              onShow={() => onShow(terminal.id)}
              onClosed={() => onClosed(terminal.id)}
            />
          ))}
        </Section>
      ) : null}
      <QueryView
        query={useNodes()}
        loading="Looking for your computers…"
        failed="Could not load your computers"
        fits="content"
      >
        {(nodes) =>
          nodes.length === 0 ? (
            <EmptyState
              title="No computers yet"
              message="Run tsyn node on a computer and it appears here."
            />
          ) : (
            <Section label="Open a new one on">
              {hostsOf(nodes).map((host) => (
                <StartRow
                  key={host.node.id}
                  host={host}
                  busy={openingOn === host.node.id}
                  onOpen={() => onOpen(host.node.id)}
                  onChooseFolder={() => onChooseFolder(host.node.id)}
                />
              ))}
            </Section>
          )
        }
      </QueryView>
    </YStack>
  );
}

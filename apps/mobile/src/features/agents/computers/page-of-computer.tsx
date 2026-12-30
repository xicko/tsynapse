import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { ChoiceGroup, EmptyState } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { Fragment, useState, type ReactElement, type ReactNode } from 'react';
import { ScrollView, View } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useDevices } from '@/features/devices/devices-queries';
import { FaceInChip } from '@/features/devices/face-in-chip';
import { WakeOffer } from '@/features/files/wake-offer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';

import { NoAgentComputer } from './no-agent-computer';

type ComputersProps = {
  readonly nodes: readonly Node[];
  readonly chosen: string;
  readonly onChoose: (nodeId: string) => void;
};

function Computers({ nodes, chosen, onChoose }: ComputersProps) {
  const { data: devices } = useDevices();
  return (
    <ChoiceGroup
      label={t`Computer`}
      labelShown={false}
      choices={nodes.map((node) => ({
        value: node.id,
        label: node.displayName,
        icon: <FaceInChip device={devices?.find(({ id }) => id === node.id)} />,
      }))}
      selected={chosen}
      onSelect={onChoose}
    />
  );
}

type Words = {
  readonly none: string;
  readonly away: string;
  readonly then: string;
};

type ChosenProps = {
  readonly all: readonly Node[];
  readonly words: Words;
  readonly isBest?: ((node: Node) => boolean) | undefined;
  readonly children: (node: Node) => ReactNode;
};

function firstOf(nodes: readonly Node[], isBest: (node: Node) => boolean): Node | undefined {
  const connected = nodes.filter((node) => node.connected);
  return connected.find(isBest) ?? connected[0] ?? nodes[0];
}

const offersAgents = ({ capabilities }: Node) => capabilities.includes('agent');
const anyIsGood = () => true;

function Chosen({ all, words, isBest = anyIsGood, children }: ChosenProps) {
  const nodes = all.filter(offersAgents);
  const inAddress = textIn(useLocalSearchParams(), 'computer');
  const [chosen, setChosen] = useState(inAddress);
  useKeepInAddress({ computer: chosen });
  const node = nodes.find(({ id }) => id === chosen) ?? firstOf(nodes, isBest);

  if (!node) {
    return (
      <ScrollView contentContainerStyle={{ grow: 1 }}>
        <PageColumn kind="text" grow={1} pt={pageEdge} pb={spaceBelow}>
          <NoAgentComputer nodes={all} title={t`No computer runs agents`} message={words.none} />
        </PageColumn>
      </ScrollView>
    );
  }
  return (
    <>
      <PageColumn kind="text" pt={pageEdge} pb={nodes.length > 1 ? '$3' : 0}>
        {nodes.length > 1 ? (
          <Computers nodes={nodes} chosen={node.id} onChoose={setChosen} />
        ) : null}
      </PageColumn>
      {node.connected ? (
        <Fragment key={node.id}>{children(node)}</Fragment>
      ) : (
        <EmptyState title={t`${node.displayName} is not connected`} message={words.away}>
          <View key={node.id} maxW="100%">
            <WakeOffer computer={node} inGap="$4" then={words.then} />
          </View>
        </EmptyState>
      )}
    </>
  );
}

type PageOfComputerProps = Omit<ChosenProps, 'all'> & {
  readonly isReady?: boolean;
  readonly shape: ReactElement;
};

export function PageOfComputer({ isReady = true, shape, ...chosen }: PageOfComputerProps) {
  const { data, error, errorUpdateCount, dataUpdatedAt, refetch } = useNodes();
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={{
          data: isReady ? data : undefined,
          error,
          errorUpdateCount,
          dataUpdatedAt,
          refetch,
        }}
        loading={t`Looking for your computers…`}
        shape={shape}
        failed={t`Could not load your computers`}
      >
        {(found) => <Chosen all={found} {...chosen} />}
      </QueryView>
    </View>
  );
}

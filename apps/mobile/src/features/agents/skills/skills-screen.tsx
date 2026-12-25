import type { Node } from '@tsynapse/api';
import { Button, EmptyState, SearchField } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, pageEdge } from '@/components/page-column';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';

import { whoIsOlder } from '../changes/change-queries';
import { useProviders } from '../use-providers';

import { SkillList } from './skill-list';
import { useSkills } from './skill-queries';
import { obstacleWords } from './skill-words';

const providersLast = 5 * 60_000;

type ComputersProps = {
  readonly nodes: readonly Node[];
  readonly chosen: string;
  readonly onChoose: (nodeId: string) => void;
};

function Computers({ nodes, chosen, onChoose }: ComputersProps) {
  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      style={{ flexGrow: 0 }}
      contentContainerStyle={{ gap: 8 }}
      role="radiogroup"
      aria-label="Computer"
    >
      {nodes.map(({ id, displayName }) => (
        <Button
          key={id}
          role="radio"
          aria-checked={id === chosen}
          aria-label={displayName}
          look={id === chosen ? 'selected' : 'secondary'}
          maxW={240}
          px="$3"
          onPress={() => onChoose(id)}
        >
          <Button.Text shrink={1} numberOfLines={1}>
            {displayName}
          </Button.Text>
        </Button>
      ))}
    </ScrollView>
  );
}

function SkillsOfComputer({ node }: { readonly node: Node }) {
  const [typed, setTyped] = useState('');
  const query = useSkills(node.id);
  const { displayName: computer } = node;
  const older = whoIsOlder(query.error);

  if (older) {
    return (
      <EmptyState
        title={older === 'hub' ? 'The hub needs an update' : `${computer} needs an update`}
        message="It runs an older version of tsynapse, which cannot give your skills to Codex."
      />
    );
  }
  return (
    <QueryView query={query} loading="Reading your skills…" failed="Could not read your skills">
      {(skills) => {
        if (skills.obstacle) return <EmptyState {...obstacleWords(skills.obstacle, computer)} />;
        if (skills.items.length === 0) {
          return (
            <EmptyState
              title={`No skills on ${computer}`}
              message="Skills in the folder .claude/skills of this computer appear here."
            />
          );
        }
        return (
          <>
            <PageColumn kind="text" pb={pageEdge}>
              <XStack>
                <SearchField label="Search skills" value={typed} onChange={setTyped} />
              </XStack>
            </PageColumn>
            <SkillList
              nodeId={node.id}
              skills={skills}
              search={typed.trim()}
              refetch={query.refetch}
            />
          </>
        );
      }}
    </QueryView>
  );
}

function firstOf(nodes: readonly Node[], withCodex: ReadonlySet<string>): Node | undefined {
  const connected = nodes.filter((node) => node.connected);
  return connected.find(({ id }) => withCodex.has(id)) ?? connected[0] ?? nodes[0];
}

function Chosen({ nodes }: { readonly nodes: readonly Node[] }) {
  const inAddress = textIn(useLocalSearchParams(), 'computer');
  const { data } = useProviders(providersLast);
  const [chosen, setChosen] = useState(inAddress);
  useKeepInAddress({ computer: chosen });
  const withCodex = new Set(
    data?.items.flatMap(({ name, nodeId }) => (name === 'codex' ? [nodeId] : [])),
  );
  const node = nodes.find(({ id }) => id === chosen) ?? firstOf(nodes, withCodex);

  if (!node) {
    return (
      <EmptyState
        title="No computer runs agents"
        message="Skills belong to a computer. Allow agents on one under Settings > Computers."
      />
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
        <SkillsOfComputer key={node.id} node={node} />
      ) : (
        <EmptyState
          title={`${node.displayName} is not connected`}
          message="Its skills appear here when it is on again. What you chose is kept."
        />
      )}
    </>
  );
}

export function SkillsScreen() {
  const { data, error, dataUpdatedAt, refetch } = useNodes();
  const { isPending } = useProviders(providersLast);
  const nodes = isPending
    ? undefined
    : data?.filter(({ capabilities }) => capabilities.includes('agent'));

  return (
    <View flex={1} bg="$background">
      <QueryView
        query={{ data: nodes, error, dataUpdatedAt, refetch }}
        loading="Looking for your computers…"
        failed="Could not load your computers"
      >
        {(found) => <Chosen nodes={found} />}
      </QueryView>
    </View>
  );
}

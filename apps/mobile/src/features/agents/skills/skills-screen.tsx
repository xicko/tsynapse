import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { GraduationCap, Plug } from '@tamagui/lucide-icons';
import { ChoiceGroup, EmptyState, PageTabs, SearchField } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { XStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useTabInAddress } from '@/components/tab-in-address';
import { useDevices } from '@/features/devices/devices-queries';
import { FaceInChip } from '@/features/devices/face-in-chip';
import { WakeOffer } from '@/features/files/wake-offer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';

import { whoIsOlder } from '../changes/change-queries';
import { NoAgentComputer } from '../computers/no-agent-computer';
import { ServersOfComputer } from '../servers/servers-of-computer';
import { useProviders } from '../use-providers';

import { SkillList } from './skill-list';
import { useSkills } from './skill-queries';
import { obstacleWords } from './skill-words';
import { SkillsPageShape, SkillsShape } from './skills-shape';

const providersLast = 5 * 60_000;

type Part = 'skills' | 'servers';

const parts = [
  { name: 'skills', label: t`Skills`, icon: GraduationCap },
  { name: 'servers', label: t`MCP servers`, icon: Plug },
] as const;

const noComputer: Readonly<Record<Part, string>> = {
  skills: t`The skills of Claude Code and Codex on your computers appear here.`,
  servers: t`The MCP servers of Claude Code and Codex on your computers appear here.`,
};
const notConnected: Readonly<Record<Part, string>> = {
  skills: t`Its skills appear here when it is on again. What you chose is kept.`,
  servers: t`Its MCP servers appear here when it is on again.`,
};
const whenAwake: Readonly<Record<Part, string>> = {
  skills: t`Then its skills show up here.`,
  servers: t`Then its MCP servers show up here.`,
};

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

function SkillsOfComputer({ node }: { readonly node: Node }) {
  const [typed, setTyped] = useState('');
  const query = useSkills(node.id);
  const { displayName: computer } = node;
  const older = whoIsOlder(query.error);

  if (older) {
    return <NeedsUpdate computer={older === 'hub' ? undefined : computer} />;
  }
  return (
    <QueryView
      query={query}
      loading={t`Reading your skills…`}
      shape={<SkillsShape />}
      failed={t`Could not read your skills`}
    >
      {(skills) => {
        if (skills.obstacle) return <EmptyState {...obstacleWords(skills.obstacle, computer)} />;
        if (skills.items.length === 0) {
          return (
            <EmptyState
              title={t`No skills on ${computer}`}
              message={t`Skills in the folder .claude/skills of this computer appear here.`}
            />
          );
        }
        return (
          <>
            <PageColumn kind="text" pb={pageEdge}>
              <XStack>
                <SearchField label={t`Search skills`} value={typed} onChange={setTyped} />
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

const offersAgents = ({ capabilities }: Node) => capabilities.includes('agent');

type ChosenProps = { readonly all: readonly Node[]; readonly part: Part };

function Chosen({ all, part }: ChosenProps) {
  const nodes = all.filter(offersAgents);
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
      <ScrollView contentContainerStyle={{ grow: 1 }}>
        <PageColumn kind="text" grow={1} pt={pageEdge} pb={spaceBelow}>
          <NoAgentComputer
            nodes={all}
            title={t`No computer runs agents`}
            message={noComputer[part]}
          />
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
        part === 'servers' ? (
          <ServersOfComputer key={node.id} node={node} providers={data?.items ?? []} />
        ) : (
          <SkillsOfComputer key={node.id} node={node} />
        )
      ) : (
        <EmptyState title={t`${node.displayName} is not connected`} message={notConnected[part]}>
          <View key={node.id} maxW="100%">
            <WakeOffer computer={node} inGap="$4" then={whenAwake[part]} />
          </View>
        </EmptyState>
      )}
    </>
  );
}

export function SkillsScreen() {
  const { data, error, dataUpdatedAt, refetch } = useNodes();
  const { isFetched } = useProviders(providersLast);
  const nodes = isFetched ? data : undefined;
  const [part, setPart] = useTabInAddress<Part>(['skills', 'servers']);

  return (
    <View flex={1} bg="$background">
      <PageTabs label={t`Skills and MCP servers`} tabs={parts} selected={part} onSelect={setPart}>
        <QueryView
          query={{ data: nodes, error, dataUpdatedAt, refetch }}
          loading={t`Looking for your computers…`}
          shape={<SkillsPageShape />}
          failed={t`Could not load your computers`}
        >
          {(found) => <Chosen all={found} part={part} />}
        </QueryView>
      </PageTabs>
    </View>
  );
}

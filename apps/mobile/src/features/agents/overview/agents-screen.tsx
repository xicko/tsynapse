import { t } from '@lingui/core/macro';
import { Archive, Bot, Cpu, Gauge, GitBranch, ListTodo, Plus, Shapes } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons, LendingHead } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactNode } from 'react';
import { Theme, View } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { useTabInAddress } from '@/components/tab-in-address';
import { useSettled } from '@/components/use-settled';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { useNewKey } from '@/keyboard/use-new-key';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useFitsTwo } from '@/navigation/details/use-list-width';
import { canDivide } from '@/navigation/split/can-divide';

import { startHref, type PartOfAgents } from '../agent-routes';
import { useToReview } from '../artifacts/artifact-queries';
import {
  addressOfSessionFilter,
  everySession,
  isNarrowed,
  sessionFilterIn,
} from '../search/session-filter';
import { AgentSides } from '../sides/agent-sides';
import { leaveActiveSide, useTellAddress } from '../sides/shown-sides';
import { sidesIn } from '../sides/sides';
import { useShownWhenNarrow } from '../sides/use-shown-when-narrow';
import { useOpenTodos } from '../todos/todo-queries';

import { AgentsTab } from './agents-tab';
import { ListHead } from './list-head';
import { overviewPage, useTellPart } from './part-on-screen';
import {
  AccountsScreen,
  ArchivedSessions,
  ArtifactsScreen,
  HiddenProjects,
  LoadScreen,
  TodosScreen,
  UnpushedScreen,
} from './parts-of-agents';
import { useSeenStore } from './seen-store';
import { useShownAgents, type ShownAgents } from './use-shown-agents';

type AgentsTabName = 'agents' | PartOfAgents;

const start = {
  label: t`Start an agent`,
  icon: Plus,
  onPress: () => router.push(startHref()),
};

const noAgent = {
  title: t`Choose an agent`,
  message: t`What it does and what it asks appear here.`,
};

const nothingOpen = {
  title: t`Choose what to look at`,
  message: t`It opens here, beside its conversation.`,
};

function useAgentsTabs() {
  const { data: todos } = useOpenTodos();
  const { data: toReview } = useToReview();
  return [
    { name: 'agents', label: t`Agents`, icon: Bot },
    { name: 'left', label: t`Left for you`, icon: ListTodo, count: todos?.length },
    { name: 'artifacts', label: t`Artifacts`, icon: Shapes, count: toReview?.length },
    { name: 'unpushed', label: t`Not pushed`, icon: GitBranch },
    { name: 'load', label: t`Load`, icon: Cpu },
    { name: 'limits', label: t`Limits`, icon: Gauge },
    {
      name: 'archive',
      label: t({ message: 'Archive', context: 'the tab with archived sessions' }),
      icon: Archive,
    },
  ] as const;
}

type Part = AgentsTabName | 'search';

function pageOf(part: Part, { requests, projects, sessions }: ShownAgents): string {
  if (part === 'agents') return overviewPage;
  if (part !== 'archive' && part !== 'search') return `${overviewPage}/${part}`;
  if (requests.shown) return `${overviewPage}/approvals/${requests.shown}`;
  if (projects.shown) return `${overviewPage}/projects/${projects.shown}`;
  return `${overviewPage}/${sessions.shown ?? part}`;
}

const besideDetails: ReadonlySet<Part> = new Set(['agents', 'artifacts', 'archive', 'search']);

type WithDetailsProps = {
  readonly shown: ShownAgents;
  readonly tab: AgentsTabName;
  readonly children: ReactNode;
};

function WithDetails({ shown, tab, children }: WithDetailsProps) {
  const hasOther = sidesIn(useLocalSearchParams()).other !== undefined;
  const isDivided = useFitsTwo() && canDivide && hasOther;
  useShownWhenNarrow();
  return (
    <ListAndDetails
      shown={shown.details}
      nothing={tab === 'artifacts' ? nothingOpen : noAgent}
      details={() => (
        <Theme name="paper">
          <View flex={1} bg="$background">
            <AgentSides />
          </View>
        </Theme>
      )}
      sides={isDivided ? 2 : 1}
      stays
      slim
      alone={!besideDetails.has(tab)}
      onLeave={leaveActiveSide}
    >
      {children}
    </ListAndDetails>
  );
}

export function AgentsScreen() {
  const { hubUrl } = useHub();
  const begin = useSeenStore((state) => state.begin);
  const address = useLocalSearchParams();
  const asked = textIn(address, 'q');
  const [typed, setTyped] = useState(asked ?? '');
  const [filter, setFilter] = useState(() => sessionFilterIn(address, Date.now()));
  if (asked === '' && typed !== '') setTyped('');
  if (asked === '' && isNarrowed(filter)) setFilter(everySession);
  const search = useSettled(typed.trim());
  const shown = useShownAgents();
  useTellAddress();
  const wasArchive = textIn(address, 'archive') === 'yes';
  const tabs = useAgentsTabs();
  const [tab, setTab] = useTabInAddress<AgentsTabName>(
    ['agents', 'left', 'artifacts', 'unpushed', 'load', 'limits', 'archive'],
    (before) =>
      wasArchive || (before === 'archive' && shown.details !== undefined) ? 'archive' : undefined,
  );
  useKeepInAddress({
    ...addressOfSessionFilter(filter),
    q: search || undefined,
    archive: undefined,
  });
  useTellPart(pageOf(tab === 'agents' && (search || isNarrowed(filter)) ? 'search' : tab, shown));

  useEffect(() => begin(hubUrl), [begin, hubUrl]);

  const { requests, sessions, projects, conversations } = shown;
  const canStart = useNodes().data?.length !== 0;
  useNewKey(start.onPress, tab === 'agents' && canStart);
  const canFind = canStart || typed !== '' || isNarrowed(filter);
  return (
    <View flex={1} bg="$background">
      <WithDetails shown={shown} tab={tab}>
        <LendingHead
          head={
            <ListHead
              tabs={tabs}
              selected={tab}
              onSelect={setTab}
              finding={
                tab === 'agents' && canFind
                  ? { typed, filter, onType: setTyped, onFilter: setFilter }
                  : undefined
              }
            />
          }
        >
          {tab === 'left' ? <TodosScreen /> : null}
          {tab === 'artifacts' ? <ArtifactsScreen /> : null}
          {tab === 'unpushed' ? <UnpushedScreen /> : null}
          {tab === 'load' ? <LoadScreen /> : null}
          {tab === 'limits' ? <AccountsScreen /> : null}
          {tab === 'archive' ? (
            <ArchivedSessions sessions={sessions} above={<HiddenProjects />} />
          ) : null}
          {tab === 'agents' ? (
            <AgentsTab
              parts={tabs.filter(({ name }) => name === 'left' || name === 'artifacts')}
              onOpen={setTab}
              typed={typed}
              search={search}
              filter={filter}
              onFilter={setFilter}
              requests={requests}
              sessions={sessions}
              projects={projects}
              conversations={conversations}
            />
          ) : null}
          {tab === 'agents' && canStart ? (
            <FloatingButtons>
              <FloatingButton named {...start} />
            </FloatingButtons>
          ) : null}
        </LendingHead>
      </WithDetails>
    </View>
  );
}

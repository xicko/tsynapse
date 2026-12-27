import { Archive, Bot, Cpu, Gauge, GitBranch, ListTodo, Plus, Shapes } from '@tamagui/lucide-icons';
import { Button, PageTabs } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactNode } from 'react';
import { View, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { pageEdge } from '@/components/page-column';
import { useTabInAddress } from '@/components/tab-in-address';
import { useSettled } from '@/components/use-settled';
import { useHub } from '@/hub/hub-session';
import { HeaderAction } from '@/navigation/header-action';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useShownItem } from '@/navigation/details/shown-item';
import { useHasSidebar } from '@/navigation/layout-store';

import { AccountsScreen } from '../accounts/accounts-screen';
import { sequenceOf, startHref } from '../agent-routes';
import { ApprovalPage } from '../approvals/approval-screen';
import { useToReview } from '../artifacts/artifact-queries';
import { ArtifactsScreen } from '../artifacts/artifacts-screen';
import { AgentBeside } from '../beside/agent-beside';
import { ConversationPage } from '../conversations/conversation-screen';
import { HelperPage } from '../helpers/helper-screen';
import { LoadScreen } from '../load/load-screen';
import { ArchivedSessions } from '../organize/archived-sessions';
import { HiddenProjects } from '../projects/hidden-projects';
import { ProjectPage } from '../projects/project-screen';
import { PullPage } from '../pulls/pull-screen';
import { PullsPage } from '../pulls/pulls-screen';
import { SessionPage } from '../sessions/session-screen';
import { useOpenTodos } from '../todos/todo-queries';
import { TodosScreen } from '../todos/todos-screen';
import { UnpushedScreen } from '../unpushed/unpushed-screen';

import { AgentsTab } from './agents-tab';
import { overviewPage, useTellPart } from './part-on-screen';
import { useSeenStore } from './seen-store';

type AgentsTabName = 'agents' | 'left' | 'artifacts' | 'unpushed' | 'load' | 'limits' | 'archive';

const start = {
  label: 'Start an agent',
  icon: Plus,
  onPress: () => router.push(startHref()),
};

const noAgent = {
  title: 'Choose an agent',
  message: 'What it does and what it asks appear here.',
};

const nothingOpen = {
  title: 'Choose what to look at',
  message: 'It opens here, beside the chat with its agent.',
};

function StartBar() {
  return (
    <YStack
      px={pageEdge}
      py="$2"
      bg="$background"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <Button
        look="primary"
        icon={start.icon}
        width="100%"
        maxW="$width.narrow"
        self="center"
        onPress={start.onPress}
      >
        {start.label}
      </Button>
    </YStack>
  );
}

function useAgentsTabs() {
  const { data: todos } = useOpenTodos();
  const { data: toReview } = useToReview();
  return [
    { name: 'agents', label: 'Agents', icon: Bot },
    { name: 'left', label: 'Left for you', icon: ListTodo, count: todos?.length },
    { name: 'artifacts', label: 'Artifacts', icon: Shapes, count: toReview?.length },
    { name: 'unpushed', label: 'Not pushed', icon: GitBranch },
    { name: 'load', label: 'Load', icon: Cpu },
    { name: 'limits', label: 'Limits', icon: Gauge },
    { name: 'archive', label: 'Archive', icon: Archive },
  ] as const;
}

function useShownAgents() {
  const requests = useShownItem('request');
  const changes = useShownItem('changes');
  const helper = useShownItem('helper').shown;
  const projects = useShownItem('project');
  const conversations = useShownItem('conversation');
  const pull = useShownItem('pull').shown;
  const pulls = useShownItem('pulls').shown;
  const chosen = useShownItem();
  const sessions = changes.shown ? changes : chosen;
  const projectKey = projects.shown && `project ${projects.shown}`;
  const helperKey = helper && chosen.shown && `helper ${chosen.shown} ${helper}`;
  const conversation = conversations.shown && `conversation ${conversations.shown}`;
  const pullKey = pull ? `pull ${pull.replace('/', ' ')}` : pulls && `pulls ${pulls}`;
  const details =
    requests.shown ?? projectKey ?? pullKey ?? helperKey ?? conversation ?? sessions.shown;
  return { requests, sessions, projects, conversations, details };
}

type ShownAgents = ReturnType<typeof useShownAgents>;

type Part = AgentsTabName | 'search';

function pageOf(part: Part, { requests, projects, sessions }: ShownAgents): string {
  if (part === 'agents') return overviewPage;
  if (part !== 'archive' && part !== 'search') return `${overviewPage}/${part}`;
  if (requests.shown) return `${overviewPage}/approvals/${requests.shown}`;
  if (projects.shown) return `${overviewPage}/projects/${projects.shown}`;
  return `${overviewPage}/${sessions.shown ?? part}`;
}

type WithDetailsProps = {
  readonly shown: ShownAgents;
  readonly nothing?: typeof noAgent;
  readonly children: ReactNode;
};

function WithDetails({
  shown: { requests, details },
  nothing = noAgent,
  children,
}: WithDetailsProps) {
  const at = sequenceOf(useLocalSearchParams()['at']);
  return (
    <ListAndDetails
      shown={details}
      nothing={nothing}
      details={(id) => {
        if (id === requests.shown) return <ApprovalPage approvalId={id} />;
        const [kind, sessionId = '', helperId = ''] = id.split(' ');
        if (kind === 'pull') return <PullPage projectId={sessionId} number={Number(helperId)} />;
        if (kind === 'project') return <ProjectPage projectId={sessionId} />;
        if (kind === 'conversation') {
          return <ConversationPage nodeId={sessionId} conversationId={helperId} at={at} />;
        }
        if (kind === 'pulls') return <PullsPage projectId={sessionId} />;
        const isHelper = kind === 'helper';
        return (
          <AgentBeside sessionId={isHelper ? sessionId : id}>
            {isHelper ? (
              <HelperPage sessionId={sessionId} helperId={helperId} />
            ) : (
              <SessionPage sessionId={id} />
            )}
          </AgentBeside>
        );
      }}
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
  if (asked === '' && typed !== '') setTyped('');
  const search = useSettled(typed.trim());
  const shown = useShownAgents();
  const wasArchive = textIn(address, 'archive') === 'yes';
  const tabs = useAgentsTabs();
  const [tab, setTab] = useTabInAddress<AgentsTabName>(
    ['agents', 'left', 'artifacts', 'unpushed', 'load', 'limits', 'archive'],
    (before) =>
      wasArchive || (before === 'archive' && shown.details !== undefined) ? 'archive' : undefined,
  );
  const wide = useHasSidebar();
  useKeepInAddress({ q: search || undefined, archive: undefined });
  useTellPart(pageOf(tab === 'agents' && search ? 'search' : tab, shown));

  useEffect(() => begin(hubUrl), [begin, hubUrl]);

  const { requests, sessions, projects, conversations } = shown;
  return (
    <View flex={1} bg="$background">
      <PageTabs label="Parts of agents" tabs={tabs} selected={tab} onSelect={setTab}>
        {tab === 'left' ? <TodosScreen /> : null}
        {tab === 'artifacts' ? (
          <WithDetails shown={shown} nothing={nothingOpen}>
            <ArtifactsScreen />
          </WithDetails>
        ) : null}
        {tab === 'unpushed' ? <UnpushedScreen /> : null}
        {tab === 'load' ? <LoadScreen /> : null}
        {tab === 'limits' ? <AccountsScreen /> : null}
        {tab === 'archive' ? (
          <WithDetails shown={shown}>
            <ArchivedSessions sessions={sessions} above={<HiddenProjects />} />
          </WithDetails>
        ) : null}
        {tab === 'agents' ? (
          <WithDetails shown={shown}>
            <AgentsTab
              typed={typed}
              search={search}
              onType={setTyped}
              requests={requests}
              sessions={sessions}
              projects={projects}
              conversations={conversations}
            />
          </WithDetails>
        ) : null}
        {tab === 'agents' && !wide ? <StartBar /> : null}
      </PageTabs>
      {wide ? <HeaderAction {...start} /> : null}
    </View>
  );
}

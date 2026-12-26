import { Archive, Gauge, Plus } from '@tamagui/lucide-icons';
import { Button, EmptyState, SearchField, Swap } from '@tsynapse/ui';
import { router, useIsFocused, useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { useHub } from '@/hub/hub-session';
import { HeaderAction } from '@/navigation/header-action';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useShownItem, type ShownItem } from '@/navigation/details/shown-item';
import { useContentSize, useHasSidebar } from '@/navigation/layout-store';
import { SidePanel } from '@/navigation/side-panel/side-panel';
import { ListFooter } from '@/queries/query-list';
import { MovingRowView } from '@/queries/moving-row-view';
import { QueryView } from '@/queries/query-view';
import { useMovingRows } from '@/queries/use-moving-rows';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { limitsHref, startHref } from '../agent-routes';
import { ApprovalCard } from '../approvals/approval-card';
import { ApprovalPage } from '../approvals/approval-screen';
import { HelperPage } from '../helpers/helper-screen';
import { LoadStrip } from '../load/load-strip';
import { ChangesPage } from '../changes/changes-screen';
import { PagePage } from '../pages/page-screen';
import { HiddenProjects } from '../projects/hidden-projects';
import { ProjectCard } from '../projects/project-card';
import { ProjectPage } from '../projects/project-screen';
import { isLoneSession } from '../projects/project-words';
import { AskBox } from '../questions/ask-box';
import { QuestionsCard } from '../questions/questions-card';
import { ArchivedSessions } from '../organize/archived-sessions';
import { FoundSessions } from '../search/found-sessions';
import { SessionPage } from '../sessions/session-screen';
import { useComputers } from '../use-computers';
import { useStandstill } from '../use-standstill';

import type { ListedProject } from './arrange-projects';
import { overviewRows, type OverviewRow } from './overview-rows';
import { useSeenStore } from './seen-store';
import { SessionCard } from './session-card';
import { TmuxAgentCard } from './tmux-agent-card';
import { useTmuxAgents } from './tmux-agents';
import { useOverview } from './use-overview';

const gap = 12;
const minColumnWidth = 360;
const minute = 60_000;

type CardRowProps = { readonly columns: number; readonly children: readonly ReactElement[] };

function CardRow({ columns, children }: CardRowProps) {
  return (
    <XStack gap={gap}>
      {Array.from({ length: columns }, (_, column) => (
        <View key={children[column]?.key ?? column} grow={1} shrink={1} flexBasis={0} minW={0}>
          {children[column]}
        </View>
      ))}
    </XStack>
  );
}

type RowProps = {
  readonly row: OverviewRow;
  readonly columns: number;
  readonly now: number;
  readonly requests: ShownItem;
  readonly sessions: ShownItem;
  readonly projects: ShownItem;
};

type ProjectInListProps = Pick<RowProps, 'now' | 'sessions' | 'projects'> & ListedProject;

function ProjectInList({ project, news, now, sessions, projects }: ProjectInListProps) {
  const computers = useComputers();
  const { standstillOf } = useStandstill();
  const { manager } = project;
  const standstill = manager && standstillOf(manager, now);
  if (manager && isLoneSession(project)) {
    return (
      <SessionCard
        session={manager}
        computer={computers.nameOf(manager.nodeId)}
        standstill={standstill}
        news={news}
        now={now}
        shown={sessions.isShown(manager.id)}
      />
    );
  }
  const isShown = projects.isShown(project.id);
  const part = isShown ? 'project' : manager && sessions.isShown(manager.id) ? 'manager' : 'none';
  return (
    <ProjectCard
      project={project}
      standstill={standstill}
      news={news}
      now={now}
      shown={isShown === undefined ? undefined : part}
    />
  );
}

function Row({ row, columns, now, requests, sessions, projects }: RowProps) {
  const computers = useComputers();
  if (row.kind === 'heading') {
    return (
      <YStack px="$1" mt="$2" gap="$1">
        <Text role="heading" fontSize="$2" fontWeight="600" color="$textMuted">
          {row.title}
        </Text>
        {row.note ? (
          <Text fontSize="$2" color="$textMuted">
            {row.note}
          </Text>
        ) : null}
      </YStack>
    );
  }
  if (row.kind === 'questions') return <QuestionsCard sessions={sessions} now={now} />;
  if (row.kind === 'tmux') {
    return (
      <CardRow columns={columns}>
        {row.items.map((item) => (
          <TmuxAgentCard
            key={item.key}
            item={item}
            computer={computers.nameOf(item.session.nodeId)}
            now={now}
          />
        ))}
      </CardRow>
    );
  }
  return (
    <CardRow columns={columns}>
      {row.kind === 'approvals'
        ? row.items.map((approval) => (
            <ApprovalCard
              key={approval.id}
              approval={approval}
              shown={requests.isShown(approval.id)}
            />
          ))
        : row.items.map((item) => (
            <ProjectInList
              key={item.project.id}
              {...item}
              now={now}
              sessions={sessions}
              projects={projects}
            />
          ))}
    </CardRow>
  );
}

const start = {
  label: 'Start an agent',
  icon: Plus,
  onPress: () => router.push(startHref()),
};

function StartBar() {
  return (
    <YStack px={pageEdge} py="$2" bg="$background" borderTopWidth={1} borderColor="$borderColor">
      <Button
        look="primary"
        icon={start.icon}
        width="100%"
        maxW={420}
        self="center"
        onPress={start.onPress}
      >
        {start.label}
      </Button>
    </YStack>
  );
}

const keyOf = ({ key }: OverviewRow) => key;

type OverviewListProps = Pick<RowProps, 'requests' | 'sessions' | 'projects'>;

function OverviewList({ requests, sessions, projects }: OverviewListProps) {
  const { width } = useContentSize();
  const now = useNow(minute);
  const { query, recent, loadNextPage } = useOverview(now, sessions.shown);
  const tmuxAgents = useTmuxAgents(useIsFocused());
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const columns = Math.max(1, Math.floor(width / minColumnWidth));
  const { rows, markClosed } = useMovingRows({
    rows: query.data ? overviewRows(query.data, tmuxAgents, columns) : [],
    keyOf,
    listId: String(columns),
  });

  return (
    <QueryView query={query} loading="Loading agents…" failed="Could not load agents">
      {() => (
        <FlatList
          testID="agents-list"
          data={rows}
          keyExtractor={({ key }) => key}
          renderItem={({ item }) => (
            <MovingRowView moves={item.moves} onClosed={() => markClosed(item.key)}>
              <Row
                row={item.row}
                columns={columns}
                now={now}
                requests={requests}
                sessions={sessions}
                projects={projects}
              />
            </MovingRowView>
          )}
          contentContainerStyle={{ flexGrow: 1, gap, padding: pageEdge, paddingBottom: spaceBelow }}
          refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          onEndReached={recent.isFetchNextPageError ? undefined : loadNextPage}
          ListEmptyComponent={
            <EmptyState
              title="No agents yet"
              message="Start Claude Code or Codex on any of your computers and follow it from here."
            />
          }
          ListFooterComponent={
            <ListFooter
              loading={recent.isFetchingNextPage}
              failed={recent.isFetchNextPageError}
              onRetry={loadNextPage}
            />
          }
        />
      )}
    </QueryView>
  );
}

const noAgent = {
  title: 'Choose an agent',
  message: 'What it does and what it asks appear here.',
};

export function AgentsScreen() {
  const { hubUrl } = useHub();
  const begin = useSeenStore((state) => state.begin);
  const requests = useShownItem('request');
  const changes = useShownItem('changes');
  const helper = useShownItem('helper').shown;
  const page = useShownItem('page').shown;
  const projects = useShownItem('project');
  const chosen = useShownItem();
  const sessions = changes.shown ? changes : chosen;
  const changesKey = changes.shown && `changes ${changes.shown}`;
  const projectKey = projects.shown && `project ${projects.shown}`;
  const helperKey = helper && chosen.shown && `helper ${chosen.shown} ${helper}`;
  const address = useLocalSearchParams();
  const [typed, setTyped] = useState(() => textIn(address, 'q') ?? '');
  const search = useSettled(typed.trim());
  const [archive, setArchive] = useState(() => textIn(address, 'archive') === 'yes');
  useKeepInAddress({ q: search || undefined, archive: archive ? 'yes' : undefined });

  useEffect(() => begin(hubUrl), [begin, hubUrl]);

  return (
    <>
      <ListAndDetails
        shown={requests.shown ?? projectKey ?? changesKey ?? helperKey ?? sessions.shown}
        nothing={noAgent}
        details={(id) => {
          if (id === requests.shown) return <ApprovalPage approvalId={id} />;
          if (id === changesKey) return <ChangesPage sessionId={id.slice('changes '.length)} />;
          const [kind, sessionId = '', helperId = ''] = id.split(' ');
          if (kind === 'project') return <ProjectPage projectId={sessionId} />;
          const isHelper = kind === 'helper';
          const agent = isHelper ? sessionId : id;
          return (
            <SidePanel
              label="Page from the agent"
              panel={page ? <PagePage sessionId={agent} pageId={page} /> : null}
            >
              {isHelper ? (
                <HelperPage sessionId={sessionId} helperId={helperId} />
              ) : (
                <SessionPage sessionId={id} />
              )}
            </SidePanel>
          );
        }}
      >
        <PageColumn kind="list" pt="$2">
          <XStack gap="$2">
            <SearchField label="Search agents" value={typed} onChange={setTyped} />
            <Button
              width={44}
              height={44}
              p={0}
              role="switch"
              aria-checked={archive}
              aria-label="Show the archive"
              look={archive ? 'selected' : 'secondary'}
              icon={Archive}
              onPress={() => setArchive(!archive)}
            />
            <Button
              width={44}
              height={44}
              p={0}
              aria-label="Accounts and limits"
              icon={Gauge}
              onPress={() => router.push(limitsHref)}
            />
          </XStack>
          <View pt="$2">
            <AskBox />
          </View>
          <LoadStrip />
        </PageColumn>
        <Swap at={search ? 'found' : archive ? 'archive' : 'all'} style={{ flex: 1 }}>
          {search ? (
            <FoundSessions search={search} sessions={sessions} />
          ) : archive ? (
            <ArchivedSessions sessions={sessions} above={<HiddenProjects />} />
          ) : (
            <OverviewList requests={requests} sessions={sessions} projects={projects} />
          )}
        </Swap>
      </ListAndDetails>
      {useHasSidebar() ? <HeaderAction {...start} /> : <StartBar />}
    </>
  );
}

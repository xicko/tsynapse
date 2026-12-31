import { hubEventTypes, type HubEvent } from '@tsynapse/api';
import { QueryClient, type InfiniteData, type QueryKey } from '@tanstack/react-query';

import { agentKeys } from '@/features/agents/keys';
import { clipKeys } from '@/features/clipboard/keys';
import { consentKeys } from '@/features/consents/keys';
import { deviceKeys } from '@/features/devices/keys';
import { explorerKeys } from '@/features/explorer/keys';
import { fileKeys } from '@/features/files/keys';
import { folderKeys } from '@/features/folders/keys';
import { hubStatusKeys } from '@/features/hub-status/keys';
import { jobKeys } from '@/features/jobs/keys';
import { mockLocationKeys } from '@/features/mock-location/keys';
import { nodeKeys } from '@/features/nodes/keys';
import { noteKeys } from '@/features/notes/keys';
import { notificationKeys } from '@/features/notifications/keys';
import { problemKeys } from '@/features/problems/keys';
import { remoteKeys } from '@/features/remote/keys';
import { securityKeys } from '@/features/security/keys';
import { settingsKeys } from '@/features/settings/keys';
import { terminalKeys } from '@/features/terminals/keys';
import { ruleKeys } from '@/features/rules/keys';
import { tagKeys } from '@/features/tags/keys';
import { testPhoneKeys } from '@/features/test-phones/keys';
import type { Page } from '@/queries/pages';

import { forgetDeleted, staleQueries } from './event-queries';

const everyKey = {
  devices: deviceKeys.list,
  consent: consentKeys.one('a'),
  waitingConsents: consentKeys.waiting,
  device: deviceKeys.detail('a'),
  otherDevice: deviceKeys.detail('b'),
  nodes: nodeKeys.list,
  deviceNames: agentKeys.deviceNames,
  connections: remoteKeys.connections,
  notifications: notificationKeys.list({ deviceId: 'a' }),
  notification: notificationKeys.detail('a'),
  chat: notificationKeys.chat('b'),
  senders: notificationKeys.senders,
  rules: notificationKeys.rules,
  happenings: ruleKeys.list,
  happening: ruleKeys.detail('a'),
  happeningRuns: ruleKeys.runs('a'),
  notes: noteKeys.list,
  newestNote: noteKeys.newest,
  chats: noteKeys.chats,
  chatWithDesk: noteKeys.with('desk'),
  jobs: jobKeys.list,
  job: jobKeys.detail('a'),
  otherJob: jobKeys.detail('b'),
  jobRuns: jobKeys.runs('a'),
  mockLocations: mockLocationKeys.list,
  mockLocation: mockLocationKeys.one('a'),
  otherMockLocation: mockLocationKeys.one('b'),
  settings: settingsKeys.current,
  lookout: settingsKeys.lookout,
  handOvers: agentKeys.handOvers,
  skills: agentKeys.skillsOf('desk'),
  files: fileKeys.list('photo'),
  file: fileKeys.detail('a'),
  fileGroup: fileKeys.group('a'),
  inFileGroup: fileKeys.contentsOf('a'),
  space: fileKeys.space,
  arrivals: fileKeys.arrivals,
  runningSessions: agentKeys.runningSessions,
  recentSessions: agentKeys.recentSessions,
  morning: agentKeys.morning,
  projects: agentKeys.projectList,
  hiddenProjects: agentKeys.hiddenProjects,
  project: agentKeys.project('a'),
  projectSessions: agentKeys.projectSessions('a'),
  tokenUse: agentKeys.tokenUse('today'),
  todos: agentKeys.openTodos,
  laterTodos: agentKeys.laterTodos,
  toReview: agentKeys.toReview,
  artifacts: agentKeys.artifacts('a'),
  session: agentKeys.session('a'),
  otherSession: agentKeys.session('b'),
  sessionEvents: agentKeys.events('a'),
  sessionHelpers: agentKeys.helperList('a'),
  helperEvents: agentKeys.helperEvents('a', 'c'),
  otherHelpers: agentKeys.helperList('b'),
  approvals: agentKeys.waitingApprovals,
  approval: agentKeys.approval('a'),
  providers: agentKeys.providers,
  questions: agentKeys.questions,
  questionChoices: agentKeys.questionChoicesWith('desk', 'claude'),
  accounts: agentKeys.accounts,
  load: agentKeys.loadOf('desk'),
  loadLimits: agentKeys.loadLimits,
  clones: agentKeys.clones,
  terminals: terminalKeys.list,
  clips: clipKeys.list('photo'),
  testPhones: testPhoneKeys.list,
  tags: tagKeys.list,
  backups: settingsKeys.backups,
  folders: folderKeys.list,
  explorerJobs: explorerKeys.jobs('a'),
  summaryApps: notificationKeys.summaryApps,
  problems: problemKeys.list,
  appTrial: hubStatusKeys.appTrial,
  securityEvents: securityKeys.events,
  securityKinds: securityKeys.kinds,
  securityWatchers: securityKeys.watchers,
  presence: deviceKeys.presence,
} satisfies Record<string, QueryKey>;

const sessionLists = [
  'runningSessions',
  'recentSessions',
  'questions',
  'morning',
  'projects',
  'hiddenProjects',
  'project',
  'projectSessions',
] as const;

const refreshes: Record<HubEvent['type'], readonly (keyof typeof everyKey)[]> = {
  ready: [],
  heartbeat: [],
  'device.updated': ['devices', 'device', 'nodes', 'senders', 'deviceNames'],
  'consents.updated': ['consent', 'waitingConsents'],
  'devices.synced': ['devices', 'device', 'otherDevice'],
  'node.updated': [
    'nodes',
    'devices',
    'device',
    'otherDevice',
    'connections',
    'providers',
    'questionChoices',
    'terminals',
    'backups',
  ],
  'presence.updated': ['presence'],
  'notification.created': ['notifications', 'senders', 'chat'],
  'notification.deleted': ['notifications', 'notification', 'chat'],
  'notification.dismissed': ['notifications', 'notification'],
  'note.created': ['notes', 'newestNote'],
  'note.deleted': ['notes', 'newestNote'],
  'note.delivered': ['notes', 'newestNote'],
  'job.updated': ['jobs', 'job', 'jobRuns', 'tags'],
  'settings.updated': ['settings', 'lookout', 'handOvers', 'skills', 'summaryApps'],
  'file.created': ['files', 'fileGroup', 'inFileGroup', 'space'],
  'file.updated': ['files', 'fileGroup', 'inFileGroup', 'file'],
  'file.group.updated': ['files', 'fileGroup'],
  'file.group.deleted': ['files', 'fileGroup', 'inFileGroup', 'space'],
  'file.arrived': ['arrivals'],
  'file.arrivals.cleared': ['arrivals'],
  'file.deleted': ['files', 'fileGroup', 'inFileGroup', 'file', 'space'],
  'agent.session.updated': [...sessionLists, 'session', 'tokenUse'],
  'agent.session.deleted': [
    ...sessionLists,
    'session',
    'tokenUse',
    'todos',
    'laterTodos',
    'toReview',
    'artifacts',
  ],
  'agent.event.created': ['sessionEvents'],
  'agent.helper.updated': ['sessionHelpers', 'helperEvents'],
  'agent.approval.updated': ['approvals', 'approval', 'projects', 'hiddenProjects', 'project'],
  'agent.accounts.updated': ['accounts', 'questionChoices'],
  'agent.limits.updated': ['load', 'loadLimits', 'questionChoices'],
  'agent.project.updated': [...sessionLists, 'session', 'otherSession', 'tokenUse'],
  'agent.clones.updated': ['clones'],
  'agent.todos.updated': ['todos', 'laterTodos', 'projects', 'hiddenProjects', 'project'],
  'agent.artifacts.updated': ['toReview', 'artifacts'],
  'test-phones.updated': ['testPhones'],
  'mock-location.updated': ['mockLocations', 'mockLocation'],
  'app-trial.updated': ['appTrial'],
  'tags.updated': ['tags'],
  'rules.updated': ['happenings', 'happening', 'happeningRuns'],
  'backups.updated': ['backups'],
  'folders.updated': ['folders'],
  'explorer.job.updated': ['explorerJobs'],
  'problem.updated': ['problems'],
  'security.updated': ['securityEvents', 'securityKinds', 'securityWatchers'],
  'terminals.updated': ['terminals'],
  'clipboard.updated': ['clips'],
  'message.announced': [],
  'message.withdrawn': [],
};

function eventOf(type: HubEvent['type']): HubEvent {
  const id = 'a';
  const data = {
    deviceId: id,
    nodeId: id,
    notificationId: id,
    noteId: id,
    jobId: id,
    fileId: id,
    groupId: id,
    sessionId: id,
    approvalId: id,
    projectId: id,
  };
  return { id: 'event-1', type, at: '2026-01-02T03:04:05Z', data } as unknown as HubEvent;
}

test('a message for one device leaves the room for all as it is', () => {
  const data = { noteId: 'a', deviceId: 'phone', recipientId: 'desk' };
  const event = { id: 'event-1', type: 'note.created', at: '2026-01-02T03:04:05Z', data } as const;
  expect(staleQueries(event, 'phone')).toEqual([noteKeys.chats, noteKeys.with('desk')]);
  expect(staleQueries(event, 'desk')).toEqual([noteKeys.chats, noteKeys.with('phone')]);
  expect(staleQueries(event, 'tablet')).toEqual([]);
  expect(staleQueries(event)).toEqual([noteKeys.chats, ...['phone', 'desk'].map(noteKeys.with)]);
});

test.each(hubEventTypes)('%s refreshes its queries and no others', async (type) => {
  const queryClient = new QueryClient();
  for (const queryKey of Object.values(everyKey)) queryClient.setQueryData(queryKey, {});
  for (const queryKey of staleQueries(eventOf(type))) {
    await queryClient.invalidateQueries({ queryKey });
  }
  const refreshed = Object.entries(everyKey)
    .filter(([, queryKey]) => queryClient.getQueryState(queryKey)?.isInvalidated)
    .map(([name]) => name);
  expect(refreshed.sort()).toEqual([...refreshes[type]].sort());
  queryClient.clear();
});

type Pages = InfiniteData<Page<{ readonly id: string }>>;

const pages: Pages = {
  pages: [{ items: [{ id: 'a' }, { id: 'b' }], nextCursor: 'more' }, { items: [{ id: 'c' }] }],
  pageParams: [undefined, 'more'],
};

test.each([
  ['note.deleted', noteKeys.list],
  ['notification.deleted', notificationKeys.list({ deviceId: 'a' })],
  ['file.deleted', fileKeys.list('photo')],
  ['agent.session.deleted', agentKeys.recentSessions],
] as const)('%s takes the item out of the loaded pages', (type, queryKey) => {
  const queryClient = new QueryClient();
  queryClient.setQueryData(queryKey, pages);
  forgetDeleted(queryClient, eventOf(type));
  expect(queryClient.getQueryData<Pages>(queryKey)?.pages).toEqual([
    { items: [{ id: 'b' }], nextCursor: 'more' },
    { items: [{ id: 'c' }] },
  ]);
  queryClient.clear();
});

test('a deletion before the list was loaded changes nothing', () => {
  const queryClient = new QueryClient();
  forgetDeleted(queryClient, eventOf('note.deleted'));
  expect(queryClient.getQueryData(noteKeys.list)).toBeUndefined();
});

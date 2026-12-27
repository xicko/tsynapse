import type {
  AgentEvent,
  AgentFolderChanges,
  AgentProject,
  AgentSession,
  BackupState,
  Device,
  HubStatus,
  Job,
  Note,
  Notification,
} from '@tsynapse/api';

import { createDevice } from './device-fixture.ts';
import { createJob } from './job-fixture.ts';

const at = '2026-01-02T03:04:05Z';
const words = 'Some words that need more than one line on a phone. ';
const longCode = `const answer = await fetchSomething({ ${'option: true, '.repeat(20)} });`;
const table = [
  '| Name | State | What it does | Where it is | Since when |',
  '|---|---|---|---|---|',
  `| one | fine | ${words} | ${words} | today |`,
].join('\n');

const many = <Item>(count: number, create: (index: number) => Item) =>
  Array.from({ length: count }, (_, index) => create(index));

const idOf = (index: number) => `01940000-0000-7000-8000-${String(index).padStart(12, '0')}`;

const devices: readonly Device[] = [
  createDevice({ battery: { level: 80, charging: false, measuredAt: at } }),
  createDevice({ id: 'desktop', os: 'windows', online: false }),
  createDevice({ id: 'laptop', os: 'macOS' }),
  createDevice({ id: 'server', os: 'linux', tags: ['tag:server'] }),
];

const notes: readonly Note[] = many(40, (index) => ({
  id: idOf(1000 - index),
  deviceId: 'laptop',
  deviceName: 'laptop',
  body: words.repeat(1 + (index % 4)),
  createdAt: at,
}));

const notifications: readonly Notification[] = many(40, (index) => ({
  id: idOf(1000 - index),
  deviceId: 'phone',
  platform: 'android',
  appId: `com.example.app${index % 5}`,
  appName: `App ${index % 5}`,
  title: `Message ${index}`,
  body: words.repeat(1 + (index % 4)),
  postedAt: at,
}));

export const sessionId = idOf(1);

const session: AgentSession = {
  id: sessionId,
  nodeId: 'laptop',
  provider: 'claude',
  directory: '/projects/shop',
  title: 'Fix the checkout',
  prompt: 'Fix the checkout',
  approvalPolicy: 'ask',
  state: 'idle',
  lastSequence: 30,
  kept: false,
  createdBy: 'someone@example.com',
  createdAt: at,
  updatedAt: at,
};

const project: AgentProject = {
  id: idOf(2),
  kind: 'repository',
  name: 'shop',
  repository: 'git.example.com/team/shop',
  manager: session,
  saying: words.repeat(3),
  computers: [
    { nodeId: 'laptop', agents: 1, atWork: 0, folders: ['/projects/shop'], updatedAt: at },
    { nodeId: 'server', agents: 2, atWork: 1, folders: ['/srv/shop'], updatedAt: at },
  ],
  workers: { total: 2, atWork: 1 },
  others: { total: 0, atWork: 0 },
  updatedAt: at,
};

const texts = [words.repeat(6), `\`\`\`ts\n${longCode}\n\`\`\``, table];

const events: readonly AgentEvent[] = many(30, (index) => ({
  sequence: index + 1,
  kind: 'message',
  text: texts[index % texts.length],
  at,
}));

const changes: AgentFolderChanges = {
  files: many(3, (index) => ({
    path: `src/cart/part-${index}.ts`,
    kind: 'change' as const,
    version: 'one',
    added: 2,
    removed: 1,
  })),
  nested: [],
  unlisted: 0,
  added: 6,
  removed: 3,
};

const jobs: readonly Job[] = [createJob()];

const backups: BackupState = {
  copies: { asked: false, late: false, keepers: [] },
  damagedFiles: 0,
  enabled: true,
  hour: 4,
  kept: 7,
  lostFiles: 0,
  running: false,
  timeZone: 'UTC',
};

const hubStatus: HubStatus = {
  version: '2026.1.1',
  startedAt: '2026-01-01T08:00:00Z',
  database: { sizeBytes: 8_000_000, connections: 2, mostConnections: 100, largestTables: [] },
  push: [],
  computers: [],
  devices: [],
  text: 'tsynapse 2026.1.1',
};

export const answers = {
  '/devices': { items: devices },
  '/devices/phone': devices[0],
  '/notes': { items: notes },
  '/notifications': { items: notifications },
  '/agent-projects': { items: [project] },
  '/agent-sessions': { items: [session] },
  [`/agent-sessions/${sessionId}`]: session,
  [`/agent-sessions/${sessionId}/events`]: { items: events },
  [`/agent-sessions/${sessionId}/changes`]: changes,
  [`/agent-sessions/${sessionId}/turns`]: { items: [] },
  '/jobs': { items: jobs },
  '/backup-state': backups,
  '/hub/status': hubStatus,
  '/lookout': {
    enabled: true,
    watcher: { deviceId: 'laptop', name: 'laptop' },
    isWatched: true,
    computers: [{ deviceId: 'laptop', name: 'laptop' }],
  },
  '/settings': {
    alertsEnabled: true,
    wakeEnabled: true,
    agentPolicies: { claude: 'auto' },
    agentPolicyExceptions: { laptop: 'ask' },
    updatedAt: at,
  },
};

import type {
  AgentApproval,
  AgentEvent,
  AgentProject,
  AgentSession,
  Device,
  File,
  FileSpace,
  Node,
  Notification,
  Terminal,
} from '@tsynapse/api';

import { createDevice } from './device-fixture.ts';
import { answers as example } from './example-hub.ts';

export const now = '2026-09-18T13:32:00Z';
export const timeZone = 'Europe/London';

const at = (minutes: number) => new Date(Date.parse(now) + minutes * 60_000).toISOString();

let made = 0;
const newId = () => `01940000-0000-7000-8000-${String((made += 1)).padStart(12, '0')}`;

type NodeDetails = Partial<Node> & Pick<Node, 'id' | 'displayName' | 'os'>;

const createNode = (details: NodeDetails): Node => ({
  name: `${details.id}.example.ts.net`,
  version: '2026-09-17',
  arch: 'arm64',
  connected: true,
  connectedAt: at(-900),
  capabilities: ['agent', 'terminal', 'files'],
  withheldCapabilities: [],
  unavailableCapabilities: [],
  trust: { given: [], mayAllow: false },
  ...details,
});

const nodes: readonly Node[] = [
  createNode({ id: 'studio', displayName: 'Studio', os: 'macos' }),
  createNode({ id: 'tower', displayName: 'Tower', os: 'linux' }),
  createNode({ id: 'laptop', displayName: 'Laptop', os: 'macos' }),
  createNode({
    ...{ id: 'attic', displayName: 'Attic', os: 'windows', connected: false },
    disconnectedAt: at(-300),
  }),
];

const charge = (level: number, charging = false) => ({
  battery: { level, charging, measuredAt: at(-3) },
});

const deviceOf = (id: string, displayName: string, os: string, more: Partial<Device>) =>
  createDevice({
    ...{ id, displayName, os, hostname: id, name: `${id}.example.ts.net` },
    lastSeenAt: at(-1),
    ...more,
  });

const phone = { receivesFiles: true, system: 'Android 17' };
const devices: readonly Device[] = [
  deviceOf('phone', 'My phone', 'android', {
    ...{ current: true, facts: { ...phone, kind: 'phone', model: 'Example Phone 9' } },
    ...charge(82),
  }),
  deviceOf('tablet', 'Tablet', 'android', {
    facts: { ...phone, kind: 'tablet', model: 'Example Tab' },
    ...charge(34, true),
  }),
  deviceOf('studio', 'Studio', 'macOS', {
    facts: { kind: 'desktop', model: 'Mac mini', system: 'macOS 26.2', receivesFiles: true },
  }),
  deviceOf('laptop', 'Laptop', 'macOS', {
    facts: { kind: 'laptop', model: 'MacBook Air', system: 'macOS 26.2', receivesFiles: true },
    ...charge(61),
  }),
  deviceOf('tower', 'Tower', 'linux', {
    ...{ hostsHub: true },
    facts: { kind: 'server', model: 'Example Server', system: 'Ubuntu 24.04', receivesFiles: true },
  }),
  deviceOf('attic', 'Attic', 'windows', {
    ...{ online: false, lastSeenAt: at(-300) },
    facts: { kind: 'desktop', model: 'Example PC', system: 'Windows 11', receivesFiles: true },
  }),
];

const notice = (
  minutes: number,
  appName: string,
  title: string,
  body: string,
  deviceId = 'phone',
): Notification => ({
  id: newId(),
  deviceId,
  platform: deviceId === 'tower' ? 'linux' : 'android',
  appId: `com.example.${appName.toLowerCase()}`,
  appName,
  title,
  body,
  postedAt: at(minutes),
});

const notifications: readonly Notification[] = [
  notice(-2, 'Messages', 'Grace', 'The parcel is here. Shall I bring it over tonight?'),
  notice(-9, 'Bank', 'Your code is 481 920', 'It is valid for five minutes. Never share it.'),
  notice(-26, 'Calendar', 'Dentist at 15:30', 'Leave at 15:05 to be on time.'),
  notice(-44, 'Backup', 'Backup finished', '214 files, 3.1 GB', 'tower'),
  notice(
    -71,
    'Mail',
    'Ada: the garden',
    'Here are the pictures of the new beds. The roses did well.',
  ),
  notice(
    -95,
    'Weather',
    'Rain from 18:00',
    'Take an umbrella if you go out this evening.',
    'tablet',
  ),
  notice(-140, 'Messages', 'Garden club', 'Alan: who has the key to the shed?'),
];

const file = (
  minutes: number,
  name: string,
  mediaType: string,
  sizeBytes: number,
  more: Partial<File> = {},
): File => ({
  ...{ id: newId(), deviceId: 'phone', name, mediaType, sizeBytes },
  sha256: 'a'.repeat(64),
  createdAt: at(minutes),
  ...more,
});

const files: readonly File[] = [
  file(-4, 'plan-of-the-garden.pdf', 'application/pdf', 2_400_000, {
    ...{ recipientId: 'studio', deliveredAt: at(-4) },
  }),
  file(-35, 'holiday.mp4', 'video/mp4', 734_000_000, {
    ...{ recipientId: 'laptop', deliveredAt: at(-30) },
  }),
  file(-80, 'notes.sql', 'application/sql', 18_200_000, { deviceId: 'tower' }),
  file(-140, 'roses.jpg', 'image/jpeg', 3_900_000, { deviceId: 'tablet' }),
  file(-190, 'minutes-of-the-meeting.docx', 'application/msword', 86_000, { deviceId: 'laptop' }),
  file(-1500, 'contract.pdf', 'application/pdf', 410_000, {
    ...{ deviceId: 'laptop', recipientId: 'phone', deliveredAt: at(-1490) },
  }),
  file(-1580, 'recipes.zip', 'application/zip', 52_300_000, { deviceId: 'studio' }),
];

const fileSpace: FileSpace = {
  ...{ totalBytes: 512e9, freeBytes: 371e9, availableBytes: 366e9 },
  ...{ usedBytes: 24.6e9, unfinishedBytes: 0, undeliveredSeconds: 0 },
};

const sessions: AgentSession[] = [];

function createSession(details: Partial<AgentSession>): AgentSession {
  const session: AgentSession = {
    id: newId(),
    nodeId: 'tower',
    provider: 'claude',
    directory: '/projects/shop',
    title: 'Agent',
    prompt: 'Continue',
    approvalPolicy: 'auto',
    state: 'idle',
    lastSequence: 30,
    seenThrough: 30,
    kept: false,
    createdBy: 'phone',
    createdAt: at(-600),
    updatedAt: at(-10),
    ...details,
  };
  sessions.push(session);
  return session;
}

const isBusy = ({ state }: AgentSession) => ['starting', 'working', 'waiting'].includes(state);
const tally = (list: readonly AgentSession[]) => ({
  total: list.length,
  atWork: list.filter(isBusy).length,
});

type ProjectDetails = {
  readonly name: string;
  readonly saying: string;
  readonly manager: Partial<AgentSession>;
  readonly workers: readonly Partial<AgentSession>[];
  readonly more?: Partial<AgentProject>;
};

function createProject({ name, saying, manager, workers, more }: ProjectDetails): AgentProject {
  const projectId = newId();
  const lead = createSession({ ...manager, projectId, role: 'manager' });
  const crew = workers.map((one) => createSession({ ...one, projectId, role: 'worker' }));
  const all = [lead, ...crew];
  const places = [...new Set(all.map(({ nodeId }) => nodeId))].map((nodeId) => {
    const there = all.filter((one) => one.nodeId === nodeId);
    const folders = [...new Set(there.map(({ directory }) => directory))];
    return { nodeId, folders, agents: there.length, atWork: tally(there).atWork };
  });
  return {
    id: projectId,
    kind: 'repository',
    name,
    manager: lead,
    saying,
    computers: places.map((place) => ({ ...place, updatedAt: lead.updatedAt })),
    workers: tally(crew),
    others: { total: 0, atWork: 0 },
    updatedAt: lead.updatedAt,
    ...more,
  };
}

const worker = (
  title: string,
  nodeId: string,
  state: AgentSession['state'] = 'working',
  minutes = -2,
  more: Partial<AgentSession> = {},
): Partial<AgentSession> => ({ title, nodeId, state, updatedAt: at(minutes), ...more });

const shop = createProject({
  name: 'Shop',
  saying:
    '**Cards** and search are being built. Two pull requests wait for the check, then I join them and start the release.',
  manager: {
    ...{ title: 'Release 4 of the shop', state: 'working', updatedAt: at(-1) },
    tasks: { total: 9, done: 5, items: [] },
  },
  workers: [
    worker('Checkout with saved cards', 'tower', 'waiting', -1, { model: 'opus' }),
    worker('Faster search', 'studio', 'working', -3, { directory: '/code/shop' }),
    worker('Test on an old Mac', 'laptop', 'working', -4, { provider: 'codex' }),
    worker('Emails for returns', 'tower', 'working', -6),
    worker('Clean up the cart', 'studio', 'idle', -40),
  ],
  more: { repository: 'git.example.com/ada/shop', pinned: true, waiting: 1 },
});

const projects: readonly AgentProject[] = [
  shop,
  createProject({
    name: 'Garden',
    saying: 'Three workers are on it. I tell you when the plan for October is ready.',
    manager: { title: 'Garden', nodeId: 'studio', updatedAt: at(-2) },
    workers: [
      worker('Water plan for October', 'studio'),
      worker('Read the rain meter', 'tower'),
      worker('Pictures of the beds', 'laptop'),
    ],
  }),
  createProject({
    name: 'Weather station',
    saying: 'The driver reads the sensor now. Next I compare its numbers with the old station.',
    manager: { title: 'Weather', state: 'working', updatedAt: at(-5) },
    workers: [
      worker('Driver for the wind sensor', 'tower', 'working', -5),
      worker('Charts', 'tower', 'idle', -90),
    ],
  }),
  createProject({
    name: 'Family photos',
    saying:
      'All 12,400 photos are sorted by year. 310 doubles are in a folder of their own. Please look at them before I delete anything.',
    manager: { title: 'Photos', nodeId: 'laptop', updatedAt: at(-55), lastSequence: 44 },
    workers: [worker('Find doubles', 'laptop', 'idle', -60)],
  }),
  createProject({
    name: 'Tax 2026',
    saying: 'The form is filled in. The number in line 41 needs your decision.',
    manager: { title: 'Tax', nodeId: 'studio', provider: 'codex', updatedAt: at(-1500) },
    workers: [worker('Read the receipts', 'studio', 'idle', -1500)],
    more: { kind: 'folder' },
  }),
];

function sessionNamed(wanted: string): AgentSession {
  const found = sessions.find(({ title }) => title === wanted);
  if (!found) throw new Error(`there is no session ${wanted}`);
  return found;
}

const checkout = sessionNamed('Checkout with saved cards');

type Told = Omit<AgentEvent, 'sequence' | 'at'>;

const timed = (events: readonly Told[]): readonly AgentEvent[] =>
  events.map((event, index) => ({ ...event, sequence: index + 1, at: at(index * 3 - 40) }));

const step = (tool: string, action: AgentEvent['action'], about: string): Told => ({
  ...{ kind: 'result', tool, about, text: 'fine', call: newId() },
  ...(action ? { action } : {}),
});

const checkoutChat = timed([
  {
    kind: 'prompt',
    text: 'Let people pay with a card that they saved. Keep the old way for guests.',
  },
  {
    kind: 'message',
    text: 'I read the checkout first. Then I store each card as a token of the bank.',
  },
  step('Grep', 'search', 'saveCard'),
  step('Read', 'read', 'src/checkout/pay.ts'),
  step('Edit', 'edit', 'src/checkout/pay.ts'),
  step('Edit', 'edit', 'src/checkout/cards.ts'),
  step('Bash', 'run', 'pnpm test checkout'),
  {
    kind: 'message',
    text: [
      'The checkout knows **saved cards** now:',
      '- a guest sees the same page as before\n- a member picks a card or adds one\n- a card that ran out is greyed out',
      'The number never reaches our database, only a token of the bank does. All 48 tests pass.',
      'For the form I need one small package, `card-field`. May I add it?',
    ].join('\n\n'),
  },
]);

const managerChat = timed([
  {
    kind: 'prompt',
    text: 'Make release 4 ready: saved cards, faster search, emails for returns. Test it on an old Mac too.',
  },
  {
    kind: 'message',
    text: 'I split it into four parts and gave each to a worker. The cards and the emails run on the **Tower**, search on the **Studio**, and the test on the old Mac on the **Laptop**.',
  },
  { kind: 'prompt', text: 'The emails should name the carrier, too.' },
  {
    kind: 'message',
    text: 'I told the worker. The cart is done, I looked at its changes and its tests pass. **Cards** and search are still being built, and the worker for the cards asks whether it may add a package.',
  },
]);

const request: AgentApproval = {
  id: newId(),
  sessionId: checkout.id,
  projectId: shop.id,
  role: 'worker',
  kind: 'permission',
  tool: 'Bash',
  summary: 'command: pnpm add card-field',
  status: 'pending',
  repeatable: true,
  createdAt: at(-1),
  expiresAt: at(400),
};

export const terminal: Terminal = {
  id: newId(),
  nodeId: 'tower',
  createdAt: at(-20),
  directory: '/projects/shop',
  running: 'bash',
};

const nothingChanged = { files: [], nested: [], unlisted: 0, added: 0, removed: 0 };

const answersAbout = (session: AgentSession) => {
  const path = `/agent-sessions/${session.id}`;
  const events = session === checkout ? checkoutChat : managerChat;
  return {
    [path]: session,
    [`${path}/events`]: { items: events },
    [`${path}/messages`]: { items: [] },
    [`${path}/changes`]: nothingChanged,
    [`${path}/turns`]: { items: [] },
  };
};

export const checkoutId = checkout.id;
export const shopId = shop.id;

const byPath = <Item extends { readonly id: string }>(path: string, items: readonly Item[]) =>
  Object.fromEntries(items.map((item) => [`${path}/${item.id}`, item]));

export const answers: Readonly<Record<string, unknown>> = {
  ...example,
  '/nodes': { items: nodes },
  '/devices': { items: devices },
  '/notifications': { items: notifications },
  '/agent-projects': { items: projects },
  '/agent-sessions': { items: sessions.filter(({ projectId }) => projectId === shop.id) },
  '/agent-approvals': { items: [request] },
  '/agent-providers': {
    problems: [],
    items: nodes.map(({ id }) => ({
      ...{ nodeId: id, name: 'claude', version: '2.1.358', directories: ['/projects'] },
      offers: ['settings', 'commands', 'files', 'queue', 'auto'],
    })),
  },
  '/files': { items: files },
  '/file-entries': { items: files.map((one) => ({ file: one })) },
  '/file-space': fileSpace,
  '/folders': { items: [] },
  '/terminals': { items: [terminal] },
  '/tmux-sessions': { complete: true, items: [] },
  ...byPath('/agent-approvals', [request]),
  ...byPath('/terminals', [terminal]),
  ...byPath('/devices', devices),
  ...byPath('/agent-projects', projects),
  ...Object.fromEntries(sessions.flatMap((session) => Object.entries(answersAbout(session)))),
};

const prompt = '\x1b[38;5;111mada@tower\x1b[0m:\x1b[38;5;147m~/shop\x1b[0m$ ';
const passed = (file: string, tests: number) =>
  ` \x1b[42;30m PASS \x1b[0m ${file} \x1b[2m(${tests} tests)\x1b[0m`;

export const screenOfTerminal = [
  `${prompt}git log --oneline -4`,
  '\x1b[33m4f1c22a\x1b[0m feat(cart): keep the cart for a week',
  '\x1b[33m9ab0d13\x1b[0m fix(search): find words with an accent',
  '\x1b[33m77e01bc\x1b[0m feat(mail): name the carrier',
  '\x1b[33m1c0de55\x1b[0m test(cart): fill the cart first',
  `${prompt}pnpm test`,
  '',
  passed('checkout/pay.test.ts', 48),
  passed('search/words.test.ts', 31),
  passed('mail/returns.test.ts', 12),
  '',
  '\x1b[1mTests:\x1b[0m \x1b[32m91 passed\x1b[0m, 91 total',
  '\x1b[1mTime:\x1b[0m  6.4 s',
  `${prompt}git push`,
  'To git.example.com:ada/shop.git',
  '   1c0de55..4f1c22a  main -> main',
  `${prompt}df -h /srv | tail -1`,
  '/dev/nvme0n1p2  915G  402G  467G  47% /srv',
  `${prompt}tsyn tell pnpm build`,
  '\x1b[2mbuilding 214 modules\x1b[0m',
  '  dist/index.html      1.2 kB',
  '  dist/shop.js       184.6 kB',
  '  dist/checkout.js    61.3 kB',
  '  dist/search.js      38.9 kB',
  '\x1b[32mdone in 12.8 s\x1b[0m',
  `${prompt}tsyn send dist.tar.gz`,
  'dist.tar.gz is on the hub for every device',
  prompt,
].join('\r\n');

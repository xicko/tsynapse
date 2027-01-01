import type {
  Consent,
  AdbConnection,
  Device,
  DevicePackages,
  FoundFile,
  Node,
  Package,
  RememberedComputer,
  Terminal,
  TmuxSession,
  VitalMinute,
} from '@tsynapse/api';

import { createDevice } from '../device-fixture.ts';
import type { EveryAnswer } from './answer-types.ts';
import { at, checksum, idOf, ids, listOf } from './basics.ts';

const longName = 'example-home-office-computer';
const computer = { receivesFiles: true, receivesCopies: true, appVersion: '2026.1.1' };

const home = { id: idOf(780), isHome: true };

const phone = createDevice({
  id: 'phone',
  current: true,
  battery: { level: 80, charging: false, measuredAt: at(-3) },
  phoneState: {
    freeBytes: 21_400_000_000,
    totalBytes: 128_000_000_000,
    startedAt: at(-7_000),
    measuredAt: at(-3),
  },
  config: { adbPort: 5555, character: 'corgi' },
  controlledBy: [{ deviceId: 'laptop', name: 'laptop', way: 'scrcpy', since: at(-12) }],
  place: { ...home, address: '192.0.2.20', seenAt: at(-1) },
  facts: { ...computer, kind: 'phone', model: 'Example Phone 9', system: 'Android 17' },
  lastSeenAt: at(-1),
});

const laptop = createDevice({
  id: 'laptop',
  os: 'macOS',
  config: { character: 'calico-cat' },
  place: { ...home, address: '192.0.2.21', seenAt: at(-1) },
  battery: { level: 61, charging: true, measuredAt: at(-4) },
  facts: { ...computer, kind: 'laptop', model: 'Example Book', system: 'macOS 26.2' },
  inUseSince: at(-25),
  power: {
    actions: ['sleep', 'restart', 'shut-down', 'lock'],
    forces: true,
    missing: [],
    wakeUp: 'likely',
  },
  networkCards: [
    {
      macAddress: '00:00:5e:00:53:01',
      medium: 'wired',
      source: 'computer',
      lastSeenAt: at(-5),
      name: 'en0',
    },
  ],
  lastSeenAt: at(-1),
});

const devices: readonly Device[] = [
  phone,
  laptop,
  createDevice({
    id: 'server',
    os: 'linux',
    config: { character: 'owl' },
    hostsHub: true,
    controlledBy: [
      { deviceId: 'laptop', name: 'laptop', way: 'vnc', since: at(-40) },
      { name: '203.0.113.9', way: 'remote-desktop' },
    ],
    tags: ['tag:server'],
    facts: { ...computer, kind: 'server', model: 'Example Server', system: 'Ubuntu 24.04' },
    lastSeenAt: at(-1),
  }),
  createDevice({
    id: 'desktop',
    displayName: longName,
    os: 'windows',
    online: false,
    facts: { ...computer, kind: 'desktop', model: 'Example PC', system: 'Windows 11' },
    wakeHelp: { chance: 'likely', helpers: ['server'] },
    lastSeenAt: at(-300),
  }),
];

const offered = [
  'agent',
  'terminal',
  'adb',
  'files',
  'folders',
  'wake',
  'power',
  'notifications',
] as const;

const nodeOf = (id: string, os: string, more: Partial<Node> = {}): Node => ({
  id,
  name: `${id}.example.test`,
  displayName: id,
  os,
  arch: 'arm64',
  version: '2026.1.1',
  connected: true,
  connectedAt: at(-900),
  capabilities: [...offered],
  withheldCapabilities: [],
  trust: { given: [{ capability: 'agent', source: 'app', at: at(-9_000) }], mayAllow: true },
  disks: [{ name: '/', totalBytes: 500e9, freeBytes: 200e9 }],
  disksAt: at(-10),
  update: { state: 'current' },
  ...more,
});

const consent: Consent = {
  id: idOf(1),
  deviceId: 'desk',
  deviceName: 'desk',
  says: 'Open a terminal on server',
  detail: 'make deploy',
  state: 'waiting',
  createdAt: at(-1),
  expiresAt: at(9),
};

const nodes: readonly Node[] = [
  nodeOf('laptop', 'macos', { capabilities: [...offered, 'explorer', 'camera'] }),
  nodeOf('server', 'linux', {
    capabilities: [...offered, 'explorer'],
    disks: [{ freeBytes: 2.3e11, totalBytes: 9.3e11, hasGrown: true }],
    disksAt: at(-20),
    withheldCapabilities: [{ capability: 'terminal', reason: 'Turned off on this computer.' }],
  }),
  nodeOf('desktop', 'windows', {
    displayName: longName,
    connected: false,
    disconnectedAt: at(-300),
    update: { state: 'waiting', reason: 'An agent is at work.' },
  }),
  nodeOf('old-laptop', 'macos', {
    connected: false,
    disconnectedAt: at(-9_000),
    leftTailnet: true,
  }),
];

const packagesOf = (kind: Package['kind'], names: readonly string[]) =>
  names.map((name): Package => ({ kind, name }));

const remembered: readonly RememberedComputer[] = [
  { deviceId: 'laptop', name: 'laptop', os: 'macos', programs: 6, readAt: at(-60) },
  { deviceId: 'server', name: 'server', os: 'linux', programs: 42, readAt: at(-60) },
  {
    deviceId: 'old-laptop',
    name: 'old laptop',
    os: 'macos',
    programs: 9,
    readAt: at(-9_000),
    gone: true,
  },
  { deviceId: 'desktop', name: 'desktop', os: 'windows', programs: 18, readAt: at(-400) },
];

const packagesOfOldLaptop: DevicePackages = {
  readAt: at(-9_000),
  items: [
    {
      manager: 'homebrew',
      readAt: at(-9_000),
      packages: [
        ...packagesOf('formula', ['example-editor', 'example-tests', 'example-tree']),
        ...packagesOf('cask', ['example-browser', 'example-player']),
      ],
    },
  ],
  others: { names: ['Example Scanner'], readAt: at(-9_000) },
};

const minuteOf = (index: number): VitalMinute => ({
  minute: at(index - 60),
  processor: 20 + ((index * 7) % 40),
  memory: 55 + (index % 6),
  receivedPerSecond: 40_000 + index * 900,
  sentPerSecond: 12_000 + index * 300,
  temperature: 48 + (index % 9),
});

const connections: readonly AdbConnection[] = [
  { nodeId: 'laptop', serial: '192.0.2.10:5555', deviceId: 'phone', state: 'device' },
];

const terminalOf = (index: number, more: Partial<Terminal> = {}): Terminal => ({
  id: idOf(1_100 + index),
  nodeId: 'laptop',
  directory: '/projects/shop',
  createdAt: at(-30 * (index + 1)),
  ...more,
});

const tmuxOf = (index: number, name: string): TmuxSession => ({
  id: `$${index}`,
  nodeId: 'server',
  name,
  createdAt: at(-900),
  activeAt: at(-5 * (index + 1)),
  attached: index,
  terminalIds: [],
  windows: [
    { id: '@1', name: 'shell', active: true, directory: '/srv/shop', running: 'bash', agents: [] },
    {
      id: '@2',
      name: 'agent',
      directory: '/srv/shop',
      running: 'claude',
      agents: [{ name: 'claude', title: 'Tidy the shelves', directory: '/srv/shop' }],
    },
  ],
});

const found = (name: string, isFolder: boolean): FoundFile => ({
  name,
  isFolder,
  folder: '/Users/someone/Documents',
  path: `/Users/someone/Documents/${name}`,
  changedAt: at(-2_000),
  ...(isFolder ? {} : { sizeBytes: 48_000 }),
});

export const deviceAnswers = {
  '/devices': { items: devices, syncedAt: at(-1) },
  '/devices/{deviceId}': laptop,
  '/devices/{deviceId}/adb/pair': { items: [{ nodeId: 'laptop', displayName: 'laptop' }] },
  '/devices/{deviceId}/apps': {
    items: [
      { package: 'com.example.mail', name: 'Mail' },
      { package: 'com.example.music', name: 'Music' },
      { package: 'com.example.settings', name: 'Settings', system: true },
    ],
  },
  '/devices/{deviceId}/bark': { state: 'off', mirrored: false },
  '/devices/{deviceId}/cameras': {
    items: [
      { id: 'built-in', name: 'Built-in camera', isPhone: false },
      { id: 'phone', name: 'Phone', isPhone: true },
    ],
  },
  '/devices/{deviceId}/neighbours': { items: [] },
  '/devices/{deviceId}/packages': {
    readAt: at(-60),
    items: [
      {
        manager: 'homebrew',
        readAt: at(-60),
        packages: [
          ...packagesOf('formula', ['example-editor', 'example-search', 'example-shell']),
          ...packagesOf('cask', ['example-browser', 'example-music']),
        ],
      },
      {
        manager: 'app_store',
        readAt: at(-60),
        packages: [{ name: 'Example Notes', number: '100000001' }],
      },
    ],
    others: { names: ['Example Camera', 'Example Printer'], readAt: at(-60) },
  },
  '/devices/{deviceId}/unread-messages': { items: [], knownSince: at(-900) },
  '/devices/{deviceId}/vital-history': {
    from: at(-60),
    until: at(0),
    items: listOf(60, minuteOf),
  },
  '/devices/{deviceId}/vitals': {
    measuredAt: at(0),
    seconds: 5,
    processor: { count: 8, percent: 23 },
    memory: { totalBytes: 16e9, usedBytes: 9e9 },
    network: { receivedPerSecond: 90_000, sentPerSecond: 24_000 },
    temperature: { celsius: 51, limitCelsius: 95 },
    graphics: [
      { name: 'Example Graphics 6', percent: 12, memory: { totalBytes: 8e9, usedBytes: 2e9 } },
    ],
    uptimeSeconds: 260_000,
  },
  '/approvers': {
    mayApprove: true,
    because: 'phone',
    items: [{ deviceId: 'phone', name: 'phone' }],
  },
  '/consents': {
    items: [
      consent,
      {
        ...consent,
        id: idOf(2),
        says: 'Change files on server and on its servers for one hour',
        detail: '',
        state: 'allowed',
        lastsSeconds: 3_600,
        decidedBy: 'Pixel',
        expiresAt: at(42),
      },
    ],
  },
  '/consents/{consentId}': consent,
  '/nodes': { items: nodes },
  '/nodes/{nodeId}/disk-history': {
    from: at(-10_080),
    until: at(0),
    disks: [
      {
        items: listOf(168, (index) => ({
          at: at(-60 * (167 - index)),
          freeBytes: 4e11 - index * 1e9,
        })),
      },
    ],
  },
  '/devices/{deviceId}/grown-folder': {
    folder: '~/Library/Application Support/Browser/Crash Reports',
    bytes: 7.2e10,
    since: at(-60 * 24 * 7),
  },
  '/package-lists': { items: remembered },
  '/presence': { state: 'home', deviceId: 'phone', since: at(-120) },
  '/adb/connections': { items: connections },
  '/test-phones': { items: [{ deviceId: 'phone', allowedAt: at(-900), allowedBy: 'laptop' }] },
  '/terminals': {
    items: [
      { ...terminalOf(0), id: ids.terminal, running: 'pnpm test' },
      terminalOf(1, { directory: '/projects/site' }),
      terminalOf(2, { nodeId: 'server', directory: '/srv/shop' }),
    ],
  },
  '/terminal-folders': { complete: true, items: ['/projects/shop', '/projects/site'] },
  '/agent-watches/{nodeId}': { available: true, on: false },
  '/terminal-projects': {
    complete: true,
    items: [
      {
        folder: '/projects/shop',
        tasks: [
          { name: 'clean', line: 'pnpm run clean', does: 'rm -rf dist' },
          { name: 'test', line: 'pnpm run test', does: 'vitest run' },
        ],
      },
      {
        folder: '/srv/site',
        tasks: [
          { name: 'start all', line: 'docker compose up -d' },
          { name: 'stop all', line: 'docker compose stop' },
          { name: 'restart web', line: 'docker compose restart web' },
        ],
      },
    ],
  },
  '/tmux-sessions': { complete: true, items: [tmuxOf(0, 'shop'), tmuxOf(1, 'site')] },
  '/file-search': {
    complete: true,
    source: 'spotlight',
    items: [found('Some words', true), found('words.txt', false), found('more words.pdf', false)],
  },
  '/programs': {
    version: '2026.1.1',
    builtAt: 1_767_225_600,
    items: [
      { name: 'tsyn', os: 'darwin', arch: 'arm64', sha256: checksum, sizeBytes: 24_000_000 },
      { name: 'tsyn', os: 'linux', arch: 'amd64', sha256: checksum, sizeBytes: 25_000_000 },
      { name: 'tsyn', os: 'windows', arch: 'amd64', sha256: checksum, sizeBytes: 26_000_000 },
    ],
    apps: [],
  },
  '/desktop-updates/{os}/{arch}/{bundle}': {
    version: '2026.1.1',
    url: 'https://example.com/update',
    signature: 'example',
  },
  '/install-commands': {
    unix: 'curl -fsSL http://192.0.2.1:7420/api/v1/install.sh | sh',
    windows: 'irm http://192.0.2.1:7420/api/v1/install.ps1 | iex',
  },
} satisfies Partial<EveryAnswer>;

export const answersOfOneDevice = {
  '/devices/old-laptop/packages': packagesOfOldLaptop,
};

import type { Job, JobRun, Problem, SecurityEvent } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, ids, listOf } from './basics.ts';

const jobOf = (number: number, name: string, more: Partial<Job>): Job => ({
  id: idOf(number),
  name,
  kind: 'reminder',
  schedule: '0 9 * * 1-5',
  timeZone: 'Europe/London',
  parameters: { message: 'Stretch your legs' },
  enabled: true,
  createdAt: at(-9_000),
  updatedAt: at(-9_000),
  nextRunAt: at(1_080),
  ...more,
});

const runOf = (index: number): JobRun => ({
  id: idOf(320 + index),
  status: index === 2 ? 'failed' : 'succeeded',
  trigger: index === 4 ? 'manual' : 'schedule',
  startedAt: at(-360 - index * 1_440),
  finishedAt: at(-359 - index * 1_440),
  ...(index === 2 ? { message: 'The page answered with 503.' } : {}),
});

const check = jobOf(8, 'The shop answers', {
  kind: 'health_check',
  schedule: '*/10 * * * *',
  healthy: true,
  lastRun: runOf(0),
  parameters: { url: 'https://example.com/health' },
});

const jobs = [
  jobOf(301, 'Stand up', { lastRun: runOf(0) }),
  check,
  jobOf(302, 'Read the news', {
    kind: 'agent_prompt',
    schedule: '0 7 * * *',
    lastRun: runOf(1),
    parameters: {
      agent: {
        provider: 'claude',
        nodeId: 'laptop',
        directory: '/projects/shop',
        text: 'Sum up what changed since yesterday.',
      },
    },
  }),
  jobOf(304, 'Restart the web server', {
    kind: 'command',
    schedule: '',
    nextRunAt: undefined,
    lastRun: { ...runOf(4), exitCode: 0, hasOutput: true, message: 'web started' },
    parameters: {
      command: {
        nodeId: 'laptop',
        folder: '~/shop',
        line: 'docker compose restart web',
        icon: 'restart',
        asksFirst: true,
      },
    },
  }),
  jobOf(305, 'Clean the build folders', {
    kind: 'command',
    schedule: '',
    nextRunAt: undefined,
    waitsForYes: true,
    parameters: { command: { nodeId: 'laptop', line: 'rm -r ~/builds/*', icon: 'clean' } },
  }),
  jobOf(303, 'Days without a fault', {
    kind: 'day_count',
    schedule: '0 8 * * *',
    enabled: false,
    parameters: { since: '2025-12-01' },
  }),
];

const problems: readonly Problem[] = [
  {
    kind: 'computer-disk',
    subject: 'server',
    title: 'The disk of server is nearly full',
    detail: '4 GB of 500 GB are free.',
    action: 'Delete what you no longer need.',
    deviceId: 'server',
    since: at(-400),
    muted: false,
    urgent: true,
  },
  {
    kind: 'restored',
    subject: 'hub',
    title: 'The hub was restored from the backup of 27 Dec 04:00',
    detail:
      'desktop may offer a shell and run coding agents. Agents may use phone for tests. Saved commands wait for a new yes, and commands that agents could always run and workers on other computers ask again.',
    action:
      'Something may be allowed again that you had taken back since then. Check these devices.',
    since: at(-20),
    muted: false,
    urgent: false,
    endsByHand: true,
  },
  {
    kind: 'folders-apart',
    subject: 'Pictures',
    title: 'Pictures is not the same everywhere',
    detail: 'desktop has not answered since yesterday.',
    action: 'Turn the computer on.',
    deviceId: 'desktop',
    since: at(-900),
    muted: false,
    urgent: false,
  },
];

const noticed = (index: number, more: Partial<SecurityEvent>): SecurityEvent => ({
  id: idOf(340 + index),
  kind: 'known-login',
  title: 'Login on server',
  detail: 'someone logged in from laptop.',
  deviceId: 'server',
  deviceName: 'server',
  otherDeviceId: 'laptop',
  otherName: 'laptop',
  count: 1,
  firstAt: at(-200 * (index + 1)),
  lastAt: at(-190 * (index + 1)),
  service: 'ssh',
  ...more,
});

const securityKinds = [
  ['new-device', 'A new device is in the tailnet', 'message'],
  ['unknown-login', 'A login from outside of the tailnet', 'message'],
  ['known-login', 'A login from a device of the tailnet', 'list'],
  ['failed-logins', 'Failed logins', 'list'],
  ['screen-watched', 'Somebody watches or controls a screen', 'message'],
] as const;

export const hubAnswers = {
  '/me': {
    deviceId: 'phone',
    deviceName: 'phone',
    displayName: 'Someone',
    hubId: idOf(300),
    login: 'someone@example.com',
  },
  '/settings': {
    alertsEnabled: true,
    wakeEnabled: true,
    clipboardShared: true,
    clipboardPictures: true,
    clipboardPicturesByThemselves: false,
    quietWhileInUse: true,
    ringsOnPhoneInUse: false,
    agentsGoOn: true,
    agentsReadNotifications: false,
    agentsSuggestMessages: true,
    computersApprove: false,
    removeDoneWorktrees: true,
    sumUpNotifications: false,
    agentAnswerMinutes: 10,
    agentHistoryDays: 90,
    morningAt: '07:00',
    timeZone: 'UTC',
    agentPolicies: { claude: 'auto', codex: 'ask' },
    agentPolicyExceptions: { laptop: 'ask' },
    updatedAt: at(-9_000),
  },
  '/hub/status': {
    version: '2026.1.1',
    text: 'tsynapse 2026.1.1',
    startedAt: at(-4_000),
    lastBackupAt: at(-600),
    computers: ['laptop', 'server', 'desktop'].map((name) => ({
      deviceId: name,
      name,
      version: '2026.1.1',
      linked: name !== 'desktop',
    })),
    devices: [
      {
        deviceId: 'phone',
        name: 'phone',
        online: true,
        appVersion: '2026.1.1',
        heardAt: at(-1),
        batteryAt: at(-3),
        notificationsAt: at(-2),
      },
    ],
    database: {
      sizeBytes: 480_000_000,
      connections: 6,
      mostConnections: 20,
      largestTables: [
        { name: 'agent_events', sizeBytes: 310_000_000 },
        { name: 'notifications', sizeBytes: 64_000_000 },
        { name: 'files', sizeBytes: 12_000_000 },
      ],
    },
    disk: { totalBytes: 500e9, freeBytes: 210e9 },
    push: [
      { name: 'Firebase', state: 'works', workedAt: at(-30) },
      { name: 'Bark', state: 'unknown' },
    ],
    storage: [
      { kind: 'files', sizeBytes: 4_000_000_000 },
      { kind: 'agents', sizeBytes: 380_000_000 },
      { kind: 'backups', sizeBytes: 260_000_000 },
      { kind: 'notifications', sizeBytes: 64_000_000 },
    ],
  },
  '/hub-proof': { device: 'server', publicKey: 'example', signature: 'example' },
  '/backup-state': {
    enabled: true,
    hour: 4,
    kept: 7,
    running: false,
    timeZone: 'UTC',
    nextAt: at(780),
    damagedFiles: 0,
    lostFiles: 0,
    last: { name: 'hub-2026-01-02.dump', createdAt: at(-660), sizeBytes: 38_000_000 },
    copies: {
      asked: true,
      late: false,
      keepers: [{ nodeId: 'laptop', name: 'laptop', connected: true, copiedAt: at(-640) }],
    },
  },
  '/problems': {
    items: problems,
    kinds: [
      { kind: 'computer-disk', label: 'The disk of a computer is full', muted: false },
      {
        kind: 'folders-apart',
        label: 'Computers with a synced folder do not reach each other',
        muted: false,
      },
      { kind: 'silent-phone', label: 'The app on a phone was stopped', muted: true },
    ],
  },
  '/jobs': { items: jobs },
  '/jobs/{jobId}': check,
  '/jobs/{jobId}/runs': { items: listOf(8, runOf) },
  '/jobs/{jobId}/runs/{runId}/output': { text: 'pulling web\nweb started', leftOut: 1_200 },
  '/security-events': {
    items: [
      noticed(0, {
        id: idOf(349),
        kind: 'screen-watched',
        title: 'Screen of phone',
        detail: 'With scrcpy from laptop.',
        deviceId: 'phone',
        deviceName: 'phone',
        service: 'scrcpy',
        firstAt: at(-12),
        lastAt: at(-12),
      }),
      noticed(0, {}),
      noticed(1, {
        kind: 'failed-logins',
        title: 'Failed logins on server',
        count: 14,
        detail: 'Somebody tried the user admin.',
        address: '192.0.2.77',
        otherDeviceId: undefined,
        otherName: undefined,
      }),
      noticed(2, {
        kind: 'new-device',
        title: 'tablet is new in the tailnet',
        service: undefined,
        deviceId: 'tablet',
        deviceName: 'tablet',
        detail: 'It runs Android.',
        otherDeviceId: undefined,
        otherName: undefined,
      }),
    ],
  },
  '/security-kinds': {
    items: securityKinds.map(([kind, label, choice]) => ({ kind, label, choice })),
  },
  '/security-watchers': {
    items: [
      { deviceId: 'laptop', logins: true, failedLogins: false, screens: true },
      { deviceId: 'server', logins: true, failedLogins: true, screens: false },
    ],
  },
  '/audit-entries': {
    items: listOf(3, (index) => ({
      id: idOf(350 + index),
      action: 'device.wake',
      title: 'Wake a device',
      target: 'desktop',
      deviceId: 'phone',
      actorLogin: 'someone@example.com',
      outcome: 'succeeded',
      at: at(-70 * (index + 1)),
    })),
  },
  '/tags': {
    items: [
      {
        id: idOf(360),
        name: 'Desk',
        createdAt: at(-9_000),
        lastTappedAt: at(-500),
        action: { kind: 'wake', deviceId: 'desktop' },
        targetName: 'desktop',
      },
      {
        id: idOf(361),
        name: 'Door',
        createdAt: at(-8_000),
        action: { kind: 'run-job', jobId: ids.job },
        targetName: 'The shop answers',
      },
      {
        id: idOf(362),
        name: 'Bed',
        createdAt: at(-7_000),
        action: { kind: 'start-rules' },
        targetName: 'its rules',
      },
    ],
  },
  '/licenses': { text: 'example-library\n\nMIT License\n\nPermission is hereby granted.\n' },
} satisfies Partial<EveryAnswer>;

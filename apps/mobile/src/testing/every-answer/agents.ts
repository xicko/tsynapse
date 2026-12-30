import type {
  AgentAccount,
  AgentApproval,
  AgentProject,
  AgentProvider,
  AgentSession,
  AgentTodo,
  ComputerLoad,
} from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, ids, listOf, words } from './basics.ts';
import { loops } from './loops.ts';
import { sessionOf, tokens } from './session-of.ts';

export const session = sessionOf(ids.session, 'Fix the checkout', {
  role: 'manager',
  worktree: {
    from: 'main',
    directory: '/projects/shop/.worktrees/fix-checkout',
    branch: 'fix/checkout',
  },
  opinions: 1,
  helpers: 1,
  artifacts: { count: 4, toReview: 2 },
  loops,
  tasks: {
    total: 3,
    done: 1,
    now: 'Write the test',
    items: [
      { state: 'done', text: 'Find the fault' },
      { state: 'working', text: 'Write the test' },
      { state: 'pending', text: 'Repair the cart' },
    ],
  },
});

const sessions = [
  session,
  sessionOf(ids.worker, 'Count the shelves', {
    role: 'worker',
    state: 'working',
    lastTool: 'Bash',
    updatedAt: at(-1),
  }),
  sessionOf(idOf(403), 'Which colour for the button?', {
    state: 'waiting',
    provider: 'codex',
    nodeId: 'server',
    projectId: idOf(401),
    directory: '/srv/site',
    role: 'manager',
    updatedAt: at(-4),
  }),
  sessionOf(idOf(404), 'Read the old notes', {
    state: 'failed',
    failure: 'The program ended.',
    projectId: idOf(402),
    directory: '/projects/notes',
    role: 'manager',
    updatedAt: at(-500),
  }),
];

const projectOf = (
  id: string,
  name: string,
  manager: AgentSession,
  more: Partial<AgentProject> = {},
): AgentProject => ({
  id,
  name,
  kind: 'repository',
  repository: `github.com/example/${name}`,
  manager,
  saying: words.repeat(2).trim(),
  computers: [
    {
      nodeId: manager.nodeId,
      agents: 1,
      atWork: 0,
      updatedAt: manager.updatedAt,
      folders: [manager.directory],
    },
  ],
  workers: { total: 2, atWork: 1 },
  others: { total: 0, atWork: 0 },
  updatedAt: manager.updatedAt,
  ...more,
});

const project = projectOf(ids.project, 'shop', session, {
  pinned: true,
  todos: 3,
  waiting: 1,
  workers: { total: 1, atWork: 1 },
});

export const projects = [
  project,
  ...sessions.slice(2).map((manager, index) =>
    projectOf(idOf(401 + index), index === 0 ? 'site' : 'notes', manager, {
      ...(index === 0 ? { waiting: 1 } : {}),
    }),
  ),
];

const approval: AgentApproval = {
  id: ids.approval,
  sessionId: ids.session,
  projectId: ids.project,
  role: 'manager',
  status: 'pending',
  kind: 'permission',
  tool: 'Bash',
  repeatable: true,
  summary: 'command: pnpm test',
  command: {
    line: 'pnpm test',
    place: 'shop',
    folder: '.',
    shared: true,
    policy: 'edit',
    days: 90,
  },
  createdAt: at(-3),
  expiresAt: at(57),
};

const question: AgentApproval = {
  id: idOf(411),
  sessionId: idOf(403),
  projectId: idOf(401),
  role: 'manager',
  status: 'pending',
  kind: 'question',
  tool: 'AskUserQuestion',
  summary: 'Which colour for the button?',
  createdAt: at(-4),
  expiresAt: at(56),
  questions: [
    {
      title: 'Colour',
      text: 'Which colour for the button?',
      multiple: false,
      choices: [
        { label: 'Green', description: 'As on the other pages.' },
        { label: 'Blue', description: 'It is easier to see.' },
      ],
    },
  ],
};

const todoOf = (index: number, kind: AgentTodo['kind'], text: string): AgentTodo => ({
  id: idOf(420 + index),
  kind,
  text,
  status: 'open',
  revision: 1,
  sequence: 20 + index,
  choices: kind === 'question' ? ['Yes', 'No'] : [],
  createdAt: at(-50 * (index + 1)),
  sessionId: ids.session,
  sessionTitle: session.title,
  role: 'manager',
  projectId: ids.project,
  projectName: 'shop',
});

const providerOf = (name: string, nodeId: string): AgentProvider => ({
  name,
  nodeId,
  version: '2.1.0',
  directories: ['/projects/shop', '/projects/site'],
  offers: [
    'settings',
    'room',
    'commands',
    'files',
    'queue',
    'auto',
    'fork',
    'fork_earlier',
    'rewind',
    'new_folder',
    'clone',
  ],
  plans: true,
  efforts: ['low', 'medium', 'high'],
  models: [
    { id: `${name}-example`, name: 'Example', efforts: ['low', 'medium', 'high'], cost: 2 },
    { id: `${name}-small`, name: 'Example Small', cost: 1 },
  ],
  limits: [{ name: '5 hours', used: 42, resetsAt: at(90) }],
});

const accountOf = (index: number, provider: string, nodeId: string): AgentAccount => ({
  id: `account-${index}`,
  provider,
  name: `someone${index}@example.com`,
  plan: 'max',
  limits: [
    { name: '5 hours', used: 42, resetsAt: at(90), windowMinutes: 300 },
    { name: '7 days', used: 81, resetsAt: at(2_000), windowMinutes: 10_080 },
  ],
  measuredAt: at(-2),
  places: [{ nodeId, provider, state: 'read', checkedAt: at(-2) }],
});

const loadOf = (nodeId: string, more: Partial<ComputerLoad> = {}): ComputerLoad => ({
  nodeId,
  measuredAt: at(0),
  seconds: 5,
  memory: { total: 16e9, agents: 3.4e9, others: 6e9 },
  processor: { count: 8, agents: 210, others: 90 },
  sessions: [
    {
      sessionId: ids.session,
      projectId: ids.project,
      memory: 2.1e9,
      processes: 6,
      processor: 140,
    },
    {
      sessionId: ids.worker,
      projectId: ids.project,
      memory: 1.3e9,
      processes: 4,
      processor: 70,
    },
  ],
  ...more,
});

export const agentAnswers = {
  '/agent-sessions': { items: sessions },
  '/agent-sessions/{sessionId}': session,
  '/agent-projects': { items: projects },
  '/agent-projects/{projectId}': project,
  '/agent-approvals': { items: [approval, question] },
  '/agent-approvals/{approvalId}': approval,
  '/agent-morning': {
    since: at(-480),
    finished: 2,
    failed: 1,
    waiting: 1,
    working: 1,
    items: sessions,
  },
  '/agent-todos': {
    items: [
      todoOf(0, 'question', 'May the old cart go?'),
      todoOf(1, 'try', 'Open the shop on the phone and buy one thing.'),
      todoOf(2, 'do', 'Renew the certificate of the shop.'),
    ],
  },
  '/agent-search': {
    items: sessions.slice(0, 3).map((found, index) => ({
      session: found,
      excerpt: {
        kind: 'message',
        sequence: 3 + index,
        match: 'words',
        before: 'Here are some ',
        after: ' that an agent wrote',
      },
    })),
  },
  '/agent-providers': {
    items: [
      providerOf('claude', 'laptop'),
      providerOf('codex', 'laptop'),
      providerOf('claude', 'server'),
    ],
    problems: [],
  },
  '/agent-accounts': {
    items: [accountOf(1, 'claude', 'laptop'), accountOf(2, 'codex', 'laptop')],
    without: [{ nodeId: 'server', provider: 'codex', state: 'logged_out', checkedAt: at(-2) }],
    problems: [],
  },
  '/agent-hand-overs': {
    items: [{ provider: 'claude', target: 'codex', enabled: true, approvalPolicy: 'ask' }],
  },
  '/agent-question-choices': {
    items: [
      { provider: 'claude', nodeId: 'laptop', reason: 'It has the most room.', chosen: true },
      { provider: 'codex', nodeId: 'laptop', reason: 'It is logged in.', left: 58 },
    ],
    obstacles: [],
  },
  '/agent-load': {
    items: [
      loadOf('laptop', {
        heavy: [
          {
            command: 'pnpm build',
            sessionId: ids.worker,
            state: 'running',
            since: at(-2),
          },
        ],
        limit: { approximate: false, automatic: true, inUse: true, percent: 60 },
      }),
      loadOf('server', { sessions: [] }),
    ],
    problems: [],
  },
  '/agent-load-limits': {
    items: [
      { nodeId: 'laptop', percent: 60, changedAt: at(-900) },
      { nodeId: 'server', percent: 80, changedAt: at(-900) },
    ],
  },
  '/agent-clones': {
    items: [
      {
        projectId: idOf(401),
        nodeId: 'laptop',
        directory: '/projects/site',
        state: 'failed',
        problem: 'Git on this computer has no login for github.com',
        changedAt: at(-3),
      },
    ],
  },
  '/agent-token-use': {
    items: projects.map(({ id }) => ({
      projectId: id,
      today: tokens,
      uncounted: [],
      week: { ...tokens, output: 64_000 },
      weekBegan: at(-5_000),
    })),
  },
  '/agent-skills': {
    complete: true,
    room: 12_000,
    items: listOf(5, (index) => ({
      id: `skill-${index}`,
      name: `example-skill-${index}`,
      about: words.trim(),
      enabled: index !== 3,
      hooks: false,
      scripts: index === 1,
      sizeBytes: 9_000 + index * 700,
      tokens: 120 + index * 15,
    })),
  },
  '/agent-mcp-servers': {
    complete: true,
    items: [
      {
        name: 'browser',
        title: 'Browser',
        version: '1.4.0',
        enabled: true,
        fixed: false,
        state: 'ready',
        tools: listOf(3, (index) => ({
          name: `example_tool_${index}`,
          title: `Example tool ${index}`,
          about: words.trim(),
          readOnly: index === 0,
          destructive: index === 2,
        })),
        moreTools: 0,
      },
      {
        name: 'notes',
        enabled: true,
        fixed: false,
        state: 'failed',
        reason: 'no_program',
        tools: [],
        moreTools: 0,
      },
      {
        name: 'tickets',
        enabled: true,
        fixed: false,
        state: 'login',
        host: 'mcp.example.com',
        tools: [],
        moreTools: 0,
      },
      { name: 'videos', enabled: false, fixed: false, state: 'off', tools: [], moreTools: 0 },
    ],
  },
  '/agent-notes': {
    complete: true,
    items: listOf(7, (index) => ({
      name: `note-${index}.md`,
      title: `What was learned ${index}`,
      about: words.trim(),
      changedAt: at(-60 * index),
    })),
  },
  '/agent-notes/{name}': { text: words.trim(), version: 'one' },
  '/agent-instructions': {
    items: [
      {
        name: 'CLAUDE.md',
        personal: false,
        path: '/projects/shop/CLAUDE.md',
        text: `# How we work\n\n- ${words.trim()}\n- Run \`pnpm test\` before a commit.\n`,
        version: 'one',
      },
      { name: 'AGENTS.md', personal: false, path: '/projects/shop/AGENTS.md', text: '' },
      {
        name: 'CLAUDE.md',
        personal: true,
        path: '/home/me/.claude/CLAUDE.md',
        text: words.trim(),
        version: 'two',
      },
      {
        name: 'AGENTS.md',
        personal: true,
        path: '/home/me/.codex/AGENTS.md',
        text: '',
        obstacle: 'large',
      },
    ],
  },
  '/agent-folders': {
    complete: true,
    items: [
      { path: '/projects/shop', usedAt: at(-12), changedAt: at(-12) },
      { path: '/projects/site', usedAt: at(-300), changedAt: at(-200) },
      { path: '/projects/notes', changedAt: at(-900) },
    ],
  },
  '/agent-new-folders': {
    items: [{ nodeId: 'laptop', directory: '/projects/garden', madeAt: at(-30) }],
  },
  '/unfinished-code': {
    complete: true,
    moreBranches: 4,
    unread: ['/projects/archive'],
    items: [
      {
        repository: '/projects/shop',
        folder: '/projects/.worktrees/checkout',
        branch: 'agent-checkout-01a2b3c4',
        hasRemote: true,
        wasPushed: false,
        files: 12,
        commits: 3,
        changedAt: at(-7_200),
        sessionId: ids.session,
      },
      {
        repository: '/projects/shop',
        branch: 'fix/totals-of-an-order-with-more-than-one-currency',
        hasRemote: true,
        wasPushed: true,
        commits: 1,
        changedAt: at(-40_000),
      },
      {
        repository: '/projects/shop',
        folder: '/projects/.worktrees/stock',
        branch: 'agent-stock-05f6a7b8',
        hasRemote: true,
        wasPushed: false,
        files: 2,
        commits: 0,
        changedAt: at(-50_000),
        pushedAs: 'unfinished/agent-stock-05f6a7b8-9c0d1e2f',
        leftOut: 1,
      },
      {
        repository: '/projects/notes',
        folder: '/projects/notes',
        branch: 'main',
        hasRemote: false,
        wasPushed: false,
        files: 0,
        changedAt: at(-90_000),
      },
      {
        repository: '/projects/site',
        folder: '/projects/site',
        branch: 'main',
        hasRemote: true,
        wasPushed: false,
        changedAt: at(-100_000),
      },
    ],
  },
  '/agent-branches': {
    items: [
      { name: 'main', current: true, changedAt: at(-30) },
      { name: 'fix/checkout', current: false, changedAt: at(-90) },
    ],
  },
  '/agent-commands': {
    items: [
      { name: 'review', insert: '/review ', about: 'Read the change again' },
      { name: 'compact', insert: '/compact ', about: 'Make space', hint: 'what to keep' },
    ],
  },
  '/agent-files': {
    complete: true,
    items: ['src/cart.ts', 'src/checkout.ts', 'README.md'].map((path) => ({
      path,
      insert: `@${path} `,
    })),
  },
} satisfies Partial<EveryAnswer>;

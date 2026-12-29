import type {
  AgentAccountList,
  AgentApproval,
  AgentEvent,
  AgentFolderChanges,
  AgentHandOverRule,
  AgentHelper,
  AgentLoadList,
  AgentProject,
  AgentProviderList,
  AgentSession,
  DecideApprovalInputBody,
  Node,
  SessionNumbers,
} from '@tsynapse/api';
import { act } from '@testing-library/react-native';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { useLookedAtStore } from '../approvals/looked-at-store';
import { savedComments, useCommentStore } from '../changes/comment-store';
import { savedLooks, useLastLookStore } from '../changes/last-look-store';
import { savedSeen, useSeenStore } from '../overview/seen-store';
import { savedWhen, useWhenStore } from '../queue/when-store';
import { savedAnswerers, useAnswererStore } from '../questions/answerer-store';
import { useAskBoxStore } from '../questions/ask-box-store';
import { savedStarts, useLastStartStore } from '../start/last-start-store';
import { useUnfoldedStore } from '../text/unfolded-store';
import { useLiveStore } from '../voice/live-store';
import { savedRecordings, useRecordingStore } from '../voice/recording-store';

type Query = FakeRequest['query'];

export const noChanges: AgentFolderChanges = {
  files: [],
  unlisted: 0,
  added: 0,
  removed: 0,
  nested: [],
};

const usualRules: readonly AgentHandOverRule[] = [
  { provider: 'claude', target: 'codex', enabled: false },
  { provider: 'codex', target: 'claude', enabled: false },
];

const noAccounts: AgentAccountList = { items: [], without: [], problems: [] };
const noLoad: AgentLoadList = { items: [], problems: [] };

const atWork: readonly (string | undefined)[] = ['starting', 'working', 'waiting'];

const start = Date.parse('2026-01-02T03:04:05Z');

export function idOf(number: number): string {
  return `0197a000-0000-7000-8000-${String(number).padStart(12, '0')}`;
}

export function computer(id: string, fields: Partial<Node> = {}): Node {
  return {
    id,
    name: `${id}.example.ts.net`,
    displayName: id,
    os: 'linux',
    arch: 'amd64',
    version: '0.1.0',
    capabilities: ['agent'],
    withheldCapabilities: [],
    connected: true,
    connectedAt: '2026-01-02T03:04:05Z',
    ...fields,
  };
}

function pageOf<Item>(items: readonly Item[], { limit = '30', cursor = '0' }: Query) {
  const from = Number(cursor);
  const to = from + Number(limit);
  return { items: items.slice(from, to), ...(to < items.length ? { nextCursor: String(to) } : {}) };
}

export function installFakeAgents() {
  const hub = installFakeHub();
  let count = 0;
  const known = {
    rules: [...usualRules],
    nodes: [] as Node[],
    providers: { items: [], problems: [] } as AgentProviderList,
    sessions: [] as AgentSession[],
    approvals: [] as AgentApproval[],
    events: new Map<string, AgentEvent[]>(),
    helpers: new Map<string, AgentHelper[]>(),
    projects: undefined as AgentProject[] | undefined,
  };

  const sessionIn = ({ path }: FakeRequest) => {
    const session = known.sessions.find(({ id }) => id === path.split('/')[2]);
    if (!session) throw new Error(`No session for ${path}`);
    return session;
  };
  const approvalIn = ({ path }: FakeRequest) => {
    const approval = known.approvals.find(({ id }) => id === path.split('/')[2]);
    if (!approval) throw new Error(`No approval for ${path}`);
    return approval;
  };

  const projectIn = ({ path }: FakeRequest) => {
    const project = known.projects?.find(({ id }) => id === path.split('/')[2]);
    if (!project) throw new Error(`No project for ${path}`);
    const manager = known.sessions.find(({ id }) => id === project.manager?.id);
    return { ...project, ...(manager ? { manager } : {}) };
  };

  const helpersIn = (request: FakeRequest) => known.helpers.get(sessionIn(request).id) ?? [];
  const helperIn = (request: FakeRequest) => {
    const helper = helpersIn(request).find(({ id }) => id === request.path.split('/')[4]);
    if (!helper) throw new Error(`No helper for ${request.path}`);
    return helper;
  };
  const eventsAfter = (id: string, { after = '0', limit = '200' }: Query) => ({
    items: (known.events.get(id) ?? [])
      .filter(({ sequence }) => sequence > Number(after))
      .slice(0, Number(limit)),
  });

  const agents = {
    hub,
    known,

    session(fields: Partial<AgentSession> = {}): AgentSession {
      count += 1;
      const session: AgentSession = {
        id: idOf(count),
        nodeId: 'desk',
        provider: 'claude',
        directory: '/home/me/projects/shop',
        title: 'claude in shop',
        prompt: 'Fix the checkout test',
        approvalPolicy: 'ask',
        state: 'working',
        lastSequence: 0,
        createdBy: 'phone',
        createdAt: new Date(start + count * 1_000).toISOString(),
        updatedAt: new Date(start + count * 1_000).toISOString(),
        ...fields,
      };
      known.sessions.unshift(session);
      known.events.set(session.id, []);
      return session;
    },

    project(
      manager: AgentSession | undefined,
      others: readonly AgentSession[] = [],
      fields: Partial<AgentProject> = {},
    ): AgentProject {
      count += 1;
      const id = idOf(count);
      const sessions = manager ? [manager, ...others] : others;
      const role = ({ id: sessionId, role: given }: AgentSession) =>
        sessionId === manager?.id ? 'manager' : given;
      for (const session of sessions) {
        const known = role(session);
        agents.change(session, { projectId: id, ...(known ? { role: known } : {}) });
      }
      const isAtWork = ({ state }: AgentSession) => state === 'working' || state === 'waiting';
      const countOf = (counted: readonly AgentSession[]) => ({
        total: counted.length,
        atWork: counted.filter(isAtWork).length,
      });
      const project: AgentProject = {
        id,
        kind: 'repository',
        name: 'shop',
        ...(manager ? { manager: { ...manager, projectId: id, role: 'manager' } } : {}),
        workers: countOf(others.filter((session) => session.role === 'worker')),
        others: countOf(others.filter((session) => session.role !== 'worker')),
        computers: [...new Set(sessions.map(({ nodeId }) => nodeId))].map((nodeId) => {
          const there = sessions.filter((session) => session.nodeId === nodeId);
          return {
            nodeId,
            folders: [...new Set(there.map(({ directory }) => directory))],
            agents: there.length,
            atWork: there.filter(isAtWork).length,
            updatedAt: new Date(start).toISOString(),
          };
        }),
        updatedAt: new Date(start + count * 1_000).toISOString(),
        ...fields,
      };
      known.projects = [project, ...(known.projects ?? [])];
      hub.answer('get', '/agent-projects', ({ query }) =>
        pageOf(
          (known.projects ?? []).filter(
            ({ hidden = false }) => hidden === (query['hidden'] === 'true'),
          ),
          query,
        ),
      );
      hub.answer('get', '/agent-projects/{projectId}', projectIn);
      return project;
    },

    approval(session: AgentSession, fields: Partial<AgentApproval> = {}): AgentApproval {
      count += 1;
      const approval: AgentApproval = {
        id: idOf(count),
        sessionId: session.id,
        tool: 'Bash',
        summary: 'command: pnpm test',
        status: 'pending',
        createdAt: new Date().toISOString(),
        expiresAt: new Date(Date.now() + 600_000).toISOString(),
        ...fields,
      };
      known.approvals.unshift(approval);
      return approval;
    },

    write(session: AgentSession, ...added: readonly Partial<AgentEvent>[]) {
      const events = known.events.get(session.id) ?? [];
      for (const event of added) {
        const sequence = events.length + 1;
        events.push({
          sequence,
          kind: 'message',
          text: `event ${sequence}`,
          at: new Date(start + sequence * 1_000).toISOString(),
          ...event,
        });
      }
      agents.change(session, { lastSequence: events.length, updatedAt: new Date().toISOString() });
    },

    helper(session: AgentSession, fields: Partial<AgentHelper> = {}): AgentHelper {
      count += 1;
      const helpers = known.helpers.get(session.id) ?? [];
      const helper: AgentHelper = {
        id: idOf(count),
        state: 'working',
        steps: 0,
        lastSequence: 0,
        revision: Math.max(0, ...helpers.map(({ revision }) => revision)) + 1,
        startedAt: new Date().toISOString(),
        ...fields,
      };
      known.helpers.set(session.id, [...helpers.filter(({ id }) => id !== helper.id), helper]);
      if (!known.events.has(helper.id)) known.events.set(helper.id, []);
      return helper;
    },

    startHelper(session: AgentSession, fields: Partial<AgentHelper> = {}): AgentHelper {
      const helper = agents.helper(session, fields);
      const { id: helperId, description: about = '' } = helper;
      agents.write(session, { kind: 'tool', tool: 'Agent', action: 'task', about, helperId });
      return helper;
    },

    helperDoes(session: AgentSession, helper: AgentHelper, ...added: Partial<AgentEvent>[]) {
      const events = known.events.get(helper.id) ?? [];
      for (const event of added) {
        const sequence = (events.at(-1)?.sequence ?? helper.removedThrough ?? 0) + 1;
        events.push({ sequence, kind: 'message', at: new Date().toISOString(), ...event });
      }
      const current = known.helpers.get(session.id)?.find(({ id }) => id === helper.id) ?? helper;
      const steps = events.filter(({ kind }) => kind === 'tool').length;
      const newest = events.findLast(({ kind }) => kind === 'tool');
      return agents.changeHelper(session, current, {
        lastSequence: events.at(-1)?.sequence ?? 0,
        steps,
        ...(newest
          ? { newest: { action: newest.action, tool: newest.tool, about: newest.about } }
          : {}),
      });
    },

    changeHelper(session: AgentSession, helper: AgentHelper, fields: Partial<AgentHelper>) {
      const { revision: _, ...rest } = { ...helper, ...fields };
      return agents.helper(session, rest);
    },

    announceHelpers(session: AgentSession) {
      const revision = known.helpers.get(session.id)?.at(-1)?.revision ?? 0;
      hub.publish({ type: 'agent.helper.updated', data: { sessionId: session.id, revision } });
    },

    writeMany(session: AgentSession, added: number) {
      agents.write(session, ...Array.from({ length: added }, () => ({})));
    },

    change(session: AgentSession, fields: Partial<AgentSession>) {
      known.sessions = known.sessions.map((other) =>
        other.id === session.id ? { ...other, ...fields } : other,
      );
    },

    settle(approval: AgentApproval, fields: Partial<AgentApproval>) {
      known.approvals = known.approvals.map((other) =>
        other.id === approval.id ? { ...other, ...fields } : other,
      );
    },

    announce({ id: sessionId }: AgentSession, numbers?: SessionNumbers) {
      const data = { sessionId, ...(numbers ? { numbers } : {}) };
      hub.publish({ type: 'agent.session.updated', data });
    },

    announceEvents(session: AgentSession) {
      const sequence = known.events.get(session.id)?.length ?? 0;
      hub.publish({ type: 'agent.event.created', data: { sessionId: session.id, sequence } });
    },

    announceApproval({ id, sessionId }: AgentApproval) {
      hub.publish({ type: 'agent.approval.updated', data: { approvalId: id, sessionId } });
    },

    open: (initialUrl: string) => openApp(hub, initialUrl),

    wait: (duration: number) => act(() => jest.advanceTimersByTimeAsync(duration)),
  };

  beforeEach(() => {
    count = 0;
    Object.assign(known, {
      rules: [...usualRules],
      nodes: [computer('desk'), computer('laptop')],
      providers: {
        items: [
          { nodeId: 'desk', name: 'claude', version: '2.1.0', directories: ['/home/me/projects'] },
          { nodeId: 'laptop', name: 'codex', version: '0.99.1', directories: ['/code', '/sites'] },
        ],
        problems: [],
      },
      sessions: [],
      approvals: [],
      events: new Map(),
      helpers: new Map(),
      projects: undefined,
    });
    useSeenStore.setState({ byHub: savedSeen() });
    useLastStartStore.setState({ byHub: savedStarts() });
    useAnswererStore.setState({ byHub: savedAnswerers() });
    useAskBoxStore.setState({ open: false });
    useLookedAtStore.setState(useLookedAtStore.getInitialState(), true);
    useCommentStore.setState({ bySession: savedComments() });
    useLastLookStore.setState({ looks: savedLooks() });
    useWhenStore.setState({ wanted: savedWhen() });
    useUnfoldedStore.setState(useUnfoldedStore.getInitialState(), true);
    useRecordingStore.setState({ byDraft: savedRecordings(), doing: {}, seconds: {}, notes: {} });
    useLiveStore.setState(useLiveStore.getInitialState(), true);

    hub.answer('get', '/settings', {
      alertsEnabled: true,
      wakeEnabled: true,
      updatedAt: '2026-01-02T03:04:05Z',
    });
    hub.answer('get', '/devices', { items: [] });
    hub.answer('get', '/jobs', { items: [] });
    hub.answer('get', '/agent-accounts', noAccounts);
    hub.answer('post', '/agent-account-checks', noAccounts);
    hub.answer('get', '/agent-load', noLoad);
    hub.answer('get', '/agent-load-limits', { items: [] });
    hub.answer('get', '/agent-token-use', { items: [] });
    hub.answer('get', '/agent-todos', { items: [] });
    hub.answer('get', '/agent-artifacts', { items: [] });
    hub.answer('get', '/agent-hand-overs', () => ({ items: known.rules }));
    hub.answer('get', '/tmux-sessions', { complete: true, items: [] });
    hub.answer('get', '/test-phones', { items: [] });
    hub.answer('get', '/nodes', () => ({ items: known.nodes }));
    hub.answer('get', '/agent-providers', () => known.providers);
    hub.answer('get', '/agent-conversations', { items: [], complete: true, elsewhere: 0 });
    hub.answer('get', '/agent-question-choices', { items: [], obstacles: [] });
    hub.answer('get', '/agent-templates', { items: [] });
    hub.answer('get', '/agent-folders', { items: [], complete: false });
    hub.answer('get', '/agent-branches', { obstacle: 'no_repository', items: [] });
    hub.answer('get', '/agent-sessions', ({ query }) => {
      const states = query['state'] === 'at_work' ? atWork : [query['state']];
      const sessions = known.sessions.filter(
        ({ state, archived, projectId, begunBy, question = false }) =>
          begunBy !== 'opinion' &&
          (!query['state'] || states.includes(state)) &&
          (!query['projectId'] || projectId === query['projectId']) &&
          (!query['question'] || String(question) === query['question']) &&
          (archived === undefined || archived === (query['archived'] === 'true')),
      );
      if (query['order'] === 'updated') {
        sessions.sort((left, right) => Date.parse(right.updatedAt) - Date.parse(left.updatedAt));
      }
      return pageOf(sessions, query);
    });
    hub.fail('get', '/agent-projects', 404, { detail: 'nothing is here' });
    hub.answer('get', '/agent-sessions/{sessionId}', sessionIn);
    hub.answer('get', '/agent-sessions/{sessionId}/messages', { items: [] });
    hub.answer('get', '/agent-sessions/{sessionId}/changes', noChanges);
    hub.answer('get', '/agent-sessions/{sessionId}/turns', { items: [] });
    hub.answer('get', '/agent-sessions/{sessionId}/sites', { items: [] });
    hub.answer('get', '/agent-sessions/{sessionId}/events', (request) =>
      eventsAfter(sessionIn(request).id, request.query),
    );
    hub.answer('get', '/agent-sessions/{sessionId}/helpers', (request) => {
      const { after = '0', limit = '200' } = request.query;
      const changed = helpersIn(request).filter(({ revision }) => revision > Number(after));
      changed.sort((left, right) => left.revision - right.revision);
      return { items: changed.slice(0, Number(limit)).map(({ task: _, ...helper }) => helper) };
    });
    hub.answer('get', '/agent-sessions/{sessionId}/helpers/{helperId}', helperIn);
    hub.answer('get', '/agent-sessions/{sessionId}/helpers/{helperId}/events', (request) =>
      eventsAfter(helperIn(request).id, request.query),
    );
    hub.answer('get', '/agent-approvals', ({ query }) =>
      pageOf(
        known.approvals.filter(({ status }) => !query['status'] || status === query['status']),
        query,
      ),
    );
    hub.answer('get', '/agent-approvals/{approvalId}', approvalIn);
    hub.answer('delete', '/agent-approvals/{approvalId}/decision', (request) => {
      agents.settle(approvalIn(request), { keptAnswer: undefined });
      return approvalIn(request);
    });
    hub.answer('post', '/agent-approvals/{approvalId}/decision', (request) => {
      const { keep, ...given } = request.body as DecideApprovalInputBody;
      const { decision, reason, forSession, always, answers } = given;
      const approval = approvalIn(request);
      if (keep) {
        const givenAt = new Date().toISOString();
        agents.settle(approval, { keptAnswer: { ...given, givenBy: 'phone', givenAt } });
        return approvalIn(request);
      }
      agents.settle(approval, {
        status: decision === 'allow' ? 'allowed' : 'denied',
        decidedBy: 'phone',
        decidedAt: new Date().toISOString(),
        ...(reason ? { reason } : {}),
        ...(forSession ? { forSession } : {}),
        ...(always ? { ruleId: idOf(900) } : {}),
        ...(answers ? { answers } : {}),
      });
      return approvalIn(request);
    });
  });

  return agents;
}

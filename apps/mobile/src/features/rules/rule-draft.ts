import { t } from '@lingui/core/macro';
import type { Action, CreateRuleInputBody, Rule, RuleTrigger } from '@tsynapse/api';

import { asName, sentenceOf, type ActionKind, type TriggerKind } from './rule-words';

export const mostActions = 3;
export const mostPerHour = 60;
const usualPerHour = 6;

export type RuleApp = { readonly id: string; readonly name: string };

export type RuleDraft = {
  readonly name: string;
  readonly trigger: TriggerKind;
  readonly deviceId: string | undefined;
  readonly words: string;
  readonly app: RuleApp | undefined;
  readonly onlyApp: boolean;
  readonly problem: string | undefined;
  readonly endedJob: string | undefined;
  readonly tag: string | undefined;
  readonly does: readonly ActionKind[];
  readonly computers: readonly string[];
  readonly jobs: readonly string[];
  readonly phones: readonly string[];
  readonly page: string;
  readonly screens: readonly string[];
  readonly task: string;
  readonly agentOn: string | undefined;
  readonly text: string;
  readonly perHour: number | undefined;
};

export const ruleFields = [
  'name',
  'trigger.deviceId',
  'trigger.words',
  'trigger.problem',
  'trigger.jobId',
  'trigger.tagId',
  'actions',
  'computers',
  'jobs',
  'phones',
  'page',
  'screens',
  'task',
  'text',
  'mostPerHour',
] as const;

export type RuleField = (typeof ruleFields)[number];
export type RuleProblems = Partial<Record<RuleField, string>>;

type RuleBody = Required<Pick<CreateRuleInputBody, 'name' | 'trigger' | 'actions' | 'mostPerHour'>>;
type Checked = { readonly body: RuleBody } | { readonly problems: RuleProblems };

export function newDraft(start: Partial<RuleDraft> = {}): RuleDraft {
  return {
    name: '',
    trigger: 'home',
    deviceId: undefined,
    words: '',
    app: undefined,
    onlyApp: start.app !== undefined,
    problem: undefined,
    endedJob: undefined,
    tag: undefined,
    does: [],
    computers: [],
    jobs: [],
    phones: [],
    page: '',
    screens: [],
    task: '',
    agentOn: undefined,
    text: '',
    perHour: usualPerHour,
    ...start,
  };
}

const present = (ids: readonly (string | undefined)[]) => ids.filter((id) => id !== undefined);
const devicesFor = (actions: Rule['actions'], wanted: ActionKind) =>
  present(actions.filter(({ kind }) => kind === wanted).map(({ deviceId }) => deviceId));

const textsOf = (actions: Rule['actions']) => present(actions.map(({ text }) => text)).join('\n');

export function draftOf(rule: Rule): RuleDraft {
  const { name, trigger, triggerName, mostPerHour: perHour } = rule;
  const { appId } = trigger;
  const isStarterGone = triggerName === undefined && trigger.kind !== 'agent-done';
  const actions = rule.actions.filter(({ targetName }) => targetName !== undefined);
  return {
    name: name === asName(sentenceOf(rule)) ? '' : name,
    trigger: trigger.kind,
    deviceId: isStarterGone ? undefined : trigger.deviceId,
    words: trigger.words ?? '',
    app: appId ? { id: appId, name: triggerName ?? appId } : undefined,
    onlyApp: appId !== undefined,
    problem: trigger.problem,
    endedJob: isStarterGone ? undefined : trigger.jobId,
    tag: isStarterGone ? undefined : trigger.tagId,
    does: [...new Set(rule.actions.map(({ kind }) => kind))].filter(
      (kind) => kind !== 'start-rules',
    ),
    computers: devicesFor(actions, 'wake'),
    phones: devicesFor(actions, 'ring'),
    page: rule.actions.find(({ url }) => url)?.url ?? '',
    screens: devicesFor(actions, 'send-page'),
    jobs: present(actions.map(({ jobId }) => jobId)),
    task: rule.actions.find(({ kind }) => kind === 'start-agent')?.task ?? '',
    agentOn: devicesFor(actions, 'start-agent')[0],
    text: textsOf(actions),
    perHour,
  };
}

export const chosenApp = ({ app, onlyApp }: Pick<RuleDraft, 'app' | 'onlyApp'>) =>
  onlyApp ? app : undefined;

function messageTrigger(draft: RuleDraft): RuleTrigger | undefined {
  const words = draft.words.trim();
  const app = chosenApp(draft);
  if (!words && !app) return undefined;
  return { kind: 'message', ...(words ? { words } : {}), ...(app ? { appId: app.id } : {}) };
}

function triggerOf(draft: RuleDraft): RuleTrigger | undefined {
  const { trigger: kind, deviceId, problem, endedJob: jobId, tag: tagId } = draft;
  switch (kind) {
    case 'message':
      return messageTrigger(draft);
    case 'problem':
      return { kind, ...(problem ? { problem } : {}) };
    case 'agent-done':
      return { kind, ...(deviceId ? { deviceId } : {}) };
    case 'job-done':
    case 'job-failed':
      return jobId ? { kind, jobId } : undefined;
    case 'tag':
      return tagId ? { kind, tagId } : undefined;
    case 'home':
    case 'away':
    case 'device-on':
    case 'device-off':
      return deviceId ? { kind, deviceId } : undefined;
  }
}

export const aboutAgents = (does: readonly ActionKind[]) =>
  does.filter((kind) => kind === 'pause-agents' || kind === 'resume-agents');

const isPage = (address: string) => /^https?:\/\/[^\s/]/i.test(address);

export function actionsOf(draft: RuleDraft): Action[] {
  const { does, computers, jobs, phones, screens, agentOn, text } = draft;
  const url = draft.page.trim();
  const task = draft.task.trim();
  return [
    ...(does.includes('wake')
      ? computers.map((deviceId): Action => ({ kind: 'wake', deviceId }))
      : []),
    ...(does.includes('run-job') ? jobs.map((jobId): Action => ({ kind: 'run-job', jobId })) : []),
    ...aboutAgents(does).map((kind): Action => ({ kind })),
    ...(does.includes('ring')
      ? phones.map((deviceId): Action => ({ kind: 'ring', deviceId }))
      : []),
    ...(does.includes('send-page')
      ? screens.map((deviceId): Action => ({ kind: 'send-page', deviceId, url }))
      : []),
    ...(does.includes('start-agent') && task
      ? [{ kind: 'start-agent', task, ...(agentOn ? { deviceId: agentOn } : {}) } as const]
      : []),
    ...(does.includes('message') && text.trim()
      ? [{ kind: 'message', text: text.trim() } as const]
      : []),
  ];
}

const isAllowed = (perHour: number | undefined): perHour is number =>
  perHour !== undefined && Number.isInteger(perHour) && perHour >= 1 && perHour <= mostPerHour;

const noDevice: RuleProblems = { 'trigger.deviceId': t`Choose a device.` };
const noJob: RuleProblems = { 'trigger.jobId': t`Choose a job.` };
const missingIn: Partial<Record<TriggerKind, RuleProblems>> = {
  message: { 'trigger.words': t`Enter a word.` },
  'job-done': noJob,
  'job-failed': noJob,
  tag: { 'trigger.tagId': t`Choose a tag.` },
};

export function checkDraft(draft: RuleDraft, unnamed: string): Checked {
  const { name, does, computers, jobs, phones, page, screens, task, text, perHour } = draft;
  const trigger = triggerOf(draft);
  const actions = actionsOf(draft);
  const problems: RuleProblems = {
    ...(trigger ? {} : (missingIn[draft.trigger] ?? noDevice)),
    ...(does.length === 0 ? { actions: t`Choose what it does.` } : {}),
    ...(does.includes('wake') && computers.length === 0
      ? { computers: t`Choose a computer.` }
      : {}),
    ...(does.includes('run-job') && jobs.length === 0 ? { jobs: t`Choose a job.` } : {}),
    ...(does.includes('ring') && phones.length === 0 ? { phones: t`Choose a phone.` } : {}),
    ...(does.includes('send-page') && !isPage(page.trim())
      ? { page: t`Enter an address that begins with https://.` }
      : {}),
    ...(does.includes('send-page') && screens.length === 0
      ? { screens: t`Choose a computer.` }
      : {}),
    ...(does.includes('start-agent') && !task.trim() ? { task: t`Enter what it should do.` } : {}),
    ...(does.includes('message') && !text.trim() ? { text: t`Enter a message.` } : {}),
    ...(aboutAgents(does).length > 1
      ? { actions: t`Pause the agents or let them continue, not both.` }
      : {}),
    ...(actions.length > mostActions ? { actions: t`At most ${mostActions} things at once.` } : {}),
    ...(isAllowed(perHour) ? {} : { mostPerHour: t`Enter a number from 1 to ${mostPerHour}.` }),
  };
  if (!trigger || !isAllowed(perHour) || Object.keys(problems).length > 0) return { problems };
  return {
    body: {
      name: name.trim() || unnamed,
      trigger,
      actions,
      mostPerHour: perHour,
    },
  };
}

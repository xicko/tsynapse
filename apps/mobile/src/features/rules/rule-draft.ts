import type { Action, CreateRuleInputBody, Rule } from '@tsynapse/api';

import { asName, sentenceOf, type ActionKind, type TriggerKind } from './rule-words';

export const mostActions = 3;
export const mostPerHour = 60;
const usualPerHour = 6;

export type RuleDraft = {
  readonly name: string;
  readonly trigger: TriggerKind;
  readonly deviceId: string | undefined;
  readonly does: readonly ActionKind[];
  readonly computers: readonly string[];
  readonly jobs: readonly string[];
  readonly text: string;
  readonly perHour: number | undefined;
};

export const ruleFields = [
  'name',
  'trigger.deviceId',
  'actions',
  'computers',
  'jobs',
  'text',
  'mostPerHour',
] as const;

export type RuleField = (typeof ruleFields)[number];
export type RuleProblems = Partial<Record<RuleField, string>>;

type RuleBody = Required<Pick<CreateRuleInputBody, 'name' | 'trigger' | 'actions' | 'mostPerHour'>>;
type Checked = { readonly body: RuleBody } | { readonly problems: RuleProblems };

export function newDraft(): RuleDraft {
  return {
    name: '',
    trigger: 'home',
    deviceId: undefined,
    does: [],
    computers: [],
    jobs: [],
    text: '',
    perHour: usualPerHour,
  };
}

const present = (ids: readonly (string | undefined)[]) => ids.filter((id) => id !== undefined);

export function draftOf(rule: Rule): RuleDraft {
  const { name, trigger, actions, mostPerHour: perHour } = rule;
  return {
    name: name === asName(sentenceOf(rule)) ? '' : name,
    trigger: trigger.kind,
    deviceId: trigger.deviceId,
    does: [...new Set(actions.map(({ kind }) => kind))],
    computers: present(actions.map(({ deviceId }) => deviceId)),
    jobs: present(actions.map(({ jobId }) => jobId)),
    text: present(actions.map(({ text }) => text)).join('\n'),
    perHour,
  };
}

export function actionsOf({ does, computers, jobs, text }: RuleDraft): Action[] {
  return [
    ...(does.includes('wake')
      ? computers.map((deviceId): Action => ({ kind: 'wake', deviceId }))
      : []),
    ...(does.includes('run-job') ? jobs.map((jobId): Action => ({ kind: 'run-job', jobId })) : []),
    ...(does.includes('message') && text.trim()
      ? [{ kind: 'message', text: text.trim() } as const]
      : []),
  ];
}

const isAllowed = (perHour: number | undefined): perHour is number =>
  perHour !== undefined && Number.isInteger(perHour) && perHour >= 1 && perHour <= mostPerHour;

export function checkDraft(draft: RuleDraft, unnamed: string): Checked {
  const { name, trigger, deviceId, does, computers, jobs, text, perHour } = draft;
  const actions = actionsOf(draft);
  const problems: RuleProblems = {
    ...(deviceId ? {} : { 'trigger.deviceId': 'Choose a device.' }),
    ...(does.length === 0 ? { actions: 'Choose what it does.' } : {}),
    ...(does.includes('wake') && computers.length === 0 ? { computers: 'Choose a computer.' } : {}),
    ...(does.includes('run-job') && jobs.length === 0 ? { jobs: 'Choose a job.' } : {}),
    ...(does.includes('message') && !text.trim() ? { text: 'Enter a message.' } : {}),
    ...(actions.length > mostActions ? { actions: `At most ${mostActions} things at once.` } : {}),
    ...(isAllowed(perHour) ? {} : { mostPerHour: `Enter a number from 1 to ${mostPerHour}.` }),
  };
  if (!deviceId || !isAllowed(perHour) || Object.keys(problems).length > 0) return { problems };
  return {
    body: {
      name: name.trim() || unnamed,
      trigger: { kind: trigger, deviceId },
      actions,
      mostPerHour: perHour,
    },
  };
}

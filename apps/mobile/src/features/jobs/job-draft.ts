import { t } from '@lingui/core/macro';
import type {
  CreateJobInputBody,
  Job,
  JobCommand,
  JobParameters,
  UpdateJobInputBody,
} from '@tsynapse/api';

import { deviceTimeZone } from '@/time/format-time';

import { guessIcon, isPressed, mayDestroy, type IconName } from './commands';
import { defaultSchedule, toDraft, toExpression, type ScheduleDraft } from './schedule/schedule';

export type JobKind = Job['kind'];

export type JobDraft = {
  readonly name: string;
  readonly kind: JobKind;
  readonly message: string;
  readonly since: string;
  readonly url: string;
  readonly nodeId: string | undefined;
  readonly folder: string;
  readonly line: string;
  readonly does: string;
  readonly icon: IconName | undefined;
  readonly asksFirst: boolean | undefined;
  readonly wakes: boolean;
  readonly waitHours: number;
  readonly pressed: boolean;
  readonly timeZone: string;
  readonly schedule: ScheduleDraft;
};

export const fieldLabels = {
  name: t`Name`,
  'parameters.message': t`Message`,
  'parameters.since': t`Count from`,
  'parameters.url': t`Address to check`,
  'parameters.command.line': t`Command`,
  'parameters.command.nodeId': t`Computer`,
  'parameters.command.folder': t`Folder`,
  schedule: t`Schedule`,
  time: t`Time`,
  days: t`Days`,
  dayOfMonth: t`Day of the month`,
  minute: t`Minute of the hour`,
  timeZone: t`Time zone`,
} as const;

export type JobField = keyof typeof fieldLabels;

export const jobFields = Object.keys(fieldLabels) as readonly JobField[];

const partsOfTime = new Set<JobField>([
  'schedule',
  'time',
  'days',
  'dayOfMonth',
  'minute',
  'timeZone',
]);

export const fieldsWithoutTime = jobFields.filter((field) => !partsOfTime.has(field));

export type JobProblems = Partial<Record<JobField, string>>;

type JobBody = Pick<CreateJobInputBody, 'name' | 'schedule' | 'parameters'> & {
  readonly timeZone: string;
};
type Checked = { readonly body: JobBody } | { readonly problems: JobProblems };

const noCommand = {
  nodeId: undefined,
  folder: '',
  line: '',
  does: '',
  icon: undefined,
  asksFirst: undefined,
  wakes: true,
  waitHours: 0,
  pressed: true,
} as const;

export function newDraft(commandOn?: string): JobDraft {
  return {
    ...noCommand,
    nodeId: commandOn,
    name: '',
    kind: commandOn === undefined ? 'reminder' : 'command',
    message: '',
    since: '',
    url: '',
    timeZone: deviceTimeZone(),
    schedule: defaultSchedule,
  };
}

function chosenFor({ line, icon, asksFirst = false, wake = false }: JobCommand) {
  return {
    icon: icon === guessIcon(line) ? undefined : icon,
    asksFirst: asksFirst === mayDestroy(line) ? undefined : asksFirst,
    wakes: wake,
  };
}

export function draftOf(job: Job): JobDraft {
  const { name, kind, parameters, timeZone, schedule } = job;
  const { message = '', since = '', url = '', command } = parameters;
  const pressed = isPressed(job);
  return {
    ...noCommand,
    ...command,
    ...(command ? chosenFor(command) : {}),
    ...{ name, kind, message, since, url, timeZone, pressed },
    schedule: pressed ? defaultSchedule : toDraft(schedule),
  };
}

export const mayEndSomething = ({ line, does }: Pick<JobDraft, 'line' | 'does'>): boolean =>
  mayDestroy(line) || mayDestroy(does);

function commandOf(draft: JobDraft, problems: JobProblems): JobCommand {
  const { nodeId = '', asksFirst = mayEndSomething(draft), icon = guessIcon(draft.line) } = draft;
  const [line, folder] = [draft.line.trim(), draft.folder.trim()];
  if (!line) problems['parameters.command.line'] = t`Enter a command.`;
  if (!nodeId) problems['parameters.command.nodeId'] = t`Choose a computer.`;
  return {
    ...{ nodeId, line, icon },
    ...(folder ? { folder } : {}),
    ...(asksFirst ? { asksFirst } : {}),
    ...(draft.wakes ? { wake: true } : {}),
    ...(draft.waitHours ? { waitHours: draft.waitHours } : {}),
  };
}

function parametersOf(draft: JobDraft, problems: JobProblems): JobParameters {
  const message = draft.message.trim();
  switch (draft.kind) {
    case 'reminder':
      if (!message) problems['parameters.message'] = t`Enter a message.`;
      return { message };
    case 'day_count': {
      if (!draft.since) problems['parameters.since'] = t`Choose a day.`;
      return { since: draft.since, ...(message ? { message } : {}) };
    }
    case 'health_check': {
      const url = draft.url.trim();
      if (!url) problems['parameters.url'] = t`Enter an address.`;
      return { url };
    }
    case 'command':
      return { command: commandOf(draft, problems) };
    case 'agent_prompt':
      return {};
  }
}

export function checkDraft(draft: JobDraft): Checked {
  const problems: JobProblems = {};
  const name = draft.name.trim();
  const timeZone = draft.timeZone.trim();
  if (!name) problems.name = t`Enter a name.`;
  if (!timeZone) problems.timeZone = t`Enter a time zone, such as Europe/London.`;
  const parameters = parametersOf(draft, problems);
  const isTimed = draft.kind !== 'command' || !draft.pressed;
  const schedule = isTimed ? toExpression(draft.schedule) : { expression: '' };
  if ('problem' in schedule) {
    problems[schedule.problem.field] = schedule.problem.message;
    return { problems };
  }
  if (Object.keys(problems).length > 0) return { problems };
  return { body: { name, timeZone, parameters, schedule: schedule.expression } };
}

function sameCommand(first: JobCommand | undefined, second: JobCommand | undefined): boolean {
  return (['nodeId', 'line', 'folder', 'icon', 'asksFirst', 'wake', 'waitHours'] as const).every(
    (key) => (first?.[key] || '') === (second?.[key] || ''),
  );
}

function sameParameters(first: JobParameters, second: JobParameters): boolean {
  const same = (['message', 'since', 'url'] as const).every(
    (key) => (first[key] ?? '') === (second[key] ?? ''),
  );
  return same && sameCommand(first.command, second.command);
}

export function changesOf(job: Job, body: JobBody): UpdateJobInputBody {
  return {
    ...(body.name === job.name ? {} : { name: body.name }),
    ...(body.schedule === job.schedule ? {} : { schedule: body.schedule }),
    ...(body.timeZone === job.timeZone ? {} : { timeZone: body.timeZone }),
    ...(sameParameters(body.parameters, job.parameters) ? {} : { parameters: body.parameters }),
  };
}

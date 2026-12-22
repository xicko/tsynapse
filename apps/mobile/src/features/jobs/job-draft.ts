import type { CreateJobInputBody, Job, JobParameters, UpdateJobInputBody } from '@tsynapse/api';

import { deviceTimeZone } from '@/time/format-time';

import { defaultSchedule, toDraft, toExpression, type ScheduleDraft } from './schedule/schedule';

export type JobKind = Job['kind'];

export type JobDraft = {
  readonly name: string;
  readonly kind: JobKind;
  readonly message: string;
  readonly since: string;
  readonly url: string;
  readonly timeZone: string;
  readonly schedule: ScheduleDraft;
};

export const fieldLabels = {
  name: 'Name',
  'parameters.message': 'Message',
  'parameters.since': 'Count from',
  'parameters.url': 'Address to check',
  schedule: 'Schedule',
  time: 'Time',
  days: 'Days',
  dayOfMonth: 'Day of the month',
  minute: 'Minute of the hour',
  timeZone: 'Time zone',
} as const;

export type JobField = keyof typeof fieldLabels;

export const jobFields = Object.keys(fieldLabels) as readonly JobField[];

export type JobProblems = Partial<Record<JobField, string>>;

type JobBody = Pick<CreateJobInputBody, 'name' | 'schedule' | 'parameters'> & {
  readonly timeZone: string;
};
type Checked = { readonly body: JobBody } | { readonly problems: JobProblems };

export function newDraft(): JobDraft {
  return {
    name: '',
    kind: 'reminder',
    message: '',
    since: '',
    url: '',
    timeZone: deviceTimeZone(),
    schedule: defaultSchedule,
  };
}

export function draftOf({ name, kind, parameters, timeZone, schedule }: Job): JobDraft {
  const { message = '', since = '', url = '' } = parameters;
  return { name, kind, message, since, url, timeZone, schedule: toDraft(schedule) };
}

function realDate(text: string): string | undefined {
  const date = text.trim().replaceAll(/[/.]/g, '-');
  const time = /^\d{4}-\d{2}-\d{2}$/.test(date) ? new Date(`${date}T00:00:00Z`) : undefined;
  if (!time || Number.isNaN(time.getTime())) return undefined;
  return time.toISOString().startsWith(date) ? date : undefined;
}

function parametersOf(draft: JobDraft, problems: JobProblems): JobParameters {
  const message = draft.message.trim();
  switch (draft.kind) {
    case 'reminder':
      if (!message) problems['parameters.message'] = 'Enter a message.';
      return { message };
    case 'day_count': {
      const since = realDate(draft.since);
      if (!since) problems['parameters.since'] = 'Enter a date, such as 2026-01-31.';
      return { since, ...(message ? { message } : {}) };
    }
    case 'health_check': {
      const url = draft.url.trim();
      if (!url) problems['parameters.url'] = 'Enter an address.';
      return { url };
    }
  }
}

export function checkDraft(draft: JobDraft): Checked {
  const problems: JobProblems = {};
  const name = draft.name.trim();
  const timeZone = draft.timeZone.trim();
  if (!name) problems.name = 'Enter a name.';
  if (!timeZone) problems.timeZone = 'Enter a time zone, such as Europe/London.';
  const parameters = parametersOf(draft, problems);
  const schedule = toExpression(draft.schedule);
  if ('problem' in schedule) {
    problems[schedule.problem.field] = schedule.problem.message;
    return { problems };
  }
  if (Object.keys(problems).length > 0) return { problems };
  return { body: { name, timeZone, parameters, schedule: schedule.expression } };
}

function sameParameters(first: JobParameters, second: JobParameters): boolean {
  return (['message', 'since', 'url'] as const).every(
    (key) => (first[key] ?? '') === (second[key] ?? ''),
  );
}

export function changesOf(job: Job, body: JobBody): UpdateJobInputBody {
  return {
    ...(body.name === job.name ? {} : { name: body.name }),
    ...(body.schedule === job.schedule ? {} : { schedule: body.schedule }),
    ...(body.timeZone === job.timeZone ? {} : { timeZone: body.timeZone }),
    ...(sameParameters(body.parameters, job.parameters) ? {} : { parameters: body.parameters }),
  };
}

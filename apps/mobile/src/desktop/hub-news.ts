import type { Api, HubEvent, Job } from '@tsynapse/api';

import { unwrap } from '@/hub/unwrap';
import type { Page } from '@/queries/pages';

import { createFeed } from './news-feed';

export type News = { readonly title: string; readonly body: string };

export const newsTopics = ['notifications', 'notes', 'files', 'jobs', 'approvals'] as const;
export type NewsTopic = (typeof newsTopics)[number];

export type NewsReport = {
  readonly news: readonly News[];
  readonly failed: readonly NewsTopic[];
};

const topicOfEvent: Partial<Record<HubEvent['type'], NewsTopic>> = {
  'notification.created': 'notifications',
  'note.created': 'notes',
  'file.created': 'files',
  'job.updated': 'jobs',
  'agent.approval.updated': 'approvals',
};

export function topicOf({ type }: HubEvent): NewsTopic | undefined {
  return topicOfEvent[type];
}

const newest = { limit: 100 };

function messageOf({ kind, parameters, lastRun }: Job): string | undefined {
  if (kind === 'reminder') return parameters.message;
  return kind === 'day_count' && lastRun?.status === 'succeeded' ? lastRun.message : undefined;
}

async function finishedJobs(api: Api): Promise<Page<Job>> {
  const page = await unwrap(api.GET('/jobs', { params: { query: newest } }));
  return { ...page, items: page.items.filter(({ lastRun }) => lastRun?.finishedAt) };
}

type Sent = { readonly deviceId: string; readonly recipientId?: string };

function createFeeds(api: Api): Record<NewsTopic, () => Promise<readonly News[]>> {
  let ownId: string | undefined;

  async function fromOthers<Item extends Sent>(items: readonly Item[]) {
    if (items.length === 0) return items;
    ownId ??= (await unwrap(api.GET('/me'))).deviceId;
    return items.filter(
      ({ deviceId, recipientId = ownId }) => deviceId !== ownId && recipientId === ownId,
    );
  }

  return {
    notifications: createFeed({
      list: () => unwrap(api.GET('/notifications', { params: { query: newest } })),
      idOf: ({ id }) => id,
      describe: async (items) => {
        const foreign = await fromOthers(items);
        if (foreign.length === 0) return [];
        const devices = await unwrap(api.GET('/devices'));
        const names = new Map(devices.items.map(({ id, displayName }) => [id, displayName]));
        return foreign.map(({ deviceId, appId, appName, title, body }) => ({
          title: [names.get(deviceId), appName ?? appId].filter(Boolean).join(': '),
          body: [title, body].filter(Boolean).join(' · '),
        }));
      },
    }),
    notes: createFeed({
      list: () => unwrap(api.GET('/notes', { params: { query: newest } })),
      idOf: ({ id }) => id,
      describe: async (items) =>
        (await fromOthers(items)).map(({ deviceName, body }) => ({ title: deviceName, body })),
    }),
    files: createFeed({
      list: () => unwrap(api.GET('/files', { params: { query: newest } })),
      idOf: ({ id }) => id,
      describe: async (items) =>
        (await fromOthers(items)).map(({ name }) => ({ title: 'New file', body: name })),
    }),
    jobs: createFeed({
      list: () => finishedJobs(api),
      idOf: ({ id, lastRun }) => lastRun?.id ?? id,
      describe: (items) =>
        items.flatMap((job) => {
          const body = messageOf(job);
          return body ? [{ title: job.name, body }] : [];
        }),
    }),
    approvals: createFeed({
      list: () =>
        unwrap(
          api.GET('/agent-approvals', { params: { query: { ...newest, status: 'pending' } } }),
        ),
      idOf: ({ id }) => id,
      describe: (items) =>
        items.map(({ tool }) => ({
          title: 'An agent needs your approval',
          body: `It wants to use ${tool}`,
        })),
    }),
  };
}

export function createNewsReader(api: Api) {
  const feeds = createFeeds(api);

  return async function readNews(topics: readonly NewsTopic[]): Promise<NewsReport> {
    const answers = await Promise.allSettled(topics.map((topic) => feeds[topic]()));
    return {
      news: answers.flatMap((answer) => (answer.status === 'fulfilled' ? answer.value : [])),
      failed: topics.filter((_, index) => answers[index]?.status === 'rejected'),
    };
  };
}

import type { Api, HubEvent } from '@tsynapse/api';

import { unwrap } from '@/hub/unwrap';

export type News = { readonly title: string; readonly body: string };

type EventOf<Type extends HubEvent['type']> = Extract<HubEvent, { readonly type: Type }>;

const pageSize = 100;
const freshRun = 2 * 60_000;

function ofType<Type extends HubEvent['type']>(events: readonly HubEvent[], type: Type) {
  return events.filter((event): event is EventOf<Type> => event.type === type);
}

async function notificationNews(
  api: Api,
  events: readonly EventOf<'notification.created'>[],
): Promise<News[]> {
  if (events.length === 0) return [];
  const [{ items }, { items: devices }] = await Promise.all([
    unwrap(api.GET('/notifications', { params: { query: { limit: pageSize } } })),
    unwrap(api.GET('/devices')),
  ]);
  const names = new Map(devices.map(({ id, displayName }) => [id, displayName]));
  const wanted = new Set(events.map(({ data }) => data.notificationId));
  return items
    .filter(({ id }) => wanted.has(id))
    .map(({ deviceId, appId, appName, title, body }) => ({
      title: [names.get(deviceId), appName ?? appId].filter(Boolean).join(': '),
      body: [title, body].filter(Boolean).join(' · '),
    }));
}

async function noteNews(api: Api, events: readonly EventOf<'note.created'>[]): Promise<News[]> {
  if (events.length === 0) return [];
  const { items } = await unwrap(api.GET('/notes', { params: { query: { limit: pageSize } } }));
  const wanted = new Set(events.map(({ data }) => data.noteId));
  return items
    .filter(({ id }) => wanted.has(id))
    .map(({ deviceName, body }) => ({ title: deviceName, body }));
}

async function approvalNews(
  api: Api,
  events: readonly EventOf<'agent.approval.updated'>[],
): Promise<News[]> {
  if (events.length === 0) return [];
  const { items } = await unwrap(
    api.GET('/agent-approvals', { params: { query: { limit: pageSize, status: 'pending' } } }),
  );
  const wanted = new Set(events.map(({ data }) => data.approvalId));
  return items
    .filter(({ id }) => wanted.has(id))
    .map(({ tool }) => ({
      title: 'An agent needs your approval',
      body: `It wants to use ${tool}`,
    }));
}

async function fileNews(api: Api, { data }: EventOf<'file.created'>, ownId: string) {
  const { deviceId, name } = await unwrap(
    api.GET('/files/{fileId}', { params: { path: { fileId: data.fileId } } }),
  );
  return deviceId === ownId ? [] : [{ title: 'New file', body: name }];
}

async function jobNews(api: Api, { data, at }: EventOf<'job.updated'>, told: Set<string>) {
  const { name, kind, parameters, lastRun } = await unwrap(
    api.GET('/jobs/{jobId}', { params: { path: { jobId: data.jobId } } }),
  );
  if (!lastRun?.finishedAt || told.has(lastRun.id)) return [];
  if (Date.parse(at) - Date.parse(lastRun.finishedAt) > freshRun) return [];
  const counted = lastRun.status === 'succeeded' ? lastRun.message : undefined;
  const body =
    kind === 'reminder' ? parameters.message : kind === 'day_count' ? counted : undefined;
  if (!body) return [];
  told.add(lastRun.id);
  return [{ title: name, body }];
}

export function createNewsReader(api: Api) {
  const told = new Set<string>();
  let me: Promise<{ readonly deviceId: string }> | undefined;

  async function findOwnId(): Promise<string> {
    me ??= unwrap(api.GET('/me'));
    try {
      return (await me).deviceId;
    } catch (error) {
      me = undefined;
      throw error;
    }
  }

  return async function readNews(events: readonly HubEvent[]): Promise<readonly News[]> {
    const ownId = await findOwnId();
    const foreign = events.filter(
      ({ data }) => !(data && 'deviceId' in data && data.deviceId === ownId),
    );
    const news = await Promise.all([
      notificationNews(api, ofType(foreign, 'notification.created')),
      noteNews(api, ofType(foreign, 'note.created')),
      approvalNews(api, ofType(foreign, 'agent.approval.updated')),
      ...ofType(foreign, 'file.created').map((event) => fileNews(api, event, ownId)),
      ...ofType(foreign, 'job.updated').map((event) => jobNews(api, event, told)),
    ]);
    return news.flat();
  };
}

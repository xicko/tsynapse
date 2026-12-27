import { plural, t } from '@lingui/core/macro';
import { ApiError, type Api } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { createTurns } from '@/features/files/transfers/turns';
import { newId } from '@/features/files/transfers/transfer';
import type { HubSession } from '@/hub/hub-session';
import { hubTooOld } from '@/hub/needs-update';
import { unwrap } from '@/hub/unwrap';

import { mostAttachments, unknownType, type Attached } from './attachment';
import { useAttachmentStore } from './attachment-store';
import { dropCopy, dropUnknownCopies, hasCopy, sendCopy } from './on-device/copies';
import type { Content, Picked } from './on-device/types';
import { NotAttachedError, prepare } from './prepare';

export type Place = {
  readonly api: Api;
  readonly draft: string;
  readonly initial: readonly Attached[];
};

const none: readonly Attached[] = [];
const silence = 60_000;
const notFound = 404;
const refusedForGood = new Set([413, 415, 422]);
const steps = 20;
const turns = createTurns({ atOnce: 2, largeAtOnce: 1 });
const running = new Map<string, AbortController>();
let isTidy = false;

export const placeOf = (
  { api, hubUrl }: Pick<HubSession, 'api' | 'hubUrl'>,
  name: string,
  initial = none,
): Place => ({ api, draft: `${hubUrl}/${name}`, initial });

export const attachedIn = ({ draft, initial }: Place) =>
  useAttachmentStore.getState().byDraft[draft] ?? initial;

export function tidyUp(): void {
  if (isTidy) return;
  isTidy = true;
  const { byDraft } = useAttachmentStore.getState();
  dropUnknownCopies(
    new Set(Object.values(byDraft).flatMap((items) => items.map(({ key }) => key))),
  );
}

function problemOf(error: unknown): string {
  if (error instanceof ApiError && error.status === notFound) {
    return hubTooOld;
  }
  if (error instanceof ApiError || error instanceof NotAttachedError) return error.message;
  return t`The hub did not get it.`;
}

const mayWorkLater = (error: unknown) =>
  !(error instanceof ApiError && refusedForGood.has(error.status));

async function keepCopy(content: Content, key: string): Promise<void> {
  try {
    await content.keep(key);
  } catch (cause) {
    throw new NotAttachedError(t`This device could not keep a copy of it.`, cause);
  }
}

async function upload(api: Api, { key, name }: Attached, stop: AbortController) {
  let silent = setTimeout(() => stop.abort(), silence);
  let told = 0;
  const onProgress = (share: number) => {
    clearTimeout(silent);
    silent = setTimeout(() => stop.abort(), silence);
    const reached = Math.floor(share * steps) / steps;
    if (reached <= told || !running.has(key)) return;
    told = reached;
    useAttachmentStore.getState().tell(key, { name: 'uploading', share: reached });
  };
  try {
    return await unwrap(
      api.POST('/agent-attachments', {
        params: { query: { name } },
        headers: { 'Content-Type': unknownType },
        body: '',
        fetch: sendCopy(key, { signal: stop.signal, onProgress }),
      }),
    );
  } finally {
    clearTimeout(silent);
  }
}

async function bring({ api, draft }: Place, item: Attached, picked?: Picked): Promise<void> {
  const { tell, settle, change } = useAttachmentStore.getState();
  const { key } = item;
  const removal = new AbortController();
  const stop = new AbortController();
  const isRemoved = () => removal.signal.aborted;
  removal.signal.addEventListener('abort', () => stop.abort());
  running.set(key, removal);
  tell(key, { name: 'preparing' });
  let release: (() => void) | undefined;
  let left = picked;
  try {
    release = await turns.take(item.sizeBytes, removal.signal);
    let sent = item;
    if (left) {
      left = await prepare(left);
      if (isRemoved()) return;
      const { name, content } = left;
      await keepCopy(content, key);
      const { mediaType = item.mediaType, sizeBytes } = content;
      sent = { ...item, name, mediaType, sizeBytes };
      change(draft, key, sent);
    }
    if (isRemoved()) return;
    tell(key, { name: 'uploading', share: 0 });
    const { id, mediaType, sizeBytes } = await upload(api, sent, stop);
    if (isRemoved()) return;
    change(draft, key, { id, mediaType, sizeBytes });
    settle(key);
  } catch (error) {
    if (isRemoved()) return;
    const again = hasCopy(key) && mayWorkLater(error);
    tell(key, { name: 'failed', problem: problemOf(error), again });
  } finally {
    release?.();
    left?.content.discard();
    if (isRemoved()) dropCopy(key);
    if (running.get(key) === removal) running.delete(key);
  }
}

export function attach(place: Place, picked: readonly Picked[]): void {
  const before = attachedIn(place);
  const room = Math.max(mostAttachments - before.length, 0);
  const tooMany = picked.slice(room);
  for (const { content } of tooMany) content.discard();
  if (tooMany.length > 0) {
    showToast({
      title: t`Up to ${mostAttachments} pictures and files can be sent together`,
      message: plural(tooMany.length, {
        one: '# of them was not added.',
        other: '# of them were not added.',
      }),
      tone: 'warning',
    });
  }
  const added = picked.slice(0, room).map((one) => ({
    one,
    item: {
      key: newId('upload'),
      name: one.name,
      mediaType: one.content.mediaType ?? unknownType,
      sizeBytes: one.content.sizeBytes,
    },
  }));
  if (added.length === 0) return;
  useAttachmentStore.getState().keep(place.draft, [...before, ...added.map(({ item }) => item)]);
  for (const { one, item } of added) void bring(place, item, one);
}

export function uploadAgain(place: Place, key: string): void {
  const item = attachedIn(place).find((one) => one.key === key);
  if (item && !running.has(key) && hasCopy(key)) void bring(place, item);
}

function drop(place: Place, gone: ReadonlySet<string>, startsAnew = false): void {
  const { keep, forget, settle } = useAttachmentStore.getState();
  const left = attachedIn(place).filter(({ key }) => !gone.has(key));
  if (left.length === 0 && (startsAnew || place.initial.length === 0)) forget(place.draft);
  else keep(place.draft, left);
  for (const key of gone) {
    running.get(key)?.abort();
    dropCopy(key);
    settle(key);
  }
}

export function detach(place: Place, key: string): void {
  drop(place, new Set([key]));
}

export function forgetSent(place: Place, ids: readonly string[]): void {
  const sent = attachedIn(place).filter(({ id }) => id !== undefined && ids.includes(id));
  if (sent.length > 0) drop(place, new Set(sent.map(({ key }) => key)), true);
}

export function reset(place: Place): void {
  const before = new Set(place.initial.map(({ key }) => key));
  const added = attachedIn(place).flatMap(({ key }) => (before.has(key) ? [] : key));
  drop(place, new Set(added));
  useAttachmentStore.getState().forget(place.draft);
}

export function replaceAll(place: Place, items: readonly Attached[]): void {
  const { keep, forget } = useAttachmentStore.getState();
  if (items.length === 0 && place.initial.length === 0) forget(place.draft);
  else keep(place.draft, items);
}

export function uploadAll(place: Place): void {
  const { keep } = useAttachmentStore.getState();
  const items = attachedIn(place).map((item) => ({ ...item, id: undefined }));
  keep(place.draft, items);
  for (const { key } of items) uploadAgain(place, key);
}

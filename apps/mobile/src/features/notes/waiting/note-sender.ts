import type { Api, Note } from '@tsynapse/api';

import { createAlarm, createPatience } from '@/features/files/transfers/patience';
import { failureMessage, isWorthRetrying } from '@/hub/failure';
import { unwrap } from '@/hub/unwrap';

import { isStillSaved, useWaitingStore, type WaitingNote } from './waiting-store';

type SenderOptions = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly onStored: (id: string, note: Note) => void;
};

type NoteSender = { readonly wake: () => void; readonly stop: () => void };

export function startNoteSender({ api, hubUrl, onStored }: SenderOptions): NoteSender {
  const controller = new AbortController();
  const { signal } = controller;
  const stored = new Set<string>();
  const { refuse, remove, setAway } = useWaitingStore.getState();
  const alarm = createAlarm();
  const patience = createPatience({ alarm, signal, onWaiting: () => setAway(true) });
  let busy = false;

  const next = (): WaitingNote | undefined => {
    const note = useWaitingStore
      .getState()
      .notes.find(
        ({ id, hubUrl: other, problem }) => other === hubUrl && !problem && !stored.has(id),
      );
    if (!note || isStillSaved(note)) return note;
    remove(note.id);
    return next();
  };

  const send = async ({ id, body, recipientId }: WaitingNote) => {
    try {
      const params = { header: { 'Idempotency-Key': id } };
      const note = await unwrap(
        api.POST('/notes', { params, body: { body, recipientId }, signal }),
      );
      patience.progressed();
      setAway(false);
      stored.add(id);
      onStored(id, note);
    } catch (error) {
      if (signal.aborted) return;
      if (isWorthRetrying(error)) await patience.canWaitAfter(error);
      else refuse(id, failureMessage(error));
    }
  };

  const sendAll = async () => {
    busy = true;
    try {
      for (let note = next(); note && !signal.aborted; note = next()) await send(note);
    } catch (error) {
      if (!signal.aborted) throw error;
    } finally {
      busy = false;
    }
  };

  return {
    wake: () => {
      alarm.ring();
      if (!busy && !signal.aborted) void sendAll();
    },
    stop: () => controller.abort(),
  };
}

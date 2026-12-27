import { useHub } from '@/hub/hub-session';

import { forgetCaret } from './caret-store';
import { useDraftStore, type SentAs } from './draft-store';

const keyOf = (hubUrl: string, name: string) => `${hubUrl}/${name}`;

export function addToDraft(hubUrl: string, name: string, more: string, between = '\n'): void {
  const { texts, write } = useDraftStore.getState();
  const key = keyOf(hubUrl, name);
  const text = texts[key];
  write(key, text ? `${text}${between}${more}` : more);
  forgetCaret(key);
}

export const hasDraft = (hubUrl: string, name: string) =>
  Boolean(useDraftStore.getState().texts[keyOf(hubUrl, name)]);

export function keepKeyOfDraft(hubUrl: string, name: string, text: string, sentAs: SentAs): void {
  useDraftStore.getState().keepKey(keyOf(hubUrl, name), text, sentAs);
}

export function keepInitial(key: string, initial: string): void {
  const { texts, write } = useDraftStore.getState();
  if (initial && texts[key] === undefined) write(key, initial);
}

type Draft = {
  readonly key: string;
  readonly text: string;
  readonly setText: (text: string) => void;
  readonly forgetIfStill: (sent: string) => void;
  readonly keyFor: (sent: string, to?: string) => string;
  readonly renewKey: () => void;
};

export function useDraft(name: string, initial = ''): Draft {
  const { hubUrl } = useHub();
  const key = keyOf(hubUrl, name);
  const text = useDraftStore(({ texts }) => texts[key]) ?? initial;
  const { write, forget, keyFor } = useDraftStore.getState();
  return {
    key,
    text,
    setText: (typed) => {
      if (typed === initial) forget(key);
      else write(key, typed);
    },
    keyFor: (sent, to = '') => keyFor(key, sent, to),
    renewKey: () => write(key, useDraftStore.getState().texts[key] ?? initial),
    forgetIfStill: (sent) => {
      if ((useDraftStore.getState().texts[key] ?? initial) === sent) forget(key);
    },
  };
}

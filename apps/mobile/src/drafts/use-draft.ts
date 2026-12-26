import { useHub } from '@/hub/hub-session';

import { forgetCaret } from './caret-store';
import { useDraftStore } from './draft-store';

const keyOf = (hubUrl: string, name: string) => `${hubUrl}/${name}`;

export function addToDraft(hubUrl: string, name: string, more: string, between = '\n'): void {
  const { texts, write } = useDraftStore.getState();
  const key = keyOf(hubUrl, name);
  const text = texts[key];
  write(key, text ? `${text}${between}${more}` : more);
  forgetCaret(key);
}

type Draft = {
  readonly key: string;
  readonly text: string;
  readonly setText: (text: string) => void;
  readonly forgetIfStill: (sent: string) => void;
  readonly keyFor: (sent: string, to?: string) => string;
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
    forgetIfStill: (sent) => {
      if ((useDraftStore.getState().texts[key] ?? initial) === sent) forget(key);
    },
  };
}

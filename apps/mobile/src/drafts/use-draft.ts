import { useHub } from '@/hub/hub-session';

import { useDraftStore } from './draft-store';

type Draft = {
  readonly text: string;
  readonly setText: (text: string) => void;
  readonly forgetIfStill: (sent: string) => void;
  readonly keyFor: (sent: string, to?: string) => string;
};

export function useDraft(name: string, initial = ''): Draft {
  const { hubUrl } = useHub();
  const key = `${hubUrl}/${name}`;
  const text = useDraftStore(({ texts }) => texts[key]) ?? initial;
  const { write, forget, keyFor } = useDraftStore.getState();
  return {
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

import { useHub } from '@/hub/hub-session';

import { useDraftStore } from './draft-store';

type Draft = {
  readonly text: string;
  readonly setText: (text: string) => void;
  readonly forgetIfStill: (sent: string) => void;
};

export function useDraft(name: string, initial = ''): Draft {
  const { hubUrl } = useHub();
  const key = `${hubUrl}/${name}`;
  const text = useDraftStore(({ texts }) => texts[key]) ?? initial;
  const { write, forget } = useDraftStore.getState();
  return {
    text,
    setText: (typed) => {
      if (typed === initial) forget(key);
      else write(key, typed);
    },
    forgetIfStill: (sent) => {
      if ((useDraftStore.getState().texts[key] ?? initial) === sent) forget(key);
    },
  };
}

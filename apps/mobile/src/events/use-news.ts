import { use, useEffect, useId } from 'react';
import { create } from 'zustand';

import { PageIsShown } from './shown-age';

type Topic = 'connection' | 'requests';
type Told = { readonly news: string; readonly by: string };

const useToldStore = create<Readonly<Partial<Record<Topic, Told>>>>(() => ({}));

export const forgetNews = (topic: Topic) => useToldStore.setState({ [topic]: undefined });

export function useNews(topic: Topic, news: string): boolean {
  const id = useId();
  const isShown = use(PageIsShown);
  const told = useToldStore((store) => store[topic]);
  const isNew = news !== '' && told?.news !== news;

  useEffect(() => {
    if (isShown && isNew) useToldStore.setState({ [topic]: { news, by: id } });
  }, [isShown, isNew, topic, news, id]);

  return isShown && (isNew || told?.by === id);
}

export function useSaysItself(topic: Topic, news: string): void {
  const id = useId();
  const isShown = use(PageIsShown);

  useEffect(() => {
    if (isShown) useToldStore.setState({ [topic]: { news, by: id } });
  }, [isShown, topic, news, id]);
}

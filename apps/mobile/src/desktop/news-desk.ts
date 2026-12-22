import type { HubEvent } from '@tsynapse/api';

import { newsTopics, topicOf, type News, type NewsReport, type NewsTopic } from './hub-news';

const gathering = 500;
const rest = 5_000;
const mostAtOnce = 3;

type NewsDeskOptions = {
  readonly read: (topics: readonly NewsTopic[]) => Promise<NewsReport>;
  readonly show: (news: News) => void;
  readonly isWatched: () => boolean;
};

export function createNewsDesk({ read, show, isWatched }: NewsDeskOptions) {
  const unread = new Set<NewsTopic>();
  let phase: 'idle' | 'gathering' | 'busy' = 'idle';
  let askedAgain = false;
  let closed = false;
  let timer: ReturnType<typeof setTimeout> | undefined;

  function tell(news: readonly News[]) {
    if (news.length > mostAtOnce) {
      show({ title: 'tsynapse', body: `${news.length} new messages from your devices` });
    } else {
      news.forEach(show);
    }
  }

  async function publish() {
    phase = 'busy';
    askedAgain = false;
    const topics = [...unread];
    unread.clear();
    const wasWatched = isWatched();
    const { news, failed } = await read(topics);
    if (closed) return;
    failed.forEach((topic) => unread.add(topic));
    if (!wasWatched && !isWatched()) tell(news);
    timer = setTimeout(() => {
      phase = 'idle';
      if (askedAgain) void publish();
    }, rest);
  }

  function ask(delay: number) {
    if (closed || unread.size === 0) return;
    if (phase === 'busy') askedAgain = true;
    if (phase !== 'idle') return;
    phase = 'gathering';
    timer = setTimeout(() => void publish(), delay);
  }

  return {
    receive: (event: HubEvent) => {
      const topic = topicOf(event);
      if (topic) unread.add(topic);
      ask(gathering);
    },
    catchUp: () => {
      newsTopics.forEach((topic) => unread.add(topic));
      ask(0);
    },
    close: () => {
      closed = true;
      clearTimeout(timer);
    },
  };
}

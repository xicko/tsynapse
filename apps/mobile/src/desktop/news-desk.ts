import type { HubEvent } from '@tsynapse/api';

import type { News } from './hub-news';

const gathering = 500;
const rest = 5_000;
const mostAtOnce = 3;

const newsworthy: ReadonlySet<HubEvent['type']> = new Set<HubEvent['type']>([
  'notification.created',
  'note.created',
  'file.created',
  'job.updated',
  'agent.approval.updated',
]);

type NewsDeskOptions = {
  readonly read: (events: readonly HubEvent[]) => Promise<readonly News[]>;
  readonly show: (news: News) => void;
  readonly isWatched: () => boolean;
};

export function createNewsDesk({ read, show, isWatched }: NewsDeskOptions) {
  let gathered: HubEvent[] = [];
  let timer: ReturnType<typeof setTimeout> | undefined;
  let closed = false;

  async function tell(events: readonly HubEvent[]) {
    const news = await read(events).catch(() => []);
    if (closed || isWatched()) return;
    if (news.length > mostAtOnce) {
      show({ title: 'tsynapse', body: `${news.length} new messages from your devices` });
    } else {
      news.forEach(show);
    }
  }

  function publish() {
    if (gathered.length === 0) {
      timer = undefined;
      return;
    }
    const events = gathered;
    gathered = [];
    timer = setTimeout(publish, rest);
    if (!isWatched()) void tell(events);
  }

  return {
    receive: (event: HubEvent) => {
      if (closed || !newsworthy.has(event.type)) return;
      gathered.push(event);
      timer ??= setTimeout(publish, gathering);
    },
    close: () => {
      closed = true;
      clearTimeout(timer);
    },
  };
}

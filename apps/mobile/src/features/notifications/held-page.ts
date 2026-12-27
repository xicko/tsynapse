import type { Notification } from '@tsynapse/api';

import type { Page } from '@/queries/pages';

type Held = Page<Notification>;

export type AnsweredPage = Held & { readonly order?: readonly string[] | undefined };

export function joinHeld({ order, ...page }: AnsweredPage, held?: Held): Held | undefined {
  if (!order) return page;
  const found = new Map([...(held?.items ?? []), ...page.items].map((item) => [item.id, item]));
  const items = order.flatMap((id) => found.get(id) ?? []);
  return items.length === order.length ? { ...page, items } : undefined;
}

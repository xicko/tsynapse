import type { AgentConversationSearch } from '@tsynapse/api';

import { computerTooOld } from '@/hub/needs-update';

type Found = Omit<AgentConversationSearch, 'items'> & { readonly items: readonly unknown[] };

export function countOf({ items, complete, outdated }: Found): string {
  if (outdated) return 'Not searched';
  if (items.length === 0) return 'Nothing found';
  return `${items.length}${complete ? '' : '+'} found`;
}

export function noteOf({ complete, elsewhere, outdated }: Found): string | undefined {
  if (outdated) return computerTooOld;
  const more = complete ? '' : 'There may be more. Another word narrows it down.';
  const one = elsewhere === 1;
  const closed =
    elsewhere === 0
      ? ''
      : `${elsewhere} ${one ? 'conversation' : 'conversations'} in folders that are not open for agents ${one ? 'was' : 'were'} left out.`;
  return [more, closed].filter(Boolean).join(' ') || undefined;
}

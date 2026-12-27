import { plural } from '@lingui/core/macro';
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
  const closed =
    elsewhere === 0
      ? ''
      : plural(elsewhere, {
          one: '# conversation in folders that are not open for agents was left out.',
          other: '# conversations in folders that are not open for agents were left out.',
        });
  return [more, closed].filter(Boolean).join(' ') || undefined;
}

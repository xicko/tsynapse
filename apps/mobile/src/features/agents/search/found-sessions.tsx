import type { AgentSearchHit } from '@tsynapse/api';
import { EmptyState } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';

import { isMissing } from '@/hub/is-missing';
import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';
import { useNow } from '@/time/use-now';

import { ListedSession } from '../overview/listed-session';
import { TmuxAgentCard } from '../overview/tmux-agent-card';
import { hasInItsNames, useTmuxAgents, type TmuxAgent } from '../overview/tmux-agents';
import { useComputers } from '../use-computers';

import { useSessionSearch } from './search-queries';

const minute = 60_000;

type Found = AgentSearchHit | TmuxAgent;

type FoundSessionsProps = { readonly search: string; readonly sessions: ShownItem };

export function FoundSessions({ search, sessions }: FoundSessionsProps) {
  const query = useSessionSearch(search);
  const computers = useComputers();
  const now = useNow(minute);
  const inTmux = useTmuxAgents(useIsFocused()).filter((item) =>
    hasInItsNames(item, computers.nameOf(item.session.nodeId), search),
  );
  if (isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which cannot search agents yet."
      />
    );
  }
  return (
    <QueryList<Found>
      query={query}
      first={inTmux}
      loading="Searching…"
      failed="Could not search"
      empty={{
        title: 'No agent found',
        message: `No title, folder, computer or message has all of “${search}”.`,
      }}
      keyOf={(found) => ('agent' in found ? found.key : found.session.id)}
      renderItem={(found) =>
        'agent' in found ? (
          <TmuxAgentCard item={found} computer={computers.nameOf(found.session.nodeId)} now={now} />
        ) : (
          <ListedSession
            session={found.session}
            shown={sessions.isShown(found.session.id)}
            excerpt={found.excerpt}
          />
        )
      }
    />
  );
}

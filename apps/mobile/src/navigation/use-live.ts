import type { AgentSession, Terminal } from '@tsynapse/api';

import { useHubMissing } from '@/events/connection-watch';
import { useRunningSessions } from '@/features/agents/overview/overview-queries';
import { useComputers } from '@/features/agents/use-computers';
import { useTerminals } from '@/features/terminals/terminals-queries';

import type { Live } from './live-mark';
import type { PlaceName } from './places';

const inWords = (count: number, what: string) => (count > 0 ? `${count} ${what}` : '');

export function useLive(): Readonly<Partial<Record<PlaceName, Live>>> {
  const isHubMissing = useHubMissing();
  const computers = useComputers();
  const { data: sessions = [] } = useRunningSessions();
  const { data: terminals = [] } = useTerminals(false);
  const isLinked = ({ nodeId }: AgentSession | Terminal) =>
    !isHubMissing && computers.get(nodeId)?.connected === true;
  const isOpen = ({ away, ended }: Terminal) => !away && !ended;
  return {
    agents: inWords(sessions.filter(isLinked).length, 'at work'),
    terminal: inWords(terminals.filter(isLinked).filter(isOpen).length, 'open'),
  };
}

import { t } from '@lingui/core/macro';
import type { AgentSession, Terminal } from '@tsynapse/api';

import { useHubMissing } from '@/events/connection-watch';
import { useRunningSessions } from '@/features/agents/overview/overview-queries';
import { useComputers } from '@/features/agents/use-computers';
import { useTerminals } from '@/features/terminals/terminals-queries';

import type { Live } from './live-mark';
import type { PlaceName } from './places';

const atWork = (count: number) => (count > 0 ? t`${count} at work` : '');
const open = (count: number) => (count > 0 ? t`${count} open` : '');

export function useLive(): Readonly<Partial<Record<PlaceName, Live>>> {
  const isHubMissing = useHubMissing();
  const computers = useComputers();
  const { data: sessions } = useRunningSessions();
  const { data: terminals } = useTerminals(false);
  const isLinked = ({ nodeId }: AgentSession | Terminal) =>
    !isHubMissing && computers.get(nodeId)?.connected === true;
  const isOpen = ({ away, ended }: Terminal) => !away && !ended;
  return {
    agents: atWork(sessions?.filter(isLinked).length ?? 0),
    terminal: open(terminals?.filter(isLinked).filter(isOpen).length ?? 0),
  };
}

import type { TmuxSession } from '@tsynapse/api';

import { useTmuxSessions, type SeenTmuxSession } from '@/features/terminals/tmux/tmux-queries';
import { agentTitle, sessionTitle } from '@/features/terminals/tmux/tmux-text';

import { providerName } from '../names';

type Window = TmuxSession['windows'][number];

export type TmuxAgent = {
  readonly key: string;
  readonly session: SeenTmuxSession;
  readonly windowId: Window['id'];
  readonly agent: Window['agents'][number];
};

export const nameOfTmuxAgent = ({ agent }: TmuxAgent): string =>
  agentTitle(agent.title) || providerName(agent.name);

export function hasInItsNames(item: TmuxAgent, computer: string, search: string): boolean {
  const names = [
    nameOfTmuxAgent(item),
    sessionTitle(item.session),
    item.agent.directory ?? '',
    computer,
  ]
    .join('\n')
    .toLowerCase();
  return search
    .toLowerCase()
    .split(/\s+/)
    .every((word) => names.includes(word));
}

export function useTmuxAgents(watched: boolean): readonly TmuxAgent[] {
  const sessions = useTmuxSessions(watched);
  return sessions
    .flatMap((session) =>
      session.windows.flatMap(({ id: windowId, agents }) =>
        agents.map((agent, index) => ({
          key: [session.nodeId, session.id, windowId, index].join('/'),
          session,
          windowId,
          agent,
        })),
      ),
    )
    .sort((a, b) => a.key.localeCompare(b.key, 'en', { numeric: true }));
}

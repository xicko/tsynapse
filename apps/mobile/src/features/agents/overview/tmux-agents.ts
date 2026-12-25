import type { TmuxSession } from '@tsynapse/api';

import { useTmuxSessions, type SeenTmuxSession } from '@/features/terminals/tmux/tmux-queries';

type Window = TmuxSession['windows'][number];

export type TmuxAgent = {
  readonly key: string;
  readonly session: SeenTmuxSession;
  readonly windowId: Window['id'];
  readonly agent: Window['agents'][number];
};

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

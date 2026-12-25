import type { TmuxSession } from '@tsynapse/api';

import { desk } from './open-terminals';

type Window = TmuxSession['windows'][number];

export function tmuxWindow(id: string, fields: Partial<Window> = {}): Window {
  return { id, name: `window ${id}`, agents: [], ...fields };
}

export function tmuxSession(fields: Partial<TmuxSession> = {}): TmuxSession {
  return {
    id: '4711-1766500000-3',
    nodeId: desk.id,
    name: 'work',
    createdAt: '2026-01-02T03:04:05Z',
    activeAt: '2026-01-02T03:04:05Z',
    attached: 0,
    terminalIds: [],
    windows: [tmuxWindow('7', { active: true, running: 'zsh' })],
    ...fields,
  };
}

import type { AgentSession } from '@tsynapse/api';
import { act } from '@testing-library/react-native';

import { FakeSocket } from '@/testing/fake-socket';

import type { LiveKind } from '../live/live-frames';

type Block = { readonly id: string; readonly kind: LiveKind; readonly text: string };
type Ending = { readonly id: string; readonly sequence?: number };

export type SentFrame =
  | { readonly type: 'snapshot'; readonly blocks?: Block[]; readonly ended?: Ending[] }
  | ({ readonly type: 'open' } & Block)
  | { readonly type: 'text'; readonly id: string; readonly text: string }
  | ({ readonly type: 'done' } & Ending)
  | { readonly type: 'heartbeat' };

export function liveSockets({ id }: Pick<AgentSession, 'id'>): readonly FakeSocket[] {
  return FakeSocket.opened.filter(({ url }) => url.endsWith(`/agent-sessions/${id}/live`));
}

export function liveSocket(session: Pick<AgentSession, 'id'>): FakeSocket {
  const socket = liveSockets(session).at(-1);
  if (!socket) throw new Error('Nobody watches this session');
  return socket;
}

export function sendLive(session: Pick<AgentSession, 'id'>, ...frames: readonly SentFrame[]) {
  const socket = liveSocket(session);
  act(() => {
    for (const frame of frames) socket.receive(JSON.stringify(frame));
  });
}

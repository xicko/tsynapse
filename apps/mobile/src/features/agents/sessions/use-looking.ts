import type { AgentSession } from '@tsynapse/api';
import { useCallback, useEffect, useRef, useState } from 'react';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { useSeenStore } from '../overview/seen-store';

export const tellsAtRestAfter = 500;
export const tellsWhileWorkingAfter = 10_000;

const works: readonly AgentSession['state'][] = ['starting', 'working'];

const lookedHere = (hubUrl: string, sessionId: string) =>
  useSeenStore.getState().byHub[hubUrl]?.sequences[sessionId];

export function useNewsLine(session: AgentSession, newest: number, caughtUp: boolean) {
  const { hubUrl } = useHub();
  const [looked] = useState(() => {
    const here = lookedHere(hubUrl, session.id);
    const anywhere = Math.max(here ?? 0, session.seenThrough ?? 0);
    return anywhere > 0 ? anywhere : here;
  });
  const [newestAtOpening, setNewestAtOpening] = useState<number>();
  if (caughtUp && newestAtOpening === undefined) setNewestAtOpening(newest);
  return looked !== undefined && looked < (newestAtOpening ?? newest) ? looked : undefined;
}

function useTelling({ id, state, seenThrough }: AgentSession, newest: number, looking: boolean) {
  const { api, hubUrl } = useHub();
  const [told, setTold] = useState(0);
  const known = seenThrough === undefined ? Infinity : Math.max(seenThrough, told);
  const latest = useRef({ known });
  const isBehind = looking && newest > known;
  const wait = works.includes(state) ? tellsWhileWorkingAfter : tellsAtRestAfter;

  useEffect(() => {
    latest.current = { known };
  }, [known]);

  const tell = useCallback(() => {
    const sequence = lookedHere(hubUrl, id) ?? 0;
    if (sequence <= latest.current.known) return;
    const before = latest.current.known;
    latest.current = { known: sequence };
    setTold(sequence);
    const params = { path: { sessionId: id } };
    unwrap(api.PUT('/agent-sessions/{sessionId}/seen', { params, body: { sequence } })).catch(
      () => {
        latest.current = { known: before };
      },
    );
  }, [api, hubUrl, id]);

  useEffect(() => {
    if (!isBehind) return undefined;
    const timer = setTimeout(tell, wait);
    return () => clearTimeout(timer);
  }, [isBehind, wait, tell]);

  useEffect(() => (looking ? tell : undefined), [looking, tell]);
}

export function useLooking(session: AgentSession, newest: number, looking: boolean): number {
  const { hubUrl } = useHub();
  const look = useSeenStore((state) => state.look);
  const { id } = session;
  useEffect(() => {
    if (looking) look(hubUrl, id, newest);
  }, [looking, look, hubUrl, id, newest]);
  useTelling(session, newest, looking);
  return useSeenStore((state) => state.byHub[hubUrl]?.sequences[id]) ?? newest;
}

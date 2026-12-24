import { socketUrl, type AgentEvent, type AgentSession } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';
import { useEffect, useState, useSyncExternalStore } from 'react';

import { isLoopback } from '@/hub/address';
import { useHub } from '@/hub/hub-session';
import { watchNetwork } from '@/hub/network';

import { useAppVisible } from '../sessions/use-app-visible';

import { isInTurn } from './in-turn';
import { createLiveBlocks, type LiveBlocks, type LiveState } from './live-blocks';
import { createLiveConnection, type LiveConnection } from './live-connection';
import { nothingPlaced, placeStored, type StoredPlaces } from './stored-places';

export type Live = {
  readonly blocks: LiveBlocks;
  readonly state: LiveState;
  readonly places: StoredPlaces;
};

function useConnected(connection: LiveConnection, isWatched: boolean) {
  const { hubUrl, listen } = useHub();

  useEffect(() => {
    if (!isWatched) return undefined;
    connection.start();
    const stopWatching = watchNetwork({
      onLost: () => {
        if (!isLoopback(hubUrl)) connection.interrupt();
      },
      onChanged: connection.refresh,
    });
    const stopListening = listen({ onReady: connection.checkNow, onEvent: () => undefined });
    return () => {
      stopWatching();
      stopListening();
      connection.stop();
    };
  }, [connection, isWatched, hubUrl, listen]);
}

export function useLive(session: AgentSession, events: readonly AgentEvent[]): Live {
  const { hubUrl } = useHub();
  const [{ blocks, connection }] = useState(() => {
    const shown = createLiveBlocks();
    const url = socketUrl(hubUrl, `/agent-sessions/${encodeURIComponent(session.id)}/live`);
    const handlers = { onFrame: shown.show, onLost: shown.lose };
    return { blocks: shown, connection: createLiveConnection(url, handlers) };
  });
  const isFocused = useIsFocused();
  const isVisible = useAppVisible();
  const isActive = isInTurn(session);
  useConnected(connection, isFocused && isVisible && isActive);

  const state = useSyncExternalStore(blocks.subscribe, blocks.getState, blocks.getState);
  const [places, setPlaces] = useState(nothingPlaced);
  const placed = placeStored(places, { live: state, textOf: blocks.textOf, events });
  if (placed !== places) setPlaces(placed);

  const newest = events.at(-1)?.sequence ?? 0;
  const isOver = !isActive && newest >= session.lastSequence;
  useEffect(() => {
    blocks.forget(placed.values());
    blocks.sawEvents(newest);
    if (isOver) blocks.rest();
  }, [blocks, placed, newest, isOver]);

  return { blocks, state, places: placed };
}

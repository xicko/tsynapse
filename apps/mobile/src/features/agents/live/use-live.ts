import { socketUrl, type AgentEvent, type AgentSession } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';
import { useEffect, useState, useSyncExternalStore } from 'react';

import { useHub } from '@/hub/hub-session';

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
  const { listen, watchWay } = useHub();

  useEffect(() => {
    if (!isWatched) return undefined;
    connection.start();
    const stopWatching = watchWay({
      onLost: connection.interrupt,
      onChanged: connection.refresh,
    });
    const stopListening = listen({ onReady: connection.checkNow, onEvent: () => undefined });
    return () => {
      stopWatching();
      stopListening();
      connection.stop();
    };
  }, [connection, isWatched, listen, watchWay]);
}

export function useLive(session: AgentSession, events: readonly AgentEvent[]): Live {
  const { route } = useHub();
  const [{ blocks, connection }] = useState(() => {
    const shown = createLiveBlocks();
    const path = `/agent-sessions/${encodeURIComponent(session.id)}/live`;
    const addressOf = () => socketUrl(route.address(), path);
    const handlers = { onFrame: shown.show, onLost: shown.lose };
    return { blocks: shown, connection: createLiveConnection(addressOf, handlers) };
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

import type { Note } from '@tsynapse/api';
import { useEffect, useRef } from 'react';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

const mostAtOnce = 100;

export function useTellReceived(
  deviceId: string | undefined,
  items: readonly Note[] | undefined,
): void {
  const { api } = useHub();
  const told = useRef<ReadonlySet<string>>(new Set());

  useEffect(() => {
    if (deviceId === undefined || !items) return;
    const noteIds = items
      .filter(
        (note) => note.deviceId === deviceId && !note.deliveredAt && !told.current.has(note.id),
      )
      .slice(0, mostAtOnce)
      .map(({ id }) => id);
    if (noteIds.length === 0) return;
    const before = told.current;
    told.current = new Set([...before, ...noteIds]);
    const params = { path: { deviceId } };
    unwrap(api.PUT('/chats/{deviceId}/received', { params, body: { noteIds } })).catch(() => {
      told.current = before;
    });
  }, [api, deviceId, items]);
}

import { useMutation } from '@tanstack/react-query';
import type { Note } from '@tsynapse/api';
import { useEffect, useState } from 'react';

import { untilHubAnswers } from '@/changes/waiting-change';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

const mostAtOnce = 100;

type Received = { readonly deviceId: string; readonly noteIds: string[] };

export function useTellReceived(
  deviceId: string | undefined,
  items: readonly Note[] | undefined,
): void {
  const session = useHub();
  const { api } = session;
  const [told, setTold] = useState<ReadonlySet<string>>(new Set());
  const { mutate, isPending } = useMutation({
    ...untilHubAnswers(session),
    mutationFn: ({ deviceId: from, noteIds }: Received) =>
      unwrap(
        api.PUT('/chats/{deviceId}/received', {
          params: { path: { deviceId: from } },
          body: { noteIds },
        }),
      ),
  });

  useEffect(() => {
    if (deviceId === undefined || !items || isPending) return;
    const noteIds = items
      .filter((note) => note.deviceId === deviceId && !note.deliveredAt && !told.has(note.id))
      .slice(0, mostAtOnce)
      .map(({ id }) => id);
    if (noteIds.length === 0) return;
    mutate(
      { deviceId, noteIds },
      { onSettled: () => setTold((before) => new Set([...before, ...noteIds])) },
    );
  }, [deviceId, items, told, isPending, mutate]);
}

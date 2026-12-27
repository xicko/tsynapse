import { hashKey, type QueryKey } from '@tanstack/react-query';

import { agentKeys } from '@/features/agents/keys';
import { deviceKeys } from '@/features/devices/keys';
import { fileKeys } from '@/features/files/keys';
import { folderKeys } from '@/features/folders/keys';
import { jobKeys } from '@/features/jobs/keys';
import { nodeKeys } from '@/features/nodes/keys';
import { noteKeys } from '@/features/notes/keys';
import { notificationKeys } from '@/features/notifications/keys';
import { problemKeys } from '@/features/problems/keys';
import { settingsKeys } from '@/features/settings/keys';

const keys: readonly QueryKey[] = [
  deviceKeys.list,
  nodeKeys.list,
  notificationKeys.list({}),
  noteKeys.list,
  noteKeys.chats,
  fileKeys.list(''),
  fileKeys.space,
  folderKeys.list,
  jobKeys.list,
  agentKeys.runningSessions,
  agentKeys.recentSessions,
  agentKeys.projectList,
  agentKeys.openTodos,
  problemKeys.list,
  settingsKeys.current,
  settingsKeys.thisDevice,
];

export const keptQueries: ReadonlyMap<string, QueryKey> = new Map(
  keys.map((key) => [hashKey(key), key]),
);

export type SavedAnswer = { readonly updatedAt: number; readonly data: unknown };

const openedOnes: Readonly<Record<string, number>> = { pulls: 1, pull: 2 };

export function isOpenedOne([feature, kind, ...ids]: QueryKey): boolean {
  return feature === 'agents' && typeof kind === 'string' && openedOnes[kind] === ids.length;
}

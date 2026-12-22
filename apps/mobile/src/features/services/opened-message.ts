import type { Href } from 'expo-router';
import type { OpenedMessage } from 'tsynapse-native';

import { agentPushHref } from '@/features/agents/agent-routes';

const screens: ReadonlyMap<string, Href> = new Map([
  ['devices', '/devices'],
  ['files', '/storage'],
  ['jobs', '/crons'],
  ['note', '/message'],
  ['notification', '/notifications'],
]);

export function screenFor(message: OpenedMessage): Href | undefined {
  return agentPushHref(message) ?? screens.get(message.category);
}

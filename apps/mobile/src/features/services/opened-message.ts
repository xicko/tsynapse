import type { Href } from 'expo-router';
import type { OpenedMessage } from 'tsynapse-native';

const screens: ReadonlyMap<string, Href> = new Map([
  ['devices', '/devices'],
  ['files', '/storage'],
  ['jobs', '/crons'],
  ['note', '/message'],
  ['notification', '/notifications'],
]);

export function screenFor({ category }: OpenedMessage): Href | undefined {
  return screens.get(category);
}

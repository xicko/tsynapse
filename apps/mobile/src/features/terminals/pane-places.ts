import type { OpenTerminal } from './here/shells-here';
import type { Pane } from './panes';
import type { OnPhone, Place } from './terminals-queries';
import { sessionTitle } from './tmux/tmux-text';

export type NamedPane = Pick<Pane, 'terminal' | 'title'>;

const joined = (parts: readonly (string | false | undefined)[]) =>
  parts.filter(Boolean).join(' · ');

export function nameOfPane(place: string, { terminal, title }: NamedPane): string {
  const inTmux = terminal.tmux && sessionTitle(terminal.tmux);
  return joined([place, inTmux, title || (terminal.deviceId ? terminal.running : '')]);
}

export function nameBeside(place: string, pane: NamedPane): string {
  const { title, terminal } = pane;
  return joined([nameOfPane(place, pane), !title && !terminal.tmux && terminal.directory]);
}

export function placeId(place: Place): string | undefined {
  if ('here' in place) return place.here;
  if ('deviceId' in place) return place.deviceId;
  return place.tmux ? undefined : place.nodeId;
}

export const shellOf = (deviceId: string): OnPhone => ({ deviceId, words: ['shell'] });

export function besideIt({ nodeId, deviceId, directory, here }: OpenTerminal): Place {
  if (here) return { here };
  if (deviceId) return shellOf(deviceId);
  return { nodeId, ...(directory ? { directory } : {}) };
}

export function samePlace(
  { nodeId, deviceId, tmux, here }: OpenTerminal,
  words: OnPhone['words'] | undefined,
): Place | undefined {
  if (here) return { here };
  if (tmux) return { nodeId, tmux: { sessionId: tmux.sessionId } };
  if (!deviceId) return { nodeId };
  return words && { deviceId, words };
}

import type { Node, Terminal } from '@tsynapse/api';
import { act, screen } from '@testing-library/react-native';

import type { FakeHub } from '@/testing/fake-hub';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';
import { openApp } from '@/testing/open-app';
import { adbNode } from '@/testing/open-shell-tab';

export const desk: Node = { ...adbNode, capabilities: ['terminal'] };
export const laptop: Node = { ...desk, id: 'laptop', displayName: 'laptop', os: 'macos' };

export function createTerminal(id: string, overrides: Partial<Terminal> = {}): Terminal {
  return { id, nodeId: desk.id, createdAt: '2026-01-02T03:04:05Z', ...overrides };
}

export function answerTerminals(hub: FakeHub, items: readonly Terminal[] = []) {
  hub.answer('get', '/nodes', { items: [desk, laptop] });
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/terminals', { items });
}

export const streamOf = (terminalId: string) => lastSocket(`/terminals/${terminalId}/stream`);

export const streamsOf = (terminalId: string) =>
  FakeSocket.opened.filter(({ url }) => url.includes(`/terminals/${terminalId}/stream`));

export function connectTo(terminalId: string) {
  act(() => {
    streamOf(terminalId).receive('{"replay":{"bytes":0,"complete":true,"modes":""}}');
    streamOf(terminalId).receive('{"input":1048576}');
  });
}

export function textSentTo(terminalId: string): readonly string[] {
  return streamOf(terminalId)
    .sent.filter((sent) => sent instanceof Uint8Array)
    .map((bytes) => new TextDecoder().decode(bytes));
}

export async function openTerminalTab(hub: FakeHub, terminalId?: string) {
  const app = await openApp(hub, terminalId ? `/terminal?id=${terminalId}` : '/terminal');
  if (terminalId) {
    await screen.findByLabelText(/^Terminal on /);
    connectTo(terminalId);
  }
  return app;
}

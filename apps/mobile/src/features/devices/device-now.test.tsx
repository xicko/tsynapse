import type { Node } from '@tsynapse/api';
import { act, screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { createJob } from '@/testing/job-fixture';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();

const measuredAt = '2026-01-02T03:04:05Z';
const desk = createDevice({
  id: 'desk',
  os: 'linux',
  battery: { level: 61, charging: true, measuredAt },
});
const node: Node = {
  id: 'desk',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: ['terminal'],
  withheldCapabilities: [],
  connected: true,
  connectedAt: measuredAt,
};
const clean = createJob({
  name: 'Clean the build folder',
  kind: 'command',
  parameters: { command: { nodeId: 'desk', line: 'rm -r build' } },
});

const pass = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const inOrder = () =>
  screen
    .getAllByText(
      /^(Did not come back|Commands|Clean the build folder|Now and the last hour|Battery)$/,
    )
    .map(({ props }) => String(props.children));

test.each([
  {
    when: 'in time',
    after: 100,
    order: [
      'Did not come back',
      'Commands',
      'Clean the build folder',
      'Now and the last hour',
      'Battery',
    ],
  },
  {
    when: 'late',
    after: 900,
    order: [
      'Battery',
      'Did not come back',
      'Now and the last hour',
      'Commands',
      'Clean the build folder',
    ],
  },
])('what comes $when stands where it moves nothing', async ({ after, order }) => {
  const gate = createGate();
  const once =
    <Answer,>(answer: Answer) =>
    async () => {
      await gate.pass();
      return answer;
    };
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  hub.answer('get', '/devices/{deviceId}/vitals', { measuredAt, seconds: 3 });
  hub.answer('get', '/devices/{deviceId}/not-back', {
    items: [{ id: 'service:media', kind: 'service', name: 'media', windows: [], canStart: true }],
  });
  hub.answer('get', '/nodes', once({ items: [node] }));
  hub.answer('get', '/jobs', once({ items: [clean] }));
  await openApp(hub, '/devices/desk');
  await pass(after);
  expect(screen.queryByText('Commands')).not.toBeOnTheScreen();
  gate.open();
  await pass(500);
  expect(inOrder()).toEqual(order);
});

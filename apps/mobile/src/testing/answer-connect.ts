import type { FakeHub } from './fake-hub';

export function answerConnect(hub: FakeHub, hubId = 'hub-1') {
  hub.answer('get', '/settings', {
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: '2026-01-02T03:04:05Z',
  });
  hub.answer('get', '/me', {
    login: 'me@example.com',
    displayName: 'Me',
    deviceId: 'phone',
    deviceName: 'phone.example.ts.net',
    hubId,
  });
}

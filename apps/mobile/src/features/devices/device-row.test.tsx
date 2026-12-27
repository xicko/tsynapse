import { screen } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { useThemeStore } from '@/theme/theme-store';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';

import { DeviceRow } from './device-row';

const hub = installFakeHub();
const now = Date.parse('2026-01-02T03:04:05Z');
const measuredAt = '2026-01-02T03:00:05Z';
const readable = 4.5;

describe.each(['light', 'dark'] as const)('on the %s theme', (theme) => {
  test.each([
    ['an online device', true, { level: 82, charging: true, measuredAt }],
    ['an offline device', false, { level: 82, charging: false, measuredAt }],
    ['an offline device with a low battery', false, { level: 12, charging: false, measuredAt }],
    [
      'an offline device with an old reading',
      false,
      { level: 82, charging: false, measuredAt: '2025-12-02T03:04:05Z' },
    ],
  ])('every text of %s is readable', (_, online, battery) => {
    useThemeStore.setState({ theme });
    const device = createDevice({
      online,
      battery,
    });
    renderWithHub(hub, <DeviceRow device={device} usualOwner="another@example.com" now={now} />);
    const texts = paintedText(tamaguiConfig.themes[theme].background.val);
    expect(texts.map(({ text }) => text)).toEqual(
      expect.arrayContaining([
        'phone',
        `${battery.level}%`,
        expect.stringContaining('someone@example.com'),
      ]),
    );
    expect(texts.filter(({ contrast }) => contrast < readable)).toEqual([]);
  });
});

test.each([
  ['sleep', 'leaving', 'Going to sleep…'],
  ['shut-down', 'leaving', 'Shutting down…'],
  ['restart', 'gone', 'Restarting…'],
  ['sleep', 'gone', /^Asleep since \d/],
  ['shut-down', 'gone', /^Off since \d/],
] as const)('a computer after %s that is %s says so', (action, state, text) => {
  const powerChange = { action, state, forced: false, startedAt: measuredAt };
  const device = createDevice({ os: 'windows', online: state === 'leaving', powerChange });
  renderWithHub(hub, <DeviceRow device={device} usualOwner={undefined} now={now} />);
  expect(screen.getByText(text)).toBeOnTheScreen();
});

test('a computer that is being woken says so, and its animal stirs', () => {
  const lastWake = { startedAt: '2026-01-02T03:03:55Z', cameOnline: false, sure: true };
  const device = createDevice({ online: false, lastWake, config: { character: 'penguin' } });
  renderWithHub(hub, <DeviceRow device={device} usualOwner={undefined} now={now} />);
  expect(screen.getByText('Waking…')).toBeOnTheScreen();
  expect(screen.getByTestId('penguin waking', { includeHiddenElements: true })).toBeOnTheScreen();
});

test('a device that is in use says so before what it is', () => {
  const facts = { kind: 'laptop', model: 'Example Book' } as const;
  const device = createDevice({ os: 'macOS', facts, inUseSince: measuredAt });
  renderWithHub(hub, <DeviceRow device={device} usualOwner={undefined} now={now} />);
  expect(screen.getByText(/^In use now · Example Book/)).toBeOnTheScreen();
});

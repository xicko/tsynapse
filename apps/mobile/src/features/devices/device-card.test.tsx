import { tamaguiConfig } from '@tsynapse/ui';

import { useThemeStore } from '@/theme/theme-store';
import { createDevice } from '@/testing/device-fixture';
import { paintedText } from '@/testing/painted-text';
import { renderInApp } from '@/testing/render-in-app';

import { DeviceCard } from './device-card';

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
      current: true,
      config: { batterySyncEnabled: false },
    });
    renderInApp(<DeviceCard device={device} now={now} />);
    const texts = paintedText(tamaguiConfig.themes[theme].background.val);
    expect(texts.map(({ text }) => text)).toEqual(
      expect.arrayContaining([expect.stringMatching(/ago\)$/), 'Battery sync off', 'Control']),
    );
    expect(texts.filter(({ contrast }) => contrast < readable)).toEqual([]);
  });
});

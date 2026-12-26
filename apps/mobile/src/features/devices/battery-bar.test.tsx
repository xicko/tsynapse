import type { Battery } from '@tsynapse/api';
import { screen } from '@testing-library/react-native';

import { renderInApp } from '@/testing/render-in-app';

import { BatteryBar } from './battery-bar';

const now = Date.parse('2026-12-26T12:00:00Z');
const minutesAgo = (minutes: number) => new Date(now - minutes * 60_000).toISOString();

test.each<[Partial<Battery>, string]>([
  [{}, 'Measured 4 min ago'],
  [{ charging: true }, 'Charging · 4 min ago'],
  [{ charging: true, holding: true }, 'Plugged in, held at this level · 4 min ago'],
  [{ charging: true, measuredAt: minutesAgo(3 * 24 * 60) }, 'Measured 3 days ago'],
])('says what the battery does and how old the number is, %j', (battery, sentence) => {
  renderInApp(
    <BatteryBar
      battery={{ level: 62, charging: false, measuredAt: minutesAgo(4), ...battery }}
      now={now}
    />,
  );
  expect(screen.getByText('62%')).toBeOnTheScreen();
  expect(screen.getByText(sentence)).toBeOnTheScreen();
});

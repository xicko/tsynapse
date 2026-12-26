import { YStack } from 'tamagui';

import { LimitBars } from '@/features/agents/accounts/limit-bars';
import { DivisionBar } from '@/features/agents/load/division-bar';
import { Meter } from '@/features/agents/steering/meter';
import { RoomRing } from '@/features/agents/steering/room-ring';
import { BatteryBar } from '@/features/devices/battery-bar';
import { BatteryMark } from '@/features/devices/battery-mark';
import { ProgressBar } from '@/features/files/progress-bar';

import { ago, batteryWith, mockNow } from '../mock-parts';
import { InLine, State, type ShownProps, type SpecimenGroup } from '../specimen';

const hundred = 100;
const levels = [0, 14, 55, hundred];

const percentOf = (share: number) => Math.min(hundred, Math.round(share * hundred));

function Limits({ data }: ShownProps) {
  const limits = data.items.slice(0, 5).map(({ title }, index) => ({
    name: title,
    used: Math.min(1, data.share + index / 5),
    resetsAt: ago(-60 * (index + 2)),
  }));
  return <LimitBars account={{ limits, measuredAt: ago(2) }} now={mockNow} />;
}

function Meters({ data }: ShownProps) {
  return <Meter name={data.line} percent={percentOf(data.share)} note={data.text.slice(0, 120)} />;
}

function Progress({ data }: ShownProps) {
  const percent = percentOf(data.share);
  return (
    <YStack gap="$3">
      <ProgressBar label={data.line} percent={percent} />
      <State name="quiet">
        <ProgressBar label={data.line} percent={percent} quiet />
      </State>
      <State name="at its start and at its end">
        <ProgressBar label="Start" percent={0} />
        <ProgressBar label="End" percent={hundred} />
      </State>
    </YStack>
  );
}

function Division({ data }: ShownProps) {
  const agents = percentOf(data.share);
  const others = Math.min(hundred - agents, 25);
  const part = (percent: number) => ({ percent, shown: `${percent}%` });
  return (
    <DivisionBar
      title={data.labels[0] ?? ''}
      whole={`${data.count.toLocaleString('en')} GB`}
      division={{
        agents: part(agents),
        others: part(others),
        free: part(hundred - agents - others),
      }}
    />
  );
}

function RoomRings() {
  return (
    <InLine>
      {levels.map((level) => (
        <RoomRing key={level} percent={level} />
      ))}
    </InLine>
  );
}

function BatteryBars() {
  return (
    <YStack gap="$2">
      {levels.map((level) => (
        <BatteryBar key={level} battery={batteryWith(level)} now={mockNow} />
      ))}
      <BatteryBar battery={batteryWith(60, { charging: true })} now={mockNow} />
      <BatteryBar battery={batteryWith(80, { charging: true, holding: true })} now={mockNow} />
      <BatteryBar battery={batteryWith(60, { measuredAt: ago(9_000) })} now={mockNow} />
    </YStack>
  );
}

function BatteryMarks() {
  return (
    <InLine>
      {levels.map((level) => (
        <BatteryMark key={level} battery={batteryWith(level)} now={mockNow} />
      ))}
      <BatteryMark battery={batteryWith(60, { charging: true })} now={mockNow} />
      <BatteryMark battery={batteryWith(60, { measuredAt: ago(9_000) })} now={mockNow} />
    </InLine>
  );
}

export const charts: SpecimenGroup = {
  title: 'Bars and charts',
  specimens: [
    { name: 'LimitBars', of: 'agents', Shown: Limits },
    { name: 'Meter', of: 'agents', Shown: Meters },
    { name: 'DivisionBar', of: 'agents', Shown: Division },
    { name: 'RoomRing', of: 'agents', Shown: RoomRings },
    { name: 'ProgressBar', of: 'files', Shown: Progress },
    { name: 'BatteryBar', of: 'devices', Shown: BatteryBars },
    { name: 'BatteryMark', of: 'devices', Shown: BatteryMarks },
  ],
};

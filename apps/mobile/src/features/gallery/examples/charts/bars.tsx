import type { Battery } from '@tsynapse/api';
import { ProgressBar, scale, Text } from '@tsynapse/ui';
import { ProgressRing } from '@tsynapse/ui/show/progress-ring';
import { YStack } from 'tamagui';

import { Meter } from '@/components/meter';
import { LimitBars } from '@/features/agents/accounts/limit-bars';
import { DivisionBar } from '@/features/agents/load/division-bar';
import { RoomRing } from '@/features/agents/steering/room-ring';
import { BatteryBar } from '@/features/devices/battery-bar';
import { LevelMark } from '@/features/devices/battery-mark';
import { VitalWords } from '@/features/devices/vitals/vital-row';

import type { SomeExamples } from '../../catalog';
import { InLine, type ShownProps, State } from '../../example';
import { ago, mockNow } from '../../mock-parts';

function batteryWith(level: number, more: Partial<Battery> = {}): Battery {
  return { level, charging: false, measuredAt: ago(6), ...more };
}

const hundred = 100;

const levels = [0, 14, 55, 86, hundred];

const percentOf = (share: number) => Math.min(hundred, Math.round(share * hundred));

function Limits({ data }: ShownProps) {
  const limits = data.items.slice(0, 5).map(({ title }, index) => ({
    name: title,
    used: percentOf(data.share + index / 5),
    resetsAt: ago(-60 * (index + 2)),
  }));
  return <LimitBars account={{ limits, measuredAt: ago(2) }} now={mockNow} />;
}

function Meters({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      {[data.share, 0.86, 1].map((share) => (
        <Meter
          key={share}
          name={data.line}
          percent={percentOf(share)}
          note={data.text.slice(0, 120)}
          {...(share > data.share ? { warning: data.problem } : {})}
        />
      ))}
    </YStack>
  );
}

function Progress({ data }: ShownProps) {
  const percent = percentOf(data.share);
  return (
    <YStack gap="$3">
      <ProgressBar label={data.line} percent={percent} />
      <State name="quiet, success, thin">
        <ProgressBar percent={percent} tone="quiet" />
        <ProgressBar percent={percent} tone="success" />
        <ProgressBar percent={percent} tone="success" thin />
      </State>
      <State name="how much is used">
        {levels.map((level) => (
          <ProgressBar key={level} percent={level} tone="used" />
        ))}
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
    <YStack gap="$3">
      {levels.map((level) => (
        <BatteryBar key={level} battery={batteryWith(level)} now={mockNow} />
      ))}
      <BatteryBar battery={batteryWith(60, { charging: true })} now={mockNow} />
      <BatteryBar battery={batteryWith(80, { charging: true, holding: true })} now={mockNow} />
      <BatteryBar battery={batteryWith(60, { measuredAt: ago(9_000) })} now={mockNow} />
    </YStack>
  );
}

function LevelMarks() {
  return (
    <InLine>
      {levels.map((level) => (
        <LevelMark key={level} battery={batteryWith(level)} now={mockNow} />
      ))}
      <LevelMark battery={batteryWith(60, { charging: true })} now={mockNow} />
      <LevelMark battery={batteryWith(60, { measuredAt: ago(9_000) })} now={mockNow} />
    </InLine>
  );
}

const minutes = Array.from({ length: 60 }, (_, index) => 59 - index);

function VitalRows({ data }: ShownProps) {
  const swing = (minute: number) => (1 + Math.sin(minute / 6)) / 4;
  const history = {
    from: ago(60),
    until: ago(0),
    step: 60_000,
    items: minutes
      .filter((minute) => minute < 25 || minute > 35)
      .map((minute) => ({
        minute: ago(minute),
        processor: percentOf(swing(minute) + data.share / 2),
      })),
  };
  const line = { part: 'processor', history } as const;
  return (
    <YStack>
      <VitalWords icon="load" label="Processor" value={`${percentOf(data.share)}%`} line={line} />
      <VitalWords icon="memory" label={data.labels[0] ?? ''} value={data.line} line={line} />
      <VitalWords icon="heat" label="Temperature" value="Not available" isKnown={false} />
    </YStack>
  );
}

const whole = 100;

function Rings({ data }: ShownProps) {
  const percent = data.share * whole;
  return (
    <InLine>
      <ProgressRing size={scale.icon.large} percent={percent} label="Small" />
      <ProgressRing percent={percent} label="Usual" tone="success" />
      <ProgressRing size={scale.size[9]} percent={percent} label="With a number">
        <Text fontSize="$2" fontWeight="600">
          {`${Math.min(whole, Math.round(percent))} %`}
        </Text>
      </ProgressRing>
    </InLine>
  );
}

export const bars = {
  ProgressBar: {
    Shown: Progress,
    states: {
      disabled: 'it only shows',
      busy: () => <ProgressBar percent={undefined} label="Without a known end" />,
      error: 'the row around it says what went wrong',
      empty: () => <ProgressBar percent={0} label="Not begun" />,
    },
  },
  Meter: { Shown: Meters, states: 'only shows' },
  ProgressRing: {
    Shown: Rings,
    states: {
      disabled: 'it only shows',
      busy: () => <ProgressRing percent={undefined} label="Without a known end" />,
      error: () => <ProgressRing percent={whole} tone="danger" label="Stopped" />,
      empty: () => <ProgressRing percent={0} label="Not begun" />,
    },
  },
  DivisionBar: { Shown: Division, states: 'only shows' },
  LimitBars: { Shown: Limits, states: 'only shows' },
  RoomRing: { Shown: RoomRings, states: 'only shows' },
  BatteryBar: { Shown: BatteryBars, states: 'only shows' },
  LevelMark: { Shown: LevelMarks, states: 'only shows' },
  VitalRow: { Shown: VitalRows, states: 'only shows' },
} satisfies SomeExamples<'charts'>;

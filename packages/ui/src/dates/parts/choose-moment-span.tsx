import { t } from '@lingui/core/macro';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { ToggleButton } from '../../choices/toggle-button';
import { Button } from '../../components/button';
import { ChoiceGroup } from '../../components/choice-group';
import { FieldNote } from '../../components/field-note';
import { Swap } from '../../components/swap';
import { DayCalendar } from './day-calendar';
import { dayText, shortDay } from './day-text';
import { HoursAndMinutes } from './hours-and-minutes';
import { KeptRoom } from './kept-room';
import {
  clockIn,
  clockLimits,
  dayOf,
  limitsOf,
  momentSpanText,
  onDay,
  readMomentSpan,
  type End,
  type MomentSpan,
  type QuickSpan,
} from './moment-spans';
import { SpanEnds } from './span-ends';
import type { ChoosingProps } from './pick';
import type { Side } from './two-parts';
import { TypedValue, useTypedValue } from './typed-value';
import { asClock, type DayLimits } from './writings';

const wholeDay = t`Whole day`;

type ClockOfDayProps = {
  readonly label: string;
  readonly clock: string | undefined;
  readonly limits: DayLimits;
  readonly onChange: (clock: string | undefined) => void;
};

function outsideWords({ earliest, latest }: DayLimits) {
  return (clock: string): string | undefined => {
    if (earliest && clock < earliest) return t`Not before ${earliest}`;
    return latest && clock > latest ? t`Not after ${latest}` : undefined;
  };
}

function ClockOfDay({ label, clock, limits, onChange }: ClockOfDayProps) {
  const problemOf = outsideWords(limits);
  const typed = useTypedValue({
    writing: asClock,
    value: clock,
    canBeEmpty: true,
    problemOf,
    onChange,
  });
  const empty = () => {
    typed.forget();
    onChange(undefined);
  };
  return (
    <YStack gap="$3">
      <YStack>
        <XStack items="center" gap="$2">
          <TypedValue
            label={t`Write ${{ label: label.toLowerCase() }}`}
            text={typed.text}
            example={asClock.example}
            isWrong={typed.problem !== undefined}
            onType={typed.type}
            onLeave={typed.leave}
          />
          <Button look="outline" disabled={!clock} onPress={empty}>
            {wholeDay}
          </Button>
        </XStack>
        <FieldNote error={typed.problem} />
      </YStack>
      <HoursAndMinutes {...limits} label={label} value={clock} onChange={onChange} />
    </YStack>
  );
}

type ShortcutsProps = {
  readonly quick: readonly QuickSpan[];
  readonly chosen: string;
  readonly onChoose: (value: string) => void;
};

function Shortcuts({ quick, chosen, onChoose }: ShortcutsProps) {
  if (quick.length === 0) return null;
  return (
    <XStack role="group" aria-label={t`Shortcuts`} flexWrap="wrap" gap="$2">
      {quick.map(({ label, name, span }) => {
        const value = momentSpanText(span);
        return (
          <ToggleButton
            key={label}
            label={label}
            {...(name ? { name } : {})}
            value={value === chosen}
            px="$2"
            onChange={() => onChoose(value)}
          />
        );
      })}
    </XStack>
  );
}

type ChooseMomentSpanProps = ChoosingProps & {
  readonly startsAt: End;
  readonly quick: readonly QuickSpan[];
};

export function ChooseMomentSpan({
  label,
  value = '',
  request,
  startsAt,
  quick,
  onChange,
  onFinish,
}: ChooseMomentSpanProps) {
  const [end, setEnd] = useState(startsAt);
  const [side, setSide] = useState<Side>('first');
  const span = readMomentSpan(value) ?? {};
  const { from, until } = span;
  const moment = span[end];
  const limits = limitsOf(end, span, request.latest);
  const tell = (next: MomentSpan) => onChange(momentSpanText(next));
  const change = (next: string | undefined) => tell({ ...span, [end]: next });
  const choose = (next: End) => {
    setEnd(next);
    if (!span[next]) setSide('first');
  };
  const day = moment && dayOf(moment);
  const clock = moment && clockIn(moment);
  const name = end === 'from' ? t`${label}, from` : t`${label}, until`;
  return (
    <YStack gap="$3">
      <Shortcuts quick={quick} chosen={momentSpanText(span)} onChoose={onFinish} />
      <SpanEnds
        label={label}
        span={span}
        today={dayText(new Date())}
        active={end}
        onPress={choose}
        onEmpty={(emptied) => {
          tell({ ...span, [emptied]: undefined });
          if (emptied === end) setSide('first');
        }}
      />
      <ChoiceGroup
        label={name}
        labelShown={false}
        selected={side}
        choices={[
          { value: 'first', label: day ? shortDay(day) : t`Day` },
          { value: 'second', label: clock ?? t`Add a time`, disabled: !day },
        ]}
        onSelect={setSide}
      />
      <KeptRoom>
        <Swap quick at={`${end} ${side}`}>
          {day && side === 'second' ? (
            <ClockOfDay
              label={t`${name}, time`}
              clock={clock}
              limits={clockLimits(day, limits)}
              onChange={(next) => change(next ? `${day}T${next}` : day)}
            />
          ) : (
            <DayCalendar
              takesFocus
              label={name}
              value={day}
              span={from && until ? { first: dayOf(from), last: dayOf(until) } : undefined}
              earliest={limits.earliest && dayOf(limits.earliest)}
              latest={limits.latest && dayOf(limits.latest)}
              onChange={(next) => change(onDay(next, moment, limits))}
            />
          )}
        </Swap>
      </KeptRoom>
    </YStack>
  );
}

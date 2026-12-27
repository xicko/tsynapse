import { t } from '@lingui/core/macro';
import { YStack } from 'tamagui';

import { ChoiceGrid } from './choice-grid';
import { clockText, lastMinute, partsOfClock, twoDigits } from './clock-text';
import type { DayLimits } from './writings';
import { Text } from '../../components/text';

const hours = Array.from({ length: 24 }, (_, hour) => hour);
const minutes = Array.from({ length: 12 }, (_, step) => step * 5);

export type ClockProps = DayLimits & {
  readonly label: string;
  readonly value: string | undefined;
  readonly disabled?: boolean;
  readonly wholeHours?: boolean;
  readonly onChange: (time: string) => void;
};

type PartProps = {
  readonly name: string;
  readonly label: string;
  readonly values: readonly number[];
  readonly chosen: number | undefined;
  readonly isOff: (value: number) => boolean;
  readonly said: (value: number) => string;
  readonly onChoose: (value: number) => void;
};

function Part({ name, label, values, chosen, isOff, said, onChoose }: PartProps) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted" aria-hidden>
        {name}
      </Text>
      <ChoiceGrid
        label={`${label}, ${name.toLowerCase()}`}
        columns={6}
        chosen={chosen}
        choices={values.map((value) => ({
          value,
          text: twoDigits(value),
          said: said(value),
          disabled: isOff(value),
        }))}
        onChoose={onChoose}
      />
    </YStack>
  );
}

export function HoursAndMinutes({
  label,
  value,
  disabled = false,
  wholeHours = false,
  earliest = '00:00',
  latest = '23:59',
  onChange,
}: ClockProps) {
  const { hour, minute } = partsOfClock(value);
  const isOff = (first: string, last = first) => disabled || last < earliest || first > latest;
  const choose = (time: string) =>
    onChange(time < earliest ? earliest : time > latest ? latest : time);
  return (
    <YStack gap="$3">
      <Part
        name={t`Hour`}
        label={label}
        values={hours}
        chosen={hour}
        isOff={(one) =>
          isOff(clockText({ hour: one, minute: 0 }), clockText({ hour: one, minute: lastMinute }))
        }
        said={(one) => clockText({ hour: one, minute: minute ?? 0 })}
        onChoose={(one) => choose(clockText({ hour: one, minute: minute ?? 0 }))}
      />
      {wholeHours ? null : (
        <Part
          name={t`Minute`}
          label={label}
          values={minutes}
          chosen={minute}
          isOff={(one) => isOff(clockText({ hour: hour ?? 0, minute: one }))}
          said={(one) => t`${one} minutes past`}
          onChoose={(one) => choose(clockText({ hour: hour ?? 0, minute: one }))}
        />
      )}
    </YStack>
  );
}

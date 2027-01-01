import { t } from '@lingui/core/macro';
import { Timer } from '@tamagui/lucide-icons';

import { minutesInWords } from './spans';
import { ValueButton } from './value-button';

const spans = [15, 30, 60, 120, 240, 480, 1440];

type HowLongProps = {
  readonly minutes: number;
  readonly shown?: string;
  readonly disabled?: boolean;
  readonly onChange: (minutes: number) => void;
};

export function HowLong({ minutes, ...rest }: HowLongProps) {
  return (
    <ValueButton
      label={t`How long`}
      icon={Timer}
      value={minutes}
      offers={spans.map((span) => ({ value: span, label: minutesInWords(span) }))}
      {...rest}
    />
  );
}

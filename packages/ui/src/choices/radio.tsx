import type { ReactNode } from 'react';

import { ChoiceLine, type ChoiceWords } from '../components/choice-line';
import { RoundMark } from '../components/choice-mark';
import { RadioItem, type ChoiceValue } from '../components/radio-group';

export { RadioGroup } from '../components/radio-group';

type RadioProps = ChoiceWords & {
  readonly value: ChoiceValue;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly children?: ReactNode;
};

export function Radio({ value, busy = false, disabled = false, ...line }: RadioProps) {
  return (
    <RadioItem value={value} disabled={disabled}>
      {(attributes, chosen) => (
        <ChoiceLine
          {...attributes}
          {...line}
          mark={<RoundMark value={chosen} busy={busy && chosen} />}
        />
      )}
    </RadioItem>
  );
}

import { t } from '@lingui/core/macro';

import type { FieldWords } from '../components/field-frame';
import type { MenuItem } from '../menu/open-menu';
import { showMenu } from '../menu/show-menu';

import { PressedField } from './parts/pressed-field';

export type Offer<Value extends string> = Pick<
  MenuItem,
  'label' | 'detail' | 'icon' | 'blocked'
> & {
  readonly value: Value;
};

type SelectFieldProps<Value extends string> = FieldWords & {
  readonly value: Value | undefined;
  readonly offers: readonly Offer<Value>[];
  readonly nothing?: string;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (value: Value) => void;
};

export function SelectField<Value extends string>({
  value,
  offers,
  nothing = t`Choose one`,
  busy = false,
  disabled = false,
  onChange,
  ...words
}: SelectFieldProps<Value>) {
  const open = (pressed: object) =>
    showMenu(
      words.label,
      offers.map(({ value: own, ...offer }) => ({
        ...offer,
        name: own,
        chosen: own === value,
        run: () => {
          if (own !== value) onChange(own);
        },
      })),
      pressed,
    );
  return (
    <PressedField
      {...words}
      opens="menu"
      chosen={offers.find((offer) => offer.value === value)?.label ?? value}
      nothing={nothing}
      busy={busy}
      disabled={disabled}
      onOpen={open}
    />
  );
}

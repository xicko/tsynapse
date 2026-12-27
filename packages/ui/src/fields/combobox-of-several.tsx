import { t } from '@lingui/core/macro';
import { useState } from 'react';

import type { FieldWords } from '../components/field-frame';
import { SheetButton, SheetButtons } from '../components/sheet-buttons';

import { closeCombobox, openCombobox } from './combobox-sheet';
import { ChooseFromList } from './parts/choose-from-list';
import { nameOfListed, type ListedSource } from './parts/listed';
import { PressedField } from './parts/pressed-field';

type ListProps<Value extends string> = Pick<FieldWords, 'label'> & {
  readonly values: readonly Value[];
  readonly choices: ListedSource<Value>;
  readonly searchLabel?: string;
  readonly onChange: (values: readonly Value[]) => void;
};

type ComboboxOfSeveralProps<Value extends string> = FieldWords &
  ListProps<Value> & {
    readonly nothing?: string;
    readonly busy?: boolean;
    readonly disabled?: boolean;
  };

function SeveralFromList<Value extends string>({
  label,
  values,
  choices,
  searchLabel = t`Search`,
  onChange,
}: ListProps<Value>) {
  const [chosen, setChosen] = useState<readonly string[]>(values);
  const [atFirst] = useState(values);
  const change = (value: string) =>
    setChosen((before) =>
      before.includes(value) ? before.filter((one) => one !== value) : [...before, value],
    );
  return (
    <>
      <ChooseFromList
        several
        label={label}
        searchLabel={searchLabel}
        source={choices}
        atFirst={atFirst}
        chosen={chosen}
        onChoose={change}
      />
      <SheetButtons>
        <SheetButton icon="dismiss" onPress={() => void closeCombobox()}>{t`Cancel`}</SheetButton>
        <SheetButton
          look="primary"
          icon="agree"
          onPress={() => {
            onChange(chosen as readonly Value[]);
            void closeCombobox();
          }}
        >
          {t({ message: 'Done', context: 'a button that closes a list' })}
        </SheetButton>
      </SheetButtons>
    </>
  );
}

export function ComboboxOfSeveral<Value extends string>({
  hint,
  error,
  nothing = t`Choose some`,
  busy = false,
  disabled = false,
  ...list
}: ComboboxOfSeveralProps<Value>) {
  const { label, values, choices } = list;
  const names = values.map((value) => nameOfListed(choices, value)).join(', ');
  return (
    <PressedField
      label={label}
      hint={hint}
      error={error}
      opens="dialog"
      chosen={names || undefined}
      nothing={nothing}
      busy={busy}
      disabled={disabled}
      onOpen={() => openCombobox({ title: label, list: <SeveralFromList {...list} /> })}
    />
  );
}

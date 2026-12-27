import { useDirection } from '@tamagui/use-direction';
import { View, XStack } from 'tamagui';

import { Cell } from './cell';
import { stepOf, useKeysInGrid, type Step } from './keys-in-grid';

type GridChoice = {
  readonly value: number;
  readonly text: string;
  readonly said: string;
  readonly disabled?: boolean;
};

type ChoiceGridProps = {
  readonly label: string;
  readonly columns: number;
  readonly choices: readonly GridChoice[];
  readonly chosen: number | undefined;
  readonly marked?: number | undefined;
  readonly onChoose: (value: number) => void;
};

export function ChoiceGrid({ label, columns, choices, chosen, marked, onChoose }: ChoiceGridProps) {
  const direction = useDirection();
  const entry = Math.max(
    0,
    choices.findIndex(({ value }) => value === chosen),
  );
  const { keys } = useKeysInGrid(({ key }, grid) => {
    const step = stepOf(key, direction);
    if (!step) return false;
    const cells = [...(grid?.querySelectorAll<HTMLElement>('button') ?? [])];
    const from = cells.findIndex((cell) => cell === document.activeElement);
    const by = { before: -1, after: 1, above: -columns, below: columns } satisfies Record<
      Step,
      number
    >;
    cells[from + by[step]]?.focus();
    return true;
  });
  return (
    <XStack role="radiogroup" aria-label={label} flexWrap="wrap" {...keys}>
      {choices.map(({ value, text, said, disabled = false }, place) => (
        <View key={value} width={`${100 / columns}%`} p="$0.5">
          <Cell
            role="radio"
            text={text}
            said={said}
            chosen={value === chosen}
            marked={value === marked}
            disabled={disabled}
            inTabOrder={place === entry}
            onPress={() => onChoose(value)}
          />
        </View>
      ))}
    </XStack>
  );
}

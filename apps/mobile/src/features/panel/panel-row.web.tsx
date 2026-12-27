import { t } from '@lingui/core/macro';
import { Pin, PinOff, Trash2 } from '@tamagui/lucide-icons';
import { scale, Text } from '@tsynapse/ui';
import { memo, useEffect } from 'react';
import { styled, View, XStack, YStack } from 'tamagui';

import type { PanelEntry } from './panel-entries';
import { numberLabel, otherLabel } from './panel-keys';

const lastNumber = 9;

const Option = styled(XStack, {
  role: 'option',
  items: 'center',
  gap: '$2',
  height: '$8',
  px: '$3',
  rounded: '$3',
  cursor: 'pointer',
  variants: { chosen: { true: { bg: '$control' } } } as const,
});

const Tool = styled(View, {
  role: 'button',
  width: '$6',
  height: '$6',
  items: 'center',
  justify: 'center',
  rounded: '$3',
  cursor: 'pointer',
  hoverStyle: { bg: '$controlHover' },
  pressStyle: { bg: '$controlPress' },
});

const keepsTheField = {
  onMouseDown: (event: MouseEvent) => event.preventDefault(),
} as object;

export type PointerPlace = Pick<MouseEvent, 'screenX' | 'screenY'>;

export type RowActions = {
  readonly onPointer: (place: number, pointer: PointerPlace) => void;
  readonly onTake: (entry: PanelEntry) => void;
  readonly onPin: (entry: PanelEntry) => void;
  readonly onDelete: (entry: PanelEntry) => void;
};

type PanelRowProps = RowActions & {
  readonly entry: PanelEntry;
  readonly place: number;
  readonly chosen: boolean;
  readonly canPin: boolean;
};

export const optionIdOf = (place: number) => `panel-entry-${place}`;

type ToolsProps = Pick<PanelRowProps, 'entry' | 'canPin' | 'onPin' | 'onDelete'>;

function Tools({ entry, canPin, onPin, onDelete }: ToolsProps) {
  const pinLabel = entry.pin ? 'Remove the pin' : 'Pin';
  const Icon = entry.pin ? PinOff : Pin;
  const tool = (label: string, run: () => void) =>
    ({
      'aria-label': label,
      title: label,
      onPress: (event: { stopPropagation: () => void }) => {
        event.stopPropagation();
        run();
      },
    }) as object;
  return (
    <XStack mr="$-1.5">
      {canPin && !entry.isSensitive ? (
        <Tool {...tool(`${pinLabel} (${otherLabel('P')})`, () => onPin(entry))}>
          <Icon size={scale.icon.standard} color="$textMuted" />
        </Tool>
      ) : null}
      {entry.pin ? null : (
        <Tool {...tool('Delete', () => onDelete(entry))}>
          <Trash2 size="$icon.standard" color="$textMuted" />
        </Tool>
      )}
    </XStack>
  );
}

export const PanelRow = memo(function PanelRow(props: PanelRowProps) {
  const { entry, place, chosen, canPin, onPointer, onTake, onPin, onDelete } = props;
  const { line, facts, isSensitive } = entry;
  const name = isSensitive ? t`Hidden text` : line;

  useEffect(() => {
    if (chosen) document.getElementById(optionIdOf(place))?.scrollIntoView({ block: 'nearest' });
  }, [chosen, place]);

  return (
    <Option
      id={optionIdOf(place)}
      aria-selected={chosen}
      aria-label={`${name}, ${facts}`}
      chosen={chosen}
      onPress={() => onTake(entry)}
      {...keepsTheField}
      {...{ onMouseMove: (event: PointerPlace) => onPointer(place, event) }}
    >
      <YStack flex={1} minW={0}>
        <Text fontSize="$3" lineHeight="$2" numberOfLines={1}>
          {line}
        </Text>
        <Text fontSize="$2" lineHeight="$1" color="$textMuted" numberOfLines={1}>
          {facts}
        </Text>
      </YStack>
      <XStack shrink={0} width="$9" justify="flex-end">
        {chosen ? <Tools entry={entry} canPin={canPin} onPin={onPin} onDelete={onDelete} /> : null}
        {!chosen && place < lastNumber ? (
          <Text fontSize="$2" color="$textMuted" aria-hidden>
            {numberLabel(place)}
          </Text>
        ) : null}
      </XStack>
    </Option>
  );
});

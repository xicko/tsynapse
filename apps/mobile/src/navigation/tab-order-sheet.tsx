import { t } from '@lingui/core/macro';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  ChoiceGroup,
  Group,
  IconButton,
  InfoRow,
  motion,
  settleEasing,
  Text,
} from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import Animated, { LinearTransition } from 'react-native-reanimated';
import { XStack } from 'tamagui';

import { useTabOrderStore } from './tab-order-store';
import { tabNamed, type Tab } from './tabs';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'tab-order-sheet': SheetDefinition;
  }
}

const orders = [
  { value: 'use', label: t`By use` },
  { value: 'own', label: t`My own order` },
] as const;
const gliding = LinearTransition.duration(motion.standard).easing(settleEasing);

type PlaceRowProps = {
  readonly tab: Tab;
  readonly first: boolean;
  readonly last: boolean;
  readonly onMove: (by: -1 | 1) => void;
};

function PlaceRow({ tab: { name, title, icon }, first, last, onMove }: PlaceRowProps) {
  return (
    <InfoRow title={title} icon={icon}>
      {name === 'devices' ? (
        <Text fontSize="$2" color="$textMuted">
          {t`Always first`}
        </Text>
      ) : (
        <XStack mr="$-2">
          <IconButton
            label={t`Move ${title} forward`}
            icon={ChevronUp}
            disabled={first}
            onPress={() => onMove(-1)}
          />
          <IconButton
            label={t`Move ${title} back`}
            icon={ChevronDown}
            disabled={last}
            onPress={() => onMove(1)}
          />
        </XStack>
      )}
    </InfoRow>
  );
}

export function TabOrderSheet() {
  const order = useTabOrderStore((state) => state.order);
  const byUse = useTabOrderStore((state) => state.byUse);
  const move = useTabOrderStore((state) => state.move);
  const setByUse = useTabOrderStore((state) => state.setByUse);
  const places = order.flatMap((name) => tabNamed(name) ?? []);
  return (
    <BottomSheet id="tab-order-sheet" title={t`Bottom bar`}>
      <ChoiceGroup
        label={t`Order`}
        choices={orders}
        selected={byUse ? 'use' : 'own'}
        onSelect={(chosen) => setByUse(chosen === 'use', Date.now())}
        hint={
          byUse
            ? t`Most used first, sorted while you are away.`
            : t`The pages stay where you put them.`
        }
      />
      <Group>
        {places.map((tab, index) => (
          <Animated.View key={tab.name} layout={gliding}>
            <PlaceRow
              tab={tab}
              first={index <= 1}
              last={index === places.length - 1}
              onMove={(by) => move(tab.name, by)}
            />
          </Animated.View>
        ))}
      </Group>
    </BottomSheet>
  );
}

import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  ChoiceGroup,
  Group,
  IconButton,
  motion,
  scale,
  settleEasing,
} from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import Animated, { LinearTransition } from 'react-native-reanimated';
import { Text, XStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

import { useTabOrderStore } from './tab-order-store';
import { tabNamed, type Tab } from './tabs';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'tab-order-sheet': SheetDefinition;
  }
}

const orders = [
  { value: 'use', label: 'By use' },
  { value: 'own', label: 'My own order' },
] as const;
const gliding = LinearTransition.duration(motion.standard).easing(settleEasing);

type PlaceRowProps = {
  readonly tab: Tab;
  readonly first: boolean;
  readonly last: boolean;
  readonly onMove: (by: -1 | 1) => void;
};

function PlaceRow({ tab: { name, title, icon: Icon }, first, last, onMove }: PlaceRowProps) {
  return (
    <XStack
      items="center"
      gap="$3"
      minH="$row"
      pl="$4"
      pr="$2"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
      bg="$surface"
    >
      <Icon size={scale.icon.large} color="$textMuted" />
      <Text flex={1} fontSize="$3" fontWeight="500">
        {title}
      </Text>
      {name === 'devices' ? (
        <Text pr="$2" fontSize="$2" color="$textMuted">
          Always first
        </Text>
      ) : (
        <XStack>
          <IconButton
            label={`Move ${title} forward`}
            icon={ChevronUp}
            disabled={first}
            onPress={() => onMove(-1)}
          />
          <IconButton
            label={`Move ${title} back`}
            icon={ChevronDown}
            disabled={last}
            onPress={() => onMove(1)}
          />
        </XStack>
      )}
    </XStack>
  );
}

export function TabOrderSheet() {
  const order = useTabOrderStore((state) => state.order);
  const byUse = useTabOrderStore((state) => state.byUse);
  const move = useTabOrderStore((state) => state.move);
  const setByUse = useTabOrderStore((state) => state.setByUse);
  const places = order.flatMap((name) => tabNamed(name) ?? []);
  return (
    <BottomSheet id="tab-order-sheet" title="Bottom Bar">
      <SheetScroll>
        <ChoiceGroup
          label="Order"
          choices={orders}
          selected={byUse ? 'use' : 'own'}
          onSelect={(chosen) => setByUse(chosen === 'use', Date.now())}
          hint={
            byUse
              ? 'Most used first, sorted while you are away.'
              : 'The pages stay where you put them.'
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
      </SheetScroll>
    </BottomSheet>
  );
}

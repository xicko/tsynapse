import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { BottomSheet, Button, ChoiceGroup, Group, motion, settle } from '@tsynapse/ui';
import type { SheetDefinition } from 'react-native-actions-sheet';
import Animated, { Easing, LinearTransition } from 'react-native-reanimated';
import { Text, XStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

import { useTabOrder } from './tab-order-store';
import { tabNamed, type Tab } from './tabs';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'tab-order-sheet': SheetDefinition;
  }
}

const orders = [
  { value: 'use', label: 'By use' },
  { value: 'own', label: 'My own order' },
] as const;
const gliding = LinearTransition.duration(motion.standard).easing(Easing.bezier(...settle));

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
      minH={52}
      pl="$4"
      pr="$2"
      borderTopWidth={1}
      borderColor="$borderColor"
      bg="$surface"
    >
      <Icon size={20} color="$textMuted" />
      <Text flex={1} fontSize="$3" fontWeight="500">
        {title}
      </Text>
      {name === 'devices' ? (
        <Text pr="$2" fontSize="$2" color="$textMuted">
          Always first
        </Text>
      ) : (
        <XStack>
          <Button
            look="ghost"
            width={44}
            height={44}
            p={0}
            icon={ChevronUp}
            aria-label={`Move ${title} forward`}
            disabled={first}
            onPress={() => onMove(-1)}
          />
          <Button
            look="ghost"
            width={44}
            height={44}
            p={0}
            icon={ChevronDown}
            aria-label={`Move ${title} back`}
            disabled={last}
            onPress={() => onMove(1)}
          />
        </XStack>
      )}
    </XStack>
  );
}

export function TabOrderSheet() {
  const { order, byUse, move, setByUse } = useTabOrder();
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
              ? 'What you open most comes first. The order changes only after you were away from the app.'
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

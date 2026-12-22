import { palette } from '@tsynapse/ui';
import { Platform } from 'react-native';
import Animated, {
  LinearTransition,
  withTiming,
  type EntryAnimationsValues,
  type ExitAnimationsValues,
} from 'react-native-reanimated';
import { Text, View, YStack } from 'tamagui';

import type { Tab } from './tabs';

const duration = 300;

function growIn({ targetHeight }: EntryAnimationsValues) {
  'worklet';
  return {
    initialValues: { height: 0 },
    animations: { height: withTiming(targetHeight, { duration }) },
  };
}

function shrinkOut({ currentHeight }: ExitAnimationsValues) {
  'worklet';
  return {
    initialValues: { height: currentHeight },
    animations: { height: withTiming(0, { duration }) },
  };
}

const labelMotion = Platform.OS === 'web' ? {} : { entering: growIn, exiting: shrinkOut };

const reachable = Platform.OS === 'web' ? { tabIndex: 0 as const } : { accessible: true };

const AnimatedYStack = Animated.createAnimatedComponent(YStack);

const mostShown = 9;

function waitingText(count: number): string {
  return count === 1 ? '1 request waits' : `${count} requests wait`;
}

function WaitingBadge({ count }: { readonly count: number }) {
  if (count === 0) return null;
  return (
    <View
      position="absolute"
      t={-6}
      l={14}
      minW={18}
      height={18}
      px={4}
      rounded={9}
      items="center"
      justify="center"
      bg={palette.red[9]}
    >
      <Text fontSize={11} lineHeight={18} fontWeight="700" color={palette.gray[1]}>
        {count > mostShown ? `${mostShown}+` : count}
      </Text>
    </View>
  );
}

type TabItemProps = {
  readonly tab: Tab;
  readonly active: boolean;
  readonly waiting?: number;
  readonly onPress: () => void;
};

export function TabItem({
  tab: { title, icon: Icon },
  active,
  waiting = 0,
  onPress,
}: TabItemProps) {
  return (
    <AnimatedYStack
      layout={LinearTransition.duration(duration)}
      role="tab"
      aria-label={waiting > 0 ? `${title}, ${waitingText(waiting)}` : title}
      aria-selected={active}
      {...reachable}
      flex={1}
      minW={44}
      items="center"
      justify="center"
      py="$3"
      gap={4}
      cursor="pointer"
      pressStyle={{ opacity: 0.7 }}
      onPress={onPress}
    >
      <View>
        {active ? <Icon /> : <Icon strokeWidth={1.3} color="$color8" />}
        <WaitingBadge count={waiting} />
      </View>
      {active ? (
        <Animated.View {...labelMotion} style={{ overflow: 'hidden' }}>
          <Text fontSize={11} numberOfLines={1} text="center">
            {title}
          </Text>
        </Animated.View>
      ) : null}
    </AnimatedYStack>
  );
}

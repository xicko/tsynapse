import { Platform } from 'react-native';
import Animated, {
  LinearTransition,
  withTiming,
  type EntryAnimationsValues,
  type ExitAnimationsValues,
} from 'react-native-reanimated';
import { Text, YStack } from 'tamagui';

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

type TabItemProps = {
  readonly tab: Tab;
  readonly active: boolean;
  readonly onPress: () => void;
};

export function TabItem({ tab: { title, icon: Icon }, active, onPress }: TabItemProps) {
  return (
    <AnimatedYStack
      layout={LinearTransition.duration(duration)}
      role="tab"
      aria-label={title}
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
      {active ? <Icon /> : <Icon strokeWidth={1.3} color="$color8" />}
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

import { useReanimatedKeyboardAnimation } from 'react-native-keyboard-controller';
import { useAnimatedStyle } from 'react-native-reanimated';

const gap = 12;

export function useAboveKeyboard(restsAt: number) {
  const { height } = useReanimatedKeyboardAnimation();
  return useAnimatedStyle(() => ({
    transform: [{ translateY: Math.min(0, height.get() + restsAt - gap) }],
  }));
}

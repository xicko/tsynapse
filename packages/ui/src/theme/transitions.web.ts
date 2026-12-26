import { useReducedMotion } from 'react-native-reanimated';

import { inCss } from './in-css';

const nameInCss = (name: string) =>
  name.replaceAll(/[A-Z]/g, (letter) => `-${letter.toLowerCase()}`);

const useTransitions: typeof inCss.useAnimations = (movement) => {
  const isCalm = useReducedMotion();
  const { props } = movement;
  const named = (props.animateOnly as string[] | undefined) ?? [];
  const animateOnly = isCalm ? [] : named.map(nameInCss);
  return inCss.useAnimations({ ...movement, props: { ...props, animateOnly } });
};

export const transitions: typeof inCss = { ...inCss, useAnimations: useTransitions };

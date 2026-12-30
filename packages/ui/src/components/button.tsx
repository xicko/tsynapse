import {
  Children,
  cloneElement,
  createElement,
  isValidElement,
  type ComponentProps,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';
import { Platform } from 'react-native';
import { Button as BaseButton, Spinner, View } from 'tamagui';

import { hintFor } from '../hint/held-hint';
import { faded } from '../theme/faded';
import { hasLargeLetters, linesForLetters } from '../theme/letters';
import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';

import { ButtonWords, pictureScale, wordWeight } from './button-parts';
import { FadeIn } from './fade-in';
import { ToolbarStop } from './in-toolbar';
import { fullTarget, withoutPointer } from './pressable';

type BaseProps = ComponentProps<typeof BaseButton>;

const pressed = { scale: 0.97 } as const;

const withEdge = (borderColor: BaseProps['borderColor']) => ({
  borderColor,
  hoverStyle: { borderColor },
  pressStyle: { ...pressed, borderColor },
});

const aboveQuiet = scale.space['1.5'];
const roundQuiet = scale.radius[4];
const quietEdge = oneOff(aboveQuiet, 'an edge that nobody sees makes the button 44 high to touch');
const quietCorner = oneOff(
  `${roundQuiet}px ${roundQuiet + aboveQuiet}px`,
  'the edge takes its height away from the corner inside of it',
);

const reachOfQuiet: object =
  Platform.OS === 'web'
    ? {
        my: -aboveQuiet,
        borderTopWidth: quietEdge,
        borderBottomWidth: quietEdge,
        borderTopLeftRadius: quietCorner,
        borderTopRightRadius: quietCorner,
        borderBottomLeftRadius: quietCorner,
        borderBottomRightRadius: quietCorner,
        backgroundClip: 'padding-box',
      }
    : { hitSlop: scale.space[2] };

const looks = {
  primary: { theme: 'accent' },
  secondary: { theme: 'neutral' },
  selected: { theme: 'selected', ...withEdge('$borderColor') },
  ghost: { chromeless: true },
  outline: {
    chromeless: true,
    height: 'auto',
    minH: '$true',
    maxW: '100%',
    py: '$1',
    ...withEdge('$borderButton'),
  },
  quiet: {
    chromeless: true,
    height: 'auto',
    minH: Platform.OS === 'web' ? '$true' : '$6',
    maxW: '100%',
    px: '$2',
    py: '$1',
    space: '$1.5',
    hoverStyle: { bg: '$wash' },
    pressStyle: { ...pressed, bg: '$washPress' },
    ...reachOfQuiet,
  },
  danger: { theme: 'danger' },
} as const;

export type ButtonLook = keyof typeof looks;

export type ButtonProps = Omit<
  BaseProps,
  'variant' | 'theme' | 'themeInverse' | 'chromeless' | 'aria-busy' | 'aria-disabled' | 'children'
> & {
  readonly look?: ButtonLook;
  readonly busy?: boolean;
  readonly keepsFocus?: boolean;
  readonly children?: ReactNode;
};

export const upToTwoLines = { numberOfLines: 2, whiteSpace: 'normal', text: 'center' } as const;

export const inOneLineOrTwo = () => (hasLargeLetters() ? upToTwoLines : { numberOfLines: 1 });

function wordsOf({ look, fontWeight, textProps }: ButtonProps) {
  const mayBreak = look === 'outline' || hasLargeLetters();
  const words = { fontWeight, ...(mayBreak ? upToTwoLines : {}), ...textProps };
  const { numberOfLines: lines } = words;
  return typeof lines === 'number' ? { ...words, numberOfLines: linesForLetters(lines) } : words;
}

function hintOf({ children, 'aria-label': label }: ButtonProps): object {
  return label && !children ? hintFor(label) : {};
}

type IconProps = { readonly flexShrink?: number; readonly size?: number };

function steady(icon: unknown, look: IconProps = {}): ReactElement {
  const inFullSize = { ...look, flexShrink: 0 };
  if (isValidElement<IconProps>(icon)) return cloneElement(icon, inFullSize);
  return createElement(icon as ComponentType<IconProps>, inFullSize);
}

const ring = <Spinner aria-hidden size="small" color="$color" />;

function UnderRing({ children }: { readonly children: ReactNode }) {
  return (
    <View shrink={1} items="center" justify="center">
      <View opacity={0}>{children}</View>
      <View position="absolute">
        <FadeIn>{ring}</FadeIn>
      </View>
    </View>
  );
}

function BusyIcon({ icon, size }: { readonly icon: unknown; readonly size?: number }) {
  return (
    <View shrink={0}>
      <UnderRing>{steady(icon, size === undefined ? {} : { size })}</UnderRing>
    </View>
  );
}

function iconOf(icon: unknown, busy: boolean, isUnderRing: boolean): ReactElement | undefined {
  if (icon) return busy ? <BusyIcon icon={icon} /> : steady(icon);
  return busy && !isUnderRing ? ring : undefined;
}

const isText = (children: ReactNode) =>
  Children.toArray(children).every((child) => typeof child !== 'object');

function growingWithItsWords({ look, height = '$true', minH, children }: ButtonProps) {
  if (!hasLargeLetters() || look === 'quiet') return {};
  if (Children.count(children) === 0 || !isText(children)) return {};
  const least = height === 'auto' ? '$true' : height;
  return { height: 'auto', minH: minH ?? least, maxW: '100%', py: '$1' } as const;
}

function PlainButton({
  look = 'secondary',
  busy = false,
  disabled = false,
  keepsFocus = busy,
  icon,
  onPress,
  opacity,
  borderColor,
  fontWeight = wordWeight,
  textProps,
  children,
  ...rest
}: ButtonProps) {
  const off = busy || disabled;
  const staysReachable = off && keepsFocus && Platform.OS === 'web';
  const words = wordsOf({ look, fontWeight, textProps });
  const isUnderRing = busy && !icon && isText(children);
  return (
    <BaseButton
      animation="quick"
      animateOnly={['transform', 'opacity']}
      pressStyle={pressed}
      scaleIcon={pictureScale}
      {...fullTarget}
      {...looks[look]}
      {...(borderColor ? withEdge(borderColor) : {})}
      textProps={words}
      {...hintOf({ ...rest, children })}
      {...rest}
      {...growingWithItsWords({ ...rest, look, children })}
      icon={iconOf(icon, busy, isUnderRing)}
      opacity={disabled && !busy ? faded.off : (opacity ?? 1)}
      disabled={off && !staysReachable}
      {...(staysReachable ? withoutPointer : {})}
      aria-disabled={off}
      aria-busy={busy}
      onPress={off ? undefined : onPress}
    >
      {isUnderRing ? (
        <UnderRing>
          <ButtonWords {...words}>{children}</ButtonWords>
        </UnderRing>
      ) : (
        children
      )}
    </BaseButton>
  );
}

function ReachableButton(props: ButtonProps) {
  const { busy = false, disabled = false, keepsFocus = busy } = props;
  return (
    <ToolbarStop reachable={keepsFocus || !(busy || disabled)}>
      <PlainButton {...props} />
    </ToolbarStop>
  );
}

export const Button = Object.assign(ReachableButton, { Text: ButtonWords });

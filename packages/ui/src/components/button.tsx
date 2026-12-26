import {
  cloneElement,
  createElement,
  isValidElement,
  type ComponentProps,
  type ReactElement,
  type ReactNode,
} from 'react';
import { Platform } from 'react-native';
import { Button as BaseButton, Spinner, View } from 'tamagui';

import { FadeIn } from './fade-in';

const pressed = { scale: 0.97 } as const;

const looks = {
  primary: { theme: 'accent' },
  secondary: { theme: 'neutral' },
  selected: { theme: 'selected' },
  ghost: { chromeless: true },
  outline: {
    chromeless: true,
    height: 'auto',
    minH: '$true',
    maxW: '100%',
    py: '$1',
    borderColor: '$borderButton',
    hoverStyle: { borderColor: '$borderButton' },
    pressStyle: { ...pressed, borderColor: '$borderButton' },
  },
  danger: { theme: 'danger' },
} as const;

export type ButtonLook = keyof typeof looks;

type BaseProps = ComponentProps<typeof BaseButton>;

export type ButtonProps = Omit<
  BaseProps,
  'variant' | 'theme' | 'themeInverse' | 'chromeless' | 'aria-busy' | 'aria-disabled'
> & {
  readonly look?: ButtonLook;
  readonly busy?: boolean;
};

const dimmed = 0.45;
const upToTwoLines = { numberOfLines: 2, whiteSpace: 'normal', text: 'center' } as const;

function tooltipOf({ children, 'aria-label': label }: ButtonProps): object {
  return Platform.OS === 'web' && label && !children ? { title: label } : {};
}

type Icon = NonNullable<ButtonProps['icon']>;

function inFullSize(icon: Icon): Icon {
  const element = isValidElement(icon) ? icon : createElement(icon);
  return cloneElement(element as ReactElement<{ style?: object }>, { style: { flexShrink: 0 } });
}

type BusyCaptionProps = {
  readonly spinner: ReactNode;
  readonly wraps: boolean;
  readonly children: ReactNode;
};

function BusyCaption({ spinner, wraps, children }: BusyCaptionProps) {
  return (
    <View shrink={1} items="center" justify="center">
      <BaseButton.Text opacity={0} {...(wraps ? upToTwoLines : {})}>
        {children}
      </BaseButton.Text>
      <View position="absolute">
        <FadeIn>{spinner}</FadeIn>
      </View>
    </View>
  );
}

function PlainButton({
  look = 'secondary',
  busy = false,
  disabled = false,
  icon,
  onPress,
  opacity,
  children,
  ...rest
}: ButtonProps) {
  const off = busy || disabled;
  const wraps = look === 'outline';
  const isOver = busy && !icon && typeof children === 'string';
  const spinner = <Spinner size="small" color="$color" />;
  return (
    <BaseButton
      animation="quick"
      animateOnly={['transform', 'opacity']}
      pressStyle={pressed}
      {...looks[look]}
      {...(wraps ? { textProps: upToTwoLines } : {})}
      {...tooltipOf({ ...rest, children })}
      {...rest}
      {...(busy && !isOver ? { icon: spinner } : icon ? { icon: inFullSize(icon) } : {})}
      opacity={disabled && !busy ? dimmed : (opacity ?? 1)}
      disabled={off}
      aria-disabled={off}
      aria-busy={busy}
      onPress={off ? undefined : onPress}
    >
      {isOver ? (
        <BusyCaption spinner={spinner} wraps={wraps}>
          {children}
        </BusyCaption>
      ) : (
        children
      )}
    </BaseButton>
  );
}

export const Button = Object.assign(PlainButton, { Text: BaseButton.Text });

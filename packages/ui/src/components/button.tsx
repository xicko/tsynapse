import type { ComponentProps } from 'react';
import { Platform } from 'react-native';
import { Button as BaseButton, Spinner } from 'tamagui';

const looks = {
  primary: { theme: 'accent' },
  secondary: { theme: 'neutral' },
  selected: { theme: 'selected' },
  ghost: { chromeless: true },
  danger: { theme: 'danger' },
  dangerSoft: { theme: 'softDanger' },
  dangerGhost: { theme: 'softDanger', chromeless: true },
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

const pressed = { scale: 0.97 } as const;
const dimmed = 0.45;

function tooltipOf({ children, 'aria-label': label }: ButtonProps): object {
  return Platform.OS === 'web' && label && !children ? { title: label } : {};
}

function PlainButton({
  look = 'secondary',
  busy = false,
  disabled = false,
  icon,
  onPress,
  opacity,
  ...rest
}: ButtonProps) {
  const off = busy || disabled;
  return (
    <BaseButton
      animation="quick"
      animateOnly={['transform', 'opacity']}
      pressStyle={pressed}
      {...looks[look]}
      {...tooltipOf(rest)}
      {...rest}
      {...(busy ? { icon: <Spinner size="small" color="$color" /> } : icon ? { icon } : {})}
      opacity={disabled && !busy ? dimmed : (opacity ?? 1)}
      disabled={off}
      aria-disabled={off}
      aria-busy={busy}
      onPress={off ? undefined : onPress}
    />
  );
}

export const Button = Object.assign(PlainButton, { Text: BaseButton.Text });

import { ExternalLink } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Linking, Platform } from 'react-native';
import { styled, View, XStack } from 'tamagui';

import { orNoName } from '../components/name-parts';
import { offLook } from '../components/pressable';
import { TextPart } from '../components/text';
import { faded } from '../theme/faded';
import { focusRingOutside } from '../theme/focus-ring';

import { Waiting } from './waiting';

const onWeb = Platform.OS === 'web';
const opened = /^(https?:\/\/|mailto:|tel:)/iu;
const ofTheApp = /^\/(?!\/)/u;

export const isSafeAddress = (address: string): boolean =>
  opened.test(address) || ofTheApp.test(address);

const LinkText = styled(TextPart, {
  role: 'link',
  cursor: 'pointer',
  textDecorationLine: 'underline',
  hoverStyle: { opacity: faded.hovered },
  pressStyle: { opacity: faded.pressed },
  focusVisibleStyle: focusRingOutside,
});

type PressOnWeb = {
  readonly metaKey?: boolean;
  readonly ctrlKey?: boolean;
  readonly shiftKey?: boolean;
  readonly preventDefault: () => void;
};

const opensElsewhere = ({ metaKey, ctrlKey, shiftKey }: PressOnWeb) =>
  metaKey === true || ctrlKey === true || shiftKey === true;

type LinkProps = (
  | { readonly children: string; readonly inText?: boolean }
  | { readonly children: ReactNode; readonly inText: true }
) & {
  readonly tone?: 'info' | 'accent';
  readonly external?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
} & (
    | { readonly to: string; readonly onPress?: () => void }
    | { readonly to?: undefined; readonly onPress: () => void }
  );

function onWebOnly(address: string | undefined, external: boolean, onPress?: () => void): object {
  const press = (event: PressOnWeb) => {
    if (!onPress || (address && opensElsewhere(event))) return;
    event.preventDefault();
    onPress();
  };
  if (address) {
    const elsewhere = external ? { target: '_blank', rel: 'noopener noreferrer' } : {};
    return { tag: 'a', href: address, onPress: press, ...elsewhere };
  }
  const key = (event: PressOnWeb & { readonly key: string }) => {
    if (event.key === 'Enter') press(event);
  };
  return { tabIndex: 0, onPress: press, onKeyDown: key };
}

function onPhoneOnly(address: string | undefined, onPress?: () => void): object {
  return { onPress: onPress ?? (address ? () => void Linking.openURL(address) : undefined) };
}

export function Link({
  children,
  to,
  onPress,
  inText = false,
  tone = 'info',
  external = false,
  busy = false,
  disabled = false,
}: LinkProps) {
  const address = to && isSafeAddress(to) ? to : undefined;
  const off = disabled || busy || (!address && !onPress);
  const opens = onWeb ? onWebOnly(address, external, onPress) : onPhoneOnly(address, onPress);
  const words = typeof children === 'string' ? orNoName(children) : children;
  const text = (
    <LinkText
      color={tone === 'info' ? '$infoText' : '$accentText'}
      aria-disabled={off}
      aria-busy={busy}
      {...(inText ? {} : { shrink: 1, minW: 0, fontSize: '$3', lineHeight: '$3', py: '$4' })}
      {...offLook(off && !busy)}
      {...(off ? {} : opens)}
    >
      {words}
    </LinkText>
  );
  if (inText) return text;
  return (
    <XStack items="center" gap="$2" minH="$8" maxW="100%">
      {text}
      {busy ? (
        <Waiting />
      ) : external ? (
        <View aria-hidden shrink={0}>
          <ExternalLink size="$icon.small" color="$infoText" />
        </View>
      ) : null}
    </XStack>
  );
}

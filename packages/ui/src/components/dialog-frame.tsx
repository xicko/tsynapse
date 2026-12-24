import { useEffect, useRef, type ReactNode } from 'react';
import { Pressable, StyleSheet } from 'react-native';
import { View, YStack } from 'tamagui';

import { SmoothHeight } from './reveal';
import { useTypedField } from './use-typed-field';

const widths = { dialog: 480, wide: 640, panel: 420 } as const;

export type DialogForm = keyof typeof widths;

const centred = { items: 'center', justify: 'center', p: '$4' } as const;
const atTheSide = { items: 'flex-end' } as const;
const card = { maxH: '90%', rounded: '$4', borderWidth: 1 } as const;
const side = { height: '100%', borderLeftWidth: 1 } as const;

type DialogFrameProps = {
  readonly form: DialogForm;
  readonly backdropId: string;
  readonly header: ReactNode;
  readonly children: ReactNode;
  readonly onClose: () => void;
};

function useFocusInside() {
  const body = useRef<HTMLElement>(null);
  useEffect(() => {
    const field = body.current?.querySelector<HTMLElement>('input, textarea');
    (field ?? body.current?.querySelector<HTMLElement>('button, [tabindex="0"]'))?.focus();
  }, []);
  return body;
}

export function DialogFrame({ form, backdropId, header, children, onClose }: DialogFrameProps) {
  const body = useFocusInside();
  const typedField = useTypedField(body);
  const panel = form === 'panel';
  return (
    <View height="100%" {...(panel ? atTheSide : centred)}>
      <Pressable
        testID={backdropId}
        aria-hidden
        tabIndex={-1}
        style={[StyleSheet.absoluteFill, styles.backdrop]}
        onPress={() => {
          const field = typedField();
          if (field) field.focus();
          else onClose();
        }}
      />
      <YStack
        animation="quick"
        enterStyle={{ opacity: 0 }}
        opacity={1}
        width="100%"
        maxW={widths[form]}
        bg="$raised"
        borderColor="$borderColor"
        overflow="hidden"
        {...(panel ? side : card)}
      >
        <View px="$4" pt="$3">
          {header}
        </View>
        <YStack ref={body as never} shrink={1} minH={0} style={{ overflow: 'auto' as never }}>
          <YStack shrink={0} overflow="hidden">
            <SmoothHeight>
              <YStack gap="$4" px="$4" pt="$3" pb="$4">
                {children}
              </YStack>
            </SmoothHeight>
          </YStack>
        </YStack>
      </YStack>
    </View>
  );
}

const styles = StyleSheet.create({ backdrop: { cursor: 'auto' } });

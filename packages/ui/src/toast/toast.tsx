import { useEffect } from 'react';
import { TouchableOpacity } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import Toast, {
  type ToastConfig,
  type ToastConfigParams,
  type ToastShowParams,
} from 'react-native-toast-message';
import { Text, View, YStack } from 'tamagui';

import { tones, white } from '../theme/palette';

type ToastTone = 'info' | 'error';

type ToastRequest = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: ToastTone;
};

export const toastColors = {
  text: white,
  info: tones.light.accent.solid,
  error: tones.light.danger.solid,
} as const;

function ToastCard({
  tone,
  text1,
  text2,
  hide,
}: ToastConfigParams<unknown> & { readonly tone: ToastTone }) {
  const insets = useSafeAreaInsets();
  return (
    <View
      pointerEvents="box-none"
      width="100%"
      items="center"
      mt={insets.top ? insets.top / 2 : 12}
    >
      <TouchableOpacity
        activeOpacity={0.8}
        focusable={false}
        onPress={() => hide()}
        style={{ width: '100%', maxWidth: 560, alignItems: 'center' }}
      >
        <YStack role="alert" width="92%" bg={toastColors[tone]} rounded={8} px={16} py={14} gap={4}>
          <Text fontWeight="500" fontSize={16} letterSpacing={0.2} color={toastColors.text}>
            {text1}
          </Text>
          {text2 ? (
            <Text fontSize={14} color={toastColors.text}>
              {text2}
            </Text>
          ) : null}
        </YStack>
      </TouchableOpacity>
    </View>
  );
}

const config: ToastConfig = {
  info: (parameters) => <ToastCard {...parameters} tone="info" />,
  error: (parameters) => <ToastCard {...parameters} tone="error" />,
};

const withoutEntrance = { enter: { type: 'timing', duration: 0 } } as const;

let shown: ToastRequest | undefined;

function present({ title, message, tone = 'info' }: ToastRequest, options: ToastShowParams = {}) {
  Toast.show({
    ...options,
    type: tone,
    text1: title,
    ...(message ? { text2: message } : {}),
    position: 'top',
    swipeable: true,
    onHide: () => {
      shown = undefined;
    },
  });
}

export function ToastHost() {
  return <Toast config={config} position="top" />;
}

export function SheetToastHost() {
  useEffect(
    () => () => {
      if (shown) present(shown, { animationConfig: withoutEntrance });
    },
    [],
  );
  return <ToastHost />;
}

export function showToast(request: ToastRequest) {
  shown = request;
  present(request);
}

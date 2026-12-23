import { CircleAlert, CircleCheck } from '@tamagui/lucide-icons';
import { useEffect } from 'react';
import { TouchableOpacity } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import Toast, {
  type ToastConfig,
  type ToastConfigParams,
  type ToastShowParams,
} from 'react-native-toast-message';
import { Text, View, XStack, YStack } from 'tamagui';

type ToastTone = 'info' | 'error';

type ToastRequest = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: ToastTone;
};

const looks = {
  info: { icon: CircleCheck, color: '$accentText' },
  error: { icon: CircleAlert, color: '$dangerText' },
} as const;

const shownFor = { info: 2_500, error: 6_000 } as const;
const aboveTabs = 88;

function ToastCard({
  tone,
  text1,
  text2,
  hide,
}: ToastConfigParams<unknown> & { readonly tone: ToastTone }) {
  const { icon: Icon, color } = looks[tone];
  return (
    <View pointerEvents="box-none" width="100%" items="center">
      <TouchableOpacity
        activeOpacity={0.8}
        focusable={false}
        onPress={() => hide()}
        style={{ width: '100%', maxWidth: 480, alignItems: 'center' }}
      >
        <XStack
          role="alert"
          width="92%"
          items="center"
          gap="$3"
          px="$4"
          py="$3"
          bg="$raised"
          rounded="$5"
          borderWidth={1}
          borderColor="$borderColor"
          boxShadow="0 8px 24px rgba(0, 0, 0, 0.24)"
        >
          <Icon size={20} color={color} />
          <YStack flex={1} minW={0} gap="$0.5">
            <Text fontWeight="600" fontSize="$3">
              {text1}
            </Text>
            {text2 ? (
              <Text fontSize="$2" color="$textMuted">
                {text2}
              </Text>
            ) : null}
          </YStack>
        </XStack>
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
    visibilityTime: shownFor[tone],
    position: 'bottom',
    swipeable: true,
    onHide: () => {
      shown = undefined;
    },
  });
}

export function ToastHost() {
  const { bottom } = useSafeAreaInsets();
  return <Toast config={config} position="bottom" bottomOffset={bottom + aboveTabs} />;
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

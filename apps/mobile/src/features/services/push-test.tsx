import { useMutation } from '@tanstack/react-query';
import { Reveal, Row, Text } from '@tsynapse/ui';
import { View } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { Hint } from './service-rows';

const taken =
  'Firebase took the message. If it does not appear within a minute, look whether Android silences this app.';

export function usePushTest() {
  const { api } = useHub();
  return useMutation({
    mutationFn: async () => {
      const { deviceId } = await unwrap(api.GET('/me'));
      await api.POST('/devices/{deviceId}/push-tests', { params: { path: { deviceId } } });
    },
  });
}

type PushTest = ReturnType<typeof usePushTest>;

type PushTestRowProps = { readonly test: PushTest; readonly last: string | undefined };

export function PushTestRow({ test, last }: PushTestRowProps) {
  return (
    <Row
      title="Send a test"
      icon="send"
      label={['Send a test', last && `last message ${last}`].filter(Boolean).join(', ')}
      busy={test.isPending}
      trailing={
        last ? (
          <Text fontSize="$2" color="$textMuted">
            Last: {last}
          </Text>
        ) : null
      }
      onPress={() => test.mutate()}
    />
  );
}

export function PushTestAnswer({ test: { error, isSuccess } }: { readonly test: PushTest }) {
  return (
    <Reveal open={isSuccess || error !== null}>
      <View role={error ? 'alert' : 'status'}>
        <Hint>{error ? failureMessage(error) : taken}</Hint>
      </View>
    </Reveal>
  );
}

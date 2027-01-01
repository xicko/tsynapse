import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Button, Card, FadeIn, scale, Spoken, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { View, XStack, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { useOffline } from '@/hub/use-offline';
import { useNow } from '@/time/use-now';

import { ObstacleLine } from '../obstacle-line';
import { explain, wayOutOf } from '../obstacles';

import type { ConnectionState } from './screen-connection';

type Action = { readonly label: string; readonly onPress: () => void };

type ScreenNoticeProps = {
  readonly device: Device;
  readonly state: ConnectionState;
  readonly isUnable: boolean;
  readonly onRetry: () => void;
  readonly onLeave: () => void;
};

type NoticeProps = {
  readonly title: string;
  readonly message?: string;
  readonly actions?: readonly Action[];
};

const inFront = { position: 'absolute', t: 0, r: 0, b: 0, l: 0 } as const;

function Notice({ title, message, actions = [] }: NoticeProps) {
  return (
    <Spoken role="status" gap="$2">
      <Text fontWeight="600">{title}</Text>
      {message ? (
        <Text fontSize="$2" color="$textMuted">
          {message}
        </Text>
      ) : null}
      {actions.length > 0 ? (
        <XStack gap="$2" flexWrap="wrap">
          {actions.map(({ label, onPress }, index) => (
            <Button
              key={label}
              look={index === 0 ? 'secondary' : 'outline'}
              height="$true"
              onPress={onPress}
            >
              {label}
            </Button>
          ))}
        </XStack>
      ) : null}
    </Spoken>
  );
}

function NoticeOf({ device, state, isUnable, onRetry, onLeave }: ScreenNoticeProps) {
  const isOffline = useOffline();
  const now = useNow();
  const { api } = useHub();
  const leave = { label: t`Leave`, onPress: onLeave };
  if (isUnable) {
    return (
      <Notice
        title={t`This app cannot show video here`}
        message={t`Update the system, or open tsynapse in another browser.`}
        actions={[leave]}
      />
    );
  }
  switch (state.kind) {
    case 'failed':
      return (
        <YStack gap="$2">
          <ObstacleLine
            text={explain(state.error, device, now)}
            wayOut={wayOutOf(state.error, device, api, onRetry)}
          />
          <Button look="outline" onPress={onRetry}>
            {t`Try again`}
          </Button>
        </YStack>
      );
    case 'taken':
      return (
        <Notice
          title={t`Open somewhere else`}
          message={t`Another window or device shows this screen now.`}
          actions={[{ label: t`Take it back`, onPress: onRetry }, leave]}
        />
      );
    case 'waiting':
      return (
        <Notice
          title={isOffline ? t`This device is offline` : t`Connection lost, trying again…`}
          message={t`What you press now is not sent.`}
          actions={[{ label: t`Try now`, onPress: onRetry }]}
        />
      );
    case 'idle':
    case 'opening':
    case 'live':
      return <Waiting label={t`Connecting to ${{ phone: device.displayName }}…`} />;
  }
}

export function ScreenNotice(props: ScreenNoticeProps) {
  return (
    <View {...inFront} items="center" justify="center" p="$4" pointerEvents="box-none">
      <FadeIn
        after={props.state.kind === 'opening' ? 150 : 0}
        style={{ maxWidth: scale.width.narrow }}
      >
        <Card>
          <NoticeOf {...props} />
        </Card>
      </FadeIn>
    </View>
  );
}

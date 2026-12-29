import { plural, t } from '@lingui/core/macro';
import type { UnopenedKind } from '@tsynapse/api';
import { Ban, Bell, BellOff, Ellipsis, Settings } from '@tamagui/lucide-icons';
import {
  Button,
  endGoesBelow,
  EmptyState,
  Group,
  IconButton,
  showMenu,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { ScrollView, XStack, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { openScreen } from '@/features/services/open-screen';
import { useThisDevice } from '@/features/settings/use-this-device';
import { QueryView } from '@/queries/query-view';

import { AppIcon } from './app-icon';
import { appNameOf } from './notification-text';
import { keyOfKind, nameOfKind, useUnopened, useUnopenedChoices } from './unopened-queries';

const mostDevices = 2;
const timesTheLeastText = 3;

function countsOf({ came, rang, swiped }: UnopenedKind): string {
  return [
    plural(came, { one: 'Came # time', other: 'Came # times' }),
    rang > 0 && plural(rang, { one: 'rang # time', other: 'rang # times' }),
    swiped > 0 && plural(swiped, { one: 'swiped away # time', other: 'swiped away # times' }),
  ]
    .filter(Boolean)
    .join(', ');
}

function settingsOf({ appId, channelId = '', deviceIds, withText }: UnopenedKind, here?: string) {
  const services = tsynapseNative.services;
  if (!services || withText || !here || !deviceIds.includes(here)) return [];
  return [
    {
      name: 'settings',
      label: t`Silence it on this phone`,
      detail: t`Opens its page in the settings of Android.`,
      icon: Settings,
      run: () => openScreen(() => services.openKindSettings(appId, channelId)),
    },
  ];
}

type KindRowProps = {
  readonly kind: UnopenedKind;
  readonly days: number;
  readonly where: string;
  readonly here: string | undefined;
  readonly choices: ReturnType<typeof useUnopenedChoices>;
};

function KindRow({ kind, days, where, here, choices }: KindRowProps) {
  const name = nameOfKind(kind);
  const app = appNameOf(kind);
  const key = keyOfKind(kind);
  const { came } = kind;
  const text = textBeforeAnEnd();
  const block = () =>
    choices.block(key, t`${name} is blocked. It came ${came} times in ${days} days.`);
  const others = [
    {
      name: 'collect',
      label: t`Only collect`,
      detail: t`It stays in the list, and no other device shows a message for it.`,
      icon: BellOff,
      run: () => choices.collect(key, t`${name} is only collected`),
    },
    ...settingsOf(kind, here),
    {
      name: 'keep',
      label: t`I want these`,
      detail: t`This list does not name it again.`,
      icon: Bell,
      run: () => choices.keep(key, t`${name} stays as it is`),
    },
  ];
  return (
    <LinedRow items="flex-start" py="$3">
      <AppIcon name={app} url={kind.iconUrl} />
      <XStack {...endGoesBelow} flex={1} minW={0} items="center" gap="$2">
        <YStack {...text} flexBasis={text.flexBasis * timesTheLeastText} gap="$0.5">
          <Text fontWeight="600">{name}</Text>
          <Text fontSize="$2" color="$textMuted">
            {[name === app || !kind.channelId ? undefined : app, where].filter(Boolean).join(' · ')}
          </Text>
          <Text fontSize="$2">{countsOf(kind)}</Text>
          {kind.example ? (
            <Text fontSize="$2" color="$textMuted" numberOfLines={2}>
              {kind.example}
            </Text>
          ) : null}
        </YStack>
        <XStack items="center" gap="$1">
          <Button look="outline" icon={Ban} aria-label={t`Block ${name}`} onPress={block}>
            {t`Block`}
          </Button>
          <IconButton
            label={t`More for ${name}`}
            icon={Ellipsis}
            onPress={(pressed) => showMenu(name, others, pressed)}
          />
        </XStack>
      </XStack>
    </LinedRow>
  );
}

export function UnopenedScreen() {
  const { nameOf } = useTailnetDevices();
  const choices = useUnopenedChoices();
  const { data: device } = useThisDevice();
  const whereOf = (deviceIds: readonly string[]) =>
    deviceIds.length > mostDevices
      ? plural(deviceIds.length, { one: '# device', other: '# devices' })
      : deviceIds.map(nameOf).join(', ');
  return (
    <QueryView
      query={useUnopened()}
      loading={t`Counting…`}
      shape={
        <PageColumn kind="list" pt={pageEdge}>
          <SkeletonGroup rows={4} end={80} />
        </PageColumn>
      }
      failed={t`Could not count the notifications`}
    >
      {({ days, items }) => {
        const shown = items.filter((kind) => !choices.isGone(kind));
        if (shown.length === 0) {
          return (
            <EmptyState
              title={t`Nothing comes often without being opened`}
              message={t`A kind of notification appears here when it came at least 5 times and nobody opened one of them.`}
            />
          );
        }
        return (
          <ScrollView bg="$background">
            <PageColumn kind="list" pt={pageEdge} pb={spaceBelow} gap="$4">
              <Text px="$1" color="$textMuted">
                {plural(days, {
                  one: 'Since yesterday, nobody opened one of these.',
                  other: 'In the last # days, nobody opened one of these.',
                })}
              </Text>
              <Group>
                {shown.map((kind) => (
                  <KindRow
                    key={keyOfKind(kind)}
                    kind={kind}
                    days={days}
                    where={whereOf(kind.deviceIds)}
                    here={device?.deviceId}
                    choices={choices}
                  />
                ))}
              </Group>
              <Text px="$1" fontSize="$2" color="$textMuted">
                {t`Codes, calls, alarms, chats, and what is about money are never listed.`}
              </Text>
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}

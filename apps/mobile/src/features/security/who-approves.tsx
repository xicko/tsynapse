import { plural, t } from '@lingui/core/macro';
import type { Approvers } from '@tsynapse/api';
import { Group, Reveal, Row, Section, SmoothHeight, SwitchRow, Text } from '@tsynapse/ui';
import { LoadingShape, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { router } from 'expo-router';
import { View, YStack } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { useOpenConsents } from '@/features/consents/consent-queries';
import { useApproversQuery } from '@/features/approvers/use-approvers';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';
import { isMissing } from '@/hub/is-missing';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

function inWords({ because, items, refusal }: Approvers, computersMay: boolean): string {
  const names = items.map(({ name }) => name).join(', ');
  if (because === 'hub') return t`The settings of the hub name the devices that approve.`;
  if (computersMay) return t`Your phones and computers approve what agents ask for.`;
  if (because === 'no-phone') {
    return t`Your computers approve what agents ask for, until you open tsynapse on a phone.`;
  }
  return names ? t`Only your phone approves what agents ask for: ${names}.` : (refusal ?? '');
}

function AskedByComputers() {
  const now = useNow();
  const query = useOpenConsents();
  useTellMissing(query, t`requests of computers`);
  const items = query.data?.items ?? [];
  const requests = items.length;
  return (
    <LatePart
      isHere={requests > 0}
      label={t`Needs your answer`}
      detail={plural(requests, { one: 'Show # request', other: 'Show # requests' })}
      icon="computer"
      inGap="$2"
    >
      <Group>
        {items.map(({ id, says, deviceName, state, expiresAt }) => (
          <Row
            key={id}
            title={says}
            detail={
              state === 'allowed'
                ? t`${deviceName} may do this until ${{ time: clockTime(expiresAt, now) }}`
                : t`Asked by ${deviceName}`
            }
            icon="computer"
            onPress={() =>
              router.push({ pathname: '/consents/[consentId]', params: { consentId: id } })
            }
          />
        ))}
      </Group>
    </LatePart>
  );
}

function MayComputers({ approvers }: { readonly approvers: Approvers }) {
  const { settings, unsaved, waits } = useSettings();
  const { mutate } = useChangeSettings();
  const computersMay = settings?.computersApprove ?? false;
  const mayTurnOn =
    approvers.because === 'phone' && approvers.mayApprove && !approvers.trustRefusal;
  return (
    <YStack gap="$2">
      <Text px="$1">{inWords(approvers, computersMay)}</Text>
      <Reveal open={computersMay || mayTurnOn} inGap="$2">
        <Group>
          <SwitchRow
            label={t`Computers may approve, too`}
            icon="computer"
            hint={t`Agents could approve, too`}
            value={computersMay}
            {...switchState(unsaved.computersApprove !== undefined, waits)}
            onChange={(computersApprove) => mutate({ computersApprove })}
          />
        </Group>
      </Reveal>
    </YStack>
  );
}

function PlaceOfApprovers() {
  return (
    <LoadingShape label={t`Loading who approves…`}>
      <YStack gap="$2">
        <View px="$1">
          <SkeletonText lines={2} />
        </View>
        <SkeletonGroup rows={1} icon />
      </YStack>
    </LoadingShape>
  );
}

type WhatIsKnownProps = {
  readonly approvers: Approvers | undefined;
  readonly isUnknown: boolean;
};

function WhatIsKnown({ approvers, isUnknown }: WhatIsKnownProps) {
  if (approvers) return <MayComputers approvers={approvers} />;
  if (!isUnknown) return <PlaceOfApprovers />;
  return <Text px="$1" color="$textMuted">{t`Could not load who approves.`}</Text>;
}

export function WhoApproves() {
  const query = useApproversQuery();
  useTellMissing(query, t`who approves`);
  const { data: approvers, error } = query;
  return (
    <Reveal open={approvers !== undefined || !isMissing(error)} inGap="$4">
      <Section label={t`Who approves`}>
        <AskedByComputers />
        <SmoothHeight>
          <WhatIsKnown approvers={approvers} isUnknown={error !== null} />
        </SmoothHeight>
      </Section>
    </Reveal>
  );
}

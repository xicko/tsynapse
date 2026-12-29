import { t } from '@lingui/core/macro';
import type { Approvers } from '@tsynapse/api';
import { Group, Row, Section, SwitchRow, Text } from '@tsynapse/ui';
import { router } from 'expo-router';

import { switchState } from '@/changes/switch-state';
import { useOpenConsents } from '@/features/consents/consent-queries';
import { useApproversQuery } from '@/features/approvers/use-approvers';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';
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
  if (items.length === 0) return null;
  return (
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
  );
}

export function WhoApproves() {
  const query = useApproversQuery();
  useTellMissing(query, t`who approves`);
  const approvers = query.data;
  const { settings, unsaved, waits } = useSettings();
  const { mutate } = useChangeSettings();
  if (!approvers) return null;
  const computersMay = settings?.computersApprove ?? false;
  const mayTurnOn =
    approvers.because === 'phone' && approvers.mayApprove && !approvers.trustRefusal;
  return (
    <Section label={t`Who approves`}>
      <Text px="$1">{inWords(approvers, computersMay)}</Text>
      <AskedByComputers />
      {computersMay || mayTurnOn ? (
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
      ) : null}
    </Section>
  );
}

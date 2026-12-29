import { t } from '@lingui/core/macro';
import type { Approvers } from '@tsynapse/api';
import { Group, Section, SwitchRow, Text } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useApprovers } from '@/features/approvers/use-approvers';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

function inWords({ because, items, refusal }: Approvers, computersMay: boolean): string {
  const names = items.map(({ name }) => name).join(', ');
  if (because === 'hub') return t`The settings of the hub name the devices that approve.`;
  if (computersMay) return t`Your phones and computers approve what agents ask for.`;
  if (because === 'no-phone') {
    return t`Your computers approve what agents ask for, until you open tsynapse on a phone.`;
  }
  return names ? t`Only your phone approves what agents ask for: ${names}.` : (refusal ?? '');
}

export function WhoApproves() {
  const approvers = useApprovers();
  const { settings, unsaved, waits } = useSettings();
  const { mutate } = useChangeSettings();
  if (!approvers) return null;
  const computersMay = settings?.computersApprove ?? false;
  const mayTurnOn =
    approvers.because === 'phone' && approvers.mayApprove && !approvers.trustRefusal;
  return (
    <Section label={t`Who approves`}>
      <Text px="$1">{inWords(approvers, computersMay)}</Text>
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

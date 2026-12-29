import { t } from '@lingui/core/macro';
import { Group, Row, Section, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';

import { switchState } from '@/changes/switch-state';
import { explains } from '@/explained/explained-sheet';
import { SavedDataNotes } from '@/queries/query-view';

import type { SettingsChange } from '../settings-change';
import { useChangeSettings, useSettings } from '../settings-queries';

import { Lookout } from './lookout';
import { MorningTime } from './morning-time';
import { PushMessagesRow } from './push-messages-row';

export function MessageSettings() {
  const { query, settings, unsaved, waits } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const stateOf = (field: keyof SettingsChange) =>
    query.isLoading ? { saving: true } : switchState(unsaved[field] !== undefined, waits);

  return (
    <>
      <SavedDataNotes query={query} inGap="$5" />
      <PushMessagesRow />
      <Section label={t`Messages about`}>
        <Group>
          <SwitchRow
            label={t`Devices go online and offline`}
            icon="devices"
            value={settings?.alertsEnabled}
            {...stateOf('alertsEnabled')}
            onChange={(alertsEnabled) => save({ alertsEnabled })}
          />
          <Row
            title={t`Logins and new devices`}
            icon="security"
            onPress={() => router.push('/settings/noted')}
          />
        </Group>
        {settings && settings.morningAt === undefined ? null : (
          <MorningTime
            at={settings?.morningAt}
            loading={query.isLoading}
            waits={unsaved.morningAt !== undefined && waits}
            onChange={(morningAt) => save({ morningAt })}
          />
        )}
      </Section>
      <Section label={t`How loud`}>
        <Group>
          {settings && settings.quietWhileInUse === undefined ? null : (
            <SwitchRow
              label={t`Quiet at a computer`}
              icon="quiet"
              value={settings?.quietWhileInUse}
              {...stateOf('quietWhileInUse')}
              onChange={(quietWhileInUse) => save({ quietWhileInUse })}
            />
          )}
          {settings && settings.ringsOnPhoneInUse === undefined ? null : (
            <SwitchRow
              label={t`Ring where I am`}
              icon="ring"
              onInfo={explains('ringing')}
              value={settings?.ringsOnPhoneInUse}
              {...stateOf('ringsOnPhoneInUse')}
              onChange={(ringsOnPhoneInUse) => save({ ringsOnPhoneInUse })}
            />
          )}
          <Row
            title={t`Often, and never opened`}
            icon="stillOpen"
            onPress={() => router.push('/notifications/never-opened')}
          />
          <Row
            title={t`Blocked apps and words`}
            icon="blocked"
            onPress={() => router.push('/notifications/blocked')}
          />
        </Group>
      </Section>
      <Lookout />
    </>
  );
}

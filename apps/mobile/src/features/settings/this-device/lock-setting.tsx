import { plural, t } from '@lingui/core/macro';
import { ChoiceGroup, Group, Reveal, Section, showToast, SwitchRow } from '@tsynapse/ui';
import { View } from 'tamagui';

import { authenticate, findLockProblem } from '@/lock/authenticate';
import { type LockDelay, lockDelays, useLockStore } from '@/lock/lock-store';

const nameOf = (delay: LockDelay) =>
  delay === 0 ? t`Immediately` : plural(delay, { one: '# minute', other: '# minutes' });

const choices = lockDelays.map((value) => ({ value, label: nameOf(value) }));

async function toggleLock() {
  const { lockEnabled, setLockEnabled } = useLockStore.getState();
  const problem = lockEnabled ? undefined : await findLockProblem();
  if (problem) {
    showToast({ title: t`Lock not available`, message: problem, tone: 'error' });
    return;
  }
  if (await authenticate()) setLockEnabled(!lockEnabled);
}

async function changeDelay(delay: LockDelay) {
  const { lockAfter, setLockAfter } = useLockStore.getState();
  if (delay === lockAfter) return;
  if (delay < lockAfter || (await authenticate())) setLockAfter(delay);
}

export function LockSetting() {
  const lockEnabled = useLockStore((state) => state.lockEnabled);
  const lockAfter = useLockStore((state) => state.lockAfter);
  return (
    <Section label={t`Security`}>
      <Group>
        <SwitchRow
          label={t`Biometric lock`}
          icon="appLock"
          value={lockEnabled}
          onChange={() => void toggleLock()}
        />
      </Group>
      <Reveal open={lockEnabled} inGap="$2">
        <View pt="$3">
          <ChoiceGroup
            label={t`Ask again after leaving the app for`}
            choices={choices}
            selected={lockAfter}
            onSelect={(delay) => void changeDelay(delay)}
          />
        </View>
      </Reveal>
    </Section>
  );
}

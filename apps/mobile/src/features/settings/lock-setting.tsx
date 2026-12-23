import { ChoiceGroup, Group, Reveal, Section, showToast, SwitchRow } from '@tsynapse/ui';
import { View } from 'tamagui';

import { authenticate, findLockProblem } from '@/lock/authenticate';
import { type LockDelay, lockDelays, useLockStore } from '@/lock/lock-store';

const nameOf = (delay: LockDelay) => {
  if (delay === 0) return 'At once';
  return delay === 1 ? '1 minute' : `${delay} minutes`;
};

const choices = lockDelays.map((value) => ({ value, label: nameOf(value) }));

async function toggleLock() {
  const { lockEnabled, setLockEnabled } = useLockStore.getState();
  const problem = lockEnabled ? undefined : await findLockProblem();
  if (problem) {
    showToast({ title: 'Lock not available', message: problem, tone: 'error' });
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
    <Section label="Security">
      <Group>
        <SwitchRow
          label="Biometric lock"
          hint="Asks for your fingerprint or face when the app opens, and hides it in the list of recent apps"
          value={lockEnabled}
          onChange={() => void toggleLock()}
        />
      </Group>
      <Reveal open={lockEnabled}>
        <View pt="$3">
          <ChoiceGroup
            label="Ask again when the app was away for"
            choices={choices}
            selected={lockAfter}
            onSelect={(delay) => void changeDelay(delay)}
          />
        </View>
      </Reveal>
    </Section>
  );
}

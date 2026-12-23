import { Group, Section, showToast, SwitchRow } from '@tsynapse/ui';

import { authenticate, findLockProblem } from '@/lock/authenticate';
import { useLockStore } from '@/lock/lock-store';

async function toggleLock() {
  const { lockEnabled, setLockEnabled } = useLockStore.getState();
  const problem = lockEnabled ? undefined : await findLockProblem();
  if (problem) {
    showToast({ title: 'Lock not available', message: problem, tone: 'error' });
    return;
  }
  if (await authenticate()) setLockEnabled(!lockEnabled);
}

export function LockSetting() {
  const lockEnabled = useLockStore((state) => state.lockEnabled);
  return (
    <Section label="Security">
      <Group>
        <SwitchRow
          label="Biometric lock"
          hint="Asks for your fingerprint or face when the app opens"
          value={lockEnabled}
          onChange={() => void toggleLock()}
        />
      </Group>
    </Section>
  );
}

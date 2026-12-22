import { Fingerprint } from '@tamagui/lucide-icons';
import { Section, showToast } from '@tsynapse/ui';
import { Button } from 'tamagui';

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
      <Button justify="flex-start" icon={Fingerprint} onPress={() => void toggleLock()}>
        {`Biometric lock: ${lockEnabled ? 'Enabled' : 'Disabled'}`}
      </Button>
    </Section>
  );
}

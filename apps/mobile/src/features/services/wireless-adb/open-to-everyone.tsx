import { Button } from '@tsynapse/ui';
import { Lock, Unplug, X } from '@tamagui/lucide-icons';
import { Text, YStack } from 'tamagui';

import type { HubPortState } from './hub-port';
import type { RootChange } from './wireless-adb-state';

type OpenToEveryoneProps = {
  readonly port: number;
  readonly hub: HubPortState;
  readonly busy: boolean;
  readonly onChange: (change: RootChange) => void;
};

function Explanation({ children }: { readonly children: string }) {
  return (
    <Text fontSize="$2" color="$color">
      {children}
    </Text>
  );
}

export function OpenToEveryone({ port, hub, busy, onChange }: OpenToEveryoneProps) {
  const isUsed = hub.port === port;
  return (
    <YStack role="alert" gap="$2" p="$3" rounded="$4" borderWidth={1} borderColor="$dangerBorder">
      <Text fontWeight="600" color="$dangerText">{`Port ${port} is open to every network`}</Text>
      <Explanation>
        Something else on this phone opened it, for example a Magisk module, or the limit was lost.
        Every network this phone joins and every app on it can reach ADB.
      </Explanation>
      {isUsed ? <Explanation>The hub uses this port.</Explanation> : null}
      {hub.isKnown && !isUsed ? (
        <>
          <Explanation>
            The hub can use the port as it is. Nothing changes on this phone, and root only checks
            that it is ADB that answers there.
          </Explanation>
          <Button icon={Unplug} disabled={busy || hub.saving} onPress={() => onChange('verify')}>
            Use it as it is
          </Button>
        </>
      ) : null}
      <Button icon={Lock} disabled={busy} onPress={() => onChange('open')}>
        Limit it to your tailnet
      </Button>
      <Button icon={X} disabled={busy} onPress={() => onChange('close')}>
        Close the port
      </Button>
    </YStack>
  );
}

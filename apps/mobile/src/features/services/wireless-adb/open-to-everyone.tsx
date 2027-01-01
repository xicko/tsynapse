import { t } from '@lingui/core/macro';
import { Button, Text } from '@tsynapse/ui';
import { Lock, Unplug, X } from '@tamagui/lucide-icons';

import { Notice } from '@/components/notice';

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
    <Notice tone="error" title={t`Port ${port} is open to every network`}>
      <Explanation>
        {t`Something else opened it. Every network and every app on this phone can reach ADB.`}
      </Explanation>
      {isUsed ? <Explanation>{t`The hub uses this port.`}</Explanation> : null}
      {hub.isKnown && !isUsed ? (
        <>
          <Explanation>
            {t`Nothing changes on this phone. Root only checks that ADB answers there.`}
          </Explanation>
          <Button
            look="outline"
            icon={Unplug}
            disabled={busy || hub.saving}
            onPress={() => onChange('verify')}
          >
            {t`Use it as it is`}
          </Button>
        </>
      ) : null}
      <Button look="primary" icon={Lock} disabled={busy} onPress={() => onChange('open')}>
        {t`Limit it to your tailnet`}
      </Button>
      <Button look="outline" icon={X} disabled={busy} onPress={() => onChange('close')}>
        {t`Close the port`}
      </Button>
    </Notice>
  );
}

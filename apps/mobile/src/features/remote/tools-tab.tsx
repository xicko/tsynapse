import type { Device } from '@tsynapse/api';
import { KeyboardAwareScrollView } from 'react-native-keyboard-controller';

import { PageColumn, pageEdge } from '@/components/page-column';

import { SendTextCard } from './send-text-card';
import { UnlockCard } from './unlock-card';

export function ToolsTab({ device }: { readonly device: Device }) {
  return (
    <KeyboardAwareScrollView keyboardShouldPersistTaps="handled" bottomOffset={80}>
      <PageColumn kind="controls" py={pageEdge} gap="$4">
        <UnlockCard key={`unlock-${device.id}`} device={device} />
        <SendTextCard key={`text-${device.id}`} device={device} />
      </PageColumn>
    </KeyboardAwareScrollView>
  );
}

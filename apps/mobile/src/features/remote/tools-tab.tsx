import type { Device } from '@tsynapse/api';
import { KeyboardAwareScrollView } from 'react-native-keyboard-controller';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';

import { AppsCard } from './apps-card';

export function ToolsTab({ device }: { readonly device: Device }) {
  return (
    <KeyboardAwareScrollView keyboardShouldPersistTaps="handled" bottomOffset={80}>
      <PageColumn kind="controls" pt={pageEdge} pb={spaceBelow} gap="$4">
        <AppsCard device={device} />
      </PageColumn>
    </KeyboardAwareScrollView>
  );
}

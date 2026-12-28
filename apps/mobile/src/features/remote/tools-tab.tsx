import type { Device } from '@tsynapse/api';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ScrollAboveKeyboard } from '@/keyboard/keyboard-room';

import { AppsCard } from './apps-card';

export function ToolsTab({ device }: { readonly device: Device }) {
  return (
    <ScrollAboveKeyboard keyboardShouldPersistTaps="handled" bottomOffset={80}>
      <PageColumn kind="controls" pt={pageEdge} pb={spaceBelow} gap="$4">
        <AppsCard device={device} />
      </PageColumn>
    </ScrollAboveKeyboard>
  );
}

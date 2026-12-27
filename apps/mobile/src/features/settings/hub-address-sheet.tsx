import { t } from '@lingui/core/macro';
import { BottomSheet, confirm, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';

import { useDesktopStore } from '@/desktop/desktop-store';
import { HubAddressForm } from '@/features/connect/hub-address-form';
import { useHubChange } from '@/features/connect/use-hub-change';
import type { CheckedHub } from '@/hub/change-hub';
import { useHubStore } from '@/hub/hub-store';

const sheetId = 'hub-address-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'hub-address-sheet': SheetDefinition;
  }
}

function endsWorkHere(): boolean {
  const { state } = useDesktopStore.getState();
  if (!state?.node || state.nodeReport.status.state === 'elsewhere') return false;
  return state.agent || state.terminal;
}

const askToSwitch = () =>
  confirm({
    title: t`Use another hub?`,
    message: t`Every agent on this computer ends immediately, and a terminal may end, too.`,
    confirmLabel: t`Change hub`,
    icon: 'disconnect',
    because: 'lost',
  });

export function HubAddressSheet() {
  const hubUrl = useHubStore((state) => state.hubUrl);
  const { question, change } = useHubChange();

  const switchTo = async (hub: CheckedHub) => {
    if (hub.hubUrl !== hubUrl && endsWorkHere() && !(await askToSwitch())) return;
    if (!(await change(hub, () => SheetManager.hide(sheetId)))) return;
    showToast({ title: t`Hub changed`, message: hub.hubUrl });
  };

  return (
    <BottomSheet id={sheetId} title={t`Change hub`} subtitle={hubUrl ?? undefined}>
      {question ?? <HubAddressForm submitLabel={t`Check and use`} onConnected={switchTo} />}
    </BottomSheet>
  );
}

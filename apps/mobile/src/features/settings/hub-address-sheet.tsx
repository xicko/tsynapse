import { t } from '@lingui/core/macro';
import { BottomSheet, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';

import { HubAddressForm } from '@/features/connect/hub-address-form';
import { useHubStore } from '@/hub/hub-store';

const sheetId = 'hub-address-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'hub-address-sheet': SheetDefinition;
  }
}

async function switchHub(hubUrl: string) {
  await SheetManager.hide(sheetId);
  useHubStore.getState().saveHubUrl(hubUrl);
  showToast({ title: t`Hub changed`, message: hubUrl });
}

export function HubAddressSheet() {
  const hubUrl = useHubStore((state) => state.hubUrl);
  return (
    <BottomSheet id={sheetId} title={t`Change hub`} subtitle={hubUrl ?? undefined}>
      <HubAddressForm submitLabel={t`Check and use`} onConnected={(next) => void switchHub(next)} />
    </BottomSheet>
  );
}

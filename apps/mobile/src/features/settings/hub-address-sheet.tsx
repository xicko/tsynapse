import { BottomSheet, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';

import { HubAddressForm } from '@/features/connect/hub-address-form';
import { useHubStore } from '@/hub/hub-store';

const sheetId = 'hub-address-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'hub-address-sheet': SheetDefinition;
  }
}

async function switchHub(hubUrl: string) {
  await SheetManager.hide(sheetId);
  useHubStore.getState().saveHubUrl(hubUrl);
  showToast({ title: 'Hub changed', message: hubUrl });
}

export function HubAddressSheet() {
  const hubUrl = useHubStore((state) => state.hubUrl);
  return (
    <BottomSheet id={sheetId} title="Change hub" subtitle={hubUrl ?? undefined}>
      <HubAddressForm submitLabel="Check and use" onConnected={(next) => void switchHub(next)} />
    </BottomSheet>
  );
}

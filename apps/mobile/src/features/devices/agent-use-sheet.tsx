import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { openSheet } from '@/sheets/open-sheet';

import { agentUses } from './agent-use';
import { ConfigChoice } from './config-choice';
import { useDevice } from './devices-queries';

const sheetId = 'agent-use-sheet';
const title = 'What agents may do with it';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'agent-use-sheet': SheetDefinition<{ payload: { readonly deviceId: string } }>;
  }
}

export function openAgentUse(deviceId: string) {
  void openSheet(sheetId, { deviceId });
}

export function AgentUseSheet({ payload }: SheetProps<'agent-use-sheet'>) {
  const { data: device } = useDevice(payload?.deviceId ?? '');
  return (
    <BottomSheet id={sheetId} title={title} subtitle={device?.displayName}>
      {payload ? (
        <ConfigChoice
          deviceId={payload.deviceId}
          setting="agentUse"
          label={title}
          options={agentUses}
          note="This is about the agents in your sessions. What they may do on the computer that they run on is a setting of the session."
          close={() => SheetManager.hide(sheetId)}
        />
      ) : null}
    </BottomSheet>
  );
}

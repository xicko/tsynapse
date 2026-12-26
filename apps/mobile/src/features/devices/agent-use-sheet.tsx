import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetOpen } from '@/components/use-sheet-open';
import { ChoiceRow } from '@/features/agents/start/choice-row';
import { failureMessage } from '@/hub/failure';

import { agentUses, agentUseTitle, type AgentUse } from './agent-use';
import { useChangeConfig } from './device-config';
import { useDevice } from './devices-queries';

const sheetId = 'agent-use-sheet';

type AgentUseRequest = { readonly deviceId: string };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'agent-use-sheet': SheetDefinition<{ payload: AgentUseRequest }>;
  }
}

export function openAgentUse(deviceId: string) {
  void SheetManager.show(sheetId, { payload: { deviceId } });
}

const close = () => SheetManager.hide(sheetId);

function AgentUseForm({ deviceId }: AgentUseRequest) {
  const { data: device } = useDevice(deviceId);
  const { change, saving, error } = useChangeConfig(deviceId);
  const [picked, setPicked] = useState<AgentUse>();
  const open = useSheetOpen();
  const current = device?.config.agentUse;
  const chosen = picked ?? current;

  const save = async () => {
    if (saving) return;
    if (chosen !== undefined && chosen !== current) {
      if (!(await change({ agentUse: chosen }))) return;
      showToast({ title: agentUseTitle(chosen) ?? 'Saved', message: device?.displayName });
    }
    if (open.current) await close();
  };

  return (
    <>
      <SheetScroll>
        <YStack role="radiogroup" aria-label="What agents may do with it">
          {agentUses.map(({ value, title, explanation }) => (
            <ChoiceRow
              key={value}
              kind="radio"
              label={title}
              explanation={explanation}
              chosen={value === chosen}
              onPress={() => setPicked(value)}
            />
          ))}
        </YStack>
        <Text fontSize="$2" color="$textMuted">
          This is about the agents in your sessions. What they may do on the computer that they run
          on is a setting of the session.
        </Text>
      </SheetScroll>
      <FormButtons
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
        busy={saving}
        problem={error ? failureMessage(error) : undefined}
        onCancel={() => void close()}
        onSubmit={() => void save()}
      />
    </>
  );
}

export function AgentUseSheet({ payload }: SheetProps<'agent-use-sheet'>) {
  const { data: device } = useDevice(payload?.deviceId ?? '');
  return (
    <BottomSheet id={sheetId} title="What agents may do with it" subtitle={device?.displayName}>
      {payload ? <AgentUseForm {...payload} /> : null}
    </BottomSheet>
  );
}

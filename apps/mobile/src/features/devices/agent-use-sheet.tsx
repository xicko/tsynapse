import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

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

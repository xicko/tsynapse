import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, Section } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { policies, type ApprovalPolicy } from '@/features/agents/names';
import { ChoiceRow } from '@/features/agents/start/choice-row';
import { useComputers } from '@/features/agents/use-computers';
import { useNodes } from '@/features/nodes/nodes-queries';

import { useChangeSettings, useSettings } from './settings-queries';

const sheetId = 'computer-policy-sheet';

type PolicyRequest = { readonly nodeId?: string };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'computer-policy-sheet': SheetDefinition<{ payload: PolicyRequest }>;
  }
}

export function openComputerPolicy(nodeId?: string) {
  void SheetManager.show(sheetId, { payload: nodeId === undefined ? {} : { nodeId } });
}

const likeAllOthers = {
  value: 'default',
  title: 'Like all others',
  explanation: 'Takes the exception for this computer back.',
} as const;

function useComputersWithAgents() {
  const { data = [] } = useNodes();
  const { settings } = useSettings();
  const exceptions = settings?.agentPolicyExceptions ?? {};
  return data.filter(
    ({ id, leftTailnet, capabilities, withheldCapabilities }) =>
      !leftTailnet &&
      !(id in exceptions) &&
      [...capabilities, ...withheldCapabilities].includes('agent'),
  );
}

function PolicyForm({ nodeId }: PolicyRequest) {
  const { settings } = useSettings();
  const { mutate } = useChangeSettings();
  const { nameOf } = useComputers();
  const computers = useComputersWithAgents();
  const [picked, setPicked] = useState(nodeId);
  const before = settings?.agentPolicyExceptions?.[nodeId ?? ''];
  const [policy, setPolicy] = useState<ApprovalPolicy | 'default'>(before ?? 'ask');
  const computer = picked ?? computers[0]?.id;

  const close = () => void SheetManager.hide(sheetId);
  const save = () => {
    if (computer !== undefined && policy !== before) {
      mutate({ agentPolicyExceptions: { [computer]: policy } });
    }
    close();
  };

  if (computer === undefined) {
    return <Text color="$textMuted">No other computer offers agents.</Text>;
  }
  return (
    <>
      <SheetScroll>
        <YStack gap="$5">
          {nodeId === undefined ? (
            <Section label="Computer">
              <YStack role="radiogroup" aria-label="Computer">
                {computers.map(({ id, displayName }) => (
                  <ChoiceRow
                    key={id}
                    kind="radio"
                    label={displayName}
                    chosen={id === computer}
                    onPress={() => setPicked(id)}
                  />
                ))}
              </YStack>
            </Section>
          ) : null}
          <Section label={`New agent sessions on ${nameOf(computer)}`}>
            <YStack role="radiogroup" aria-label="What new sessions may do">
              {[...policies, ...(before ? [likeAllOthers] : [])].map(
                ({ value, title, explanation }) => (
                  <ChoiceRow
                    key={value}
                    kind="radio"
                    label={title}
                    explanation={explanation}
                    chosen={value === policy}
                    onPress={() => setPolicy(value)}
                  />
                ),
              )}
            </YStack>
          </Section>
        </YStack>
      </SheetScroll>
      <FormButtons
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
        busy={false}
        onCancel={close}
        onSubmit={save}
      />
    </>
  );
}

export function ComputerPolicySheet({ payload }: SheetProps<'computer-policy-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="New sessions on one computer">
      {payload ? <PolicyForm {...payload} /> : null}
    </BottomSheet>
  );
}

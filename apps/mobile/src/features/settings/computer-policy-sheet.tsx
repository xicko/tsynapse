import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { BottomSheet, Section, Text } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { policies, policyAsChoice, type ApprovalPolicy } from '@/features/agents/names';
import { useComputers } from '@/features/agents/use-computers';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { useChangeSettings, useSettings } from './settings-queries';

const sheetId = 'computer-policy-sheet';

type PolicyRequest = { readonly nodeId?: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'computer-policy-sheet': SheetDefinition<{ payload: PolicyRequest }>;
  }
}

export function openComputerPolicy(nodeId?: string) {
  void openSheet(sheetId, nodeId === undefined ? {} : { nodeId });
}

const likeAllOthers = { value: 'default', label: t`Like all others` } as const;

const offersAgents = ({ leftTailnet, capabilities, withheldCapabilities }: Node) =>
  !leftTailnet && [...capabilities, ...withheldCapabilities].includes('agent');

type PolicyFormProps = {
  readonly nodeId: string;
  readonly computers?: readonly Node[];
};

function PolicyForm({ nodeId, computers }: PolicyFormProps) {
  const { settings } = useSettings();
  const { mutate } = useChangeSettings();
  const { nameOf } = useComputers();
  const [computer, setComputer] = useState(nodeId);
  const name = nameOf(computer);
  const before = settings?.agentPolicyExceptions?.[nodeId];
  const [policy, setPolicy] = useState<ApprovalPolicy | 'default'>(before ?? 'ask');

  const close = () => void SheetManager.hide(sheetId);
  const save = () => {
    if (policy !== before) mutate({ agentPolicyExceptions: { [computer]: policy } });
    close();
  };

  return (
    <>
      <YStack gap="$5">
        {computers ? (
          <Section label={t`Computer`}>
            <ChoiceList
              label={t`Computer`}
              choices={computers.map(({ id, displayName }) => ({
                value: id,
                label: displayName,
              }))}
              selected={computer}
              onSelect={setComputer}
            />
          </Section>
        ) : null}
        <Section label={t`New agent sessions on ${name}`}>
          <ChoiceList
            label={t`What new sessions may do`}
            choices={[...policies.map(policyAsChoice), ...(before ? [likeAllOthers] : [])]}
            selected={policy}
            onSelect={setPolicy}
          />
        </Section>
      </YStack>
      <FormButtons
        submitLabel={t`Save`}
        icon="agree"
        busy={false}
        onCancel={close}
        onSubmit={save}
      />
    </>
  );
}

function PolicyForAnother() {
  const { settings } = useSettings();
  const exceptions = settings?.agentPolicyExceptions ?? {};
  return (
    <QueryView
      query={useNodes()}
      fits="content"
      loading={t`Looking for your computers…`}
      failed={t`Could not load your computers`}
    >
      {(nodes) => {
        const computers = nodes.filter((node) => offersAgents(node) && !(node.id in exceptions));
        const [first] = computers;
        return first ? (
          <PolicyForm nodeId={first.id} computers={computers} />
        ) : (
          <Text color="$textMuted">{t`No other computer offers agents.`}</Text>
        );
      }}
    </QueryView>
  );
}

export function ComputerPolicySheet({ payload }: SheetProps<'computer-policy-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`New sessions on one computer`}>
      {payload?.nodeId === undefined ? (
        <PolicyForAnother />
      ) : (
        <PolicyForm nodeId={payload.nodeId} />
      )}
    </BottomSheet>
  );
}

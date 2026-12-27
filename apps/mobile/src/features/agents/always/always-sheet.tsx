import { t } from '@lingui/core/macro';
import type { AgentApproval, AgentSession, Node } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, Button, PlatformIcon, Section, Text } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';

import { useDecide } from '../approvals/approval-queries';
import { FailedAnswer } from '../approvals/failed-answer';
import { doubleTap } from '../approvals/request';
import { useOpenFor } from '../use-open-for';

import { howLong, whatItAllows, whereItCounts, type AskedCommand } from './always-words';

const sheetId = 'always-sheet';

type AlwaysRequest = {
  readonly approval: Pick<AgentApproval, 'id'>;
  readonly command: AskedCommand;
  readonly session: Pick<AgentSession, 'nodeId' | 'provider'>;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'always-sheet': SheetDefinition<{ payload: AlwaysRequest }>;
  }
}

export function openAlways(request: AlwaysRequest) {
  void openSheet(sheetId, request);
}

type OthersProps = {
  readonly nodes: readonly Node[];
  readonly chosen: readonly string[];
  readonly onChange: (chosen: readonly string[]) => void;
};

function OtherComputers({ nodes, chosen, onChange }: OthersProps) {
  if (nodes.length === 0) return null;
  return (
    <Section label={t`Also on`}>
      <YStack>
        {nodes.map(({ id, displayName, os }) => (
          <Checkbox
            key={id}
            label={displayName}
            value={chosen.includes(id)}
            onChange={(isChosen) =>
              onChange(isChosen ? [...chosen, id] : chosen.filter((other) => other !== id))
            }
          >
            <PlatformIcon platform={os} />
          </Checkbox>
        ))}
      </YStack>
    </Section>
  );
}

function AlwaysForm({ approval, command, session }: AlwaysRequest) {
  const { nodeId, provider } = session;
  const warning = whatItAllows(command, provider);
  const query = useNodes();
  const { data: nodes = [] } = query;
  useTellMissing(query, t`other computers`, command.shared);
  const [chosen, setChosen] = useState<readonly string[]>([]);
  const { mutate, isPending, error } = useDecide(approval.id, false);
  const ready = useOpenFor(doubleTap);
  const asking = nodes.find(({ id }) => id === nodeId)?.displayName ?? t`this computer`;
  const others = nodes.filter(
    ({ id, capabilities, trust }) =>
      command.shared && id !== nodeId && capabilities.includes('agent') && trust?.mayAllow,
  );
  const allow = () => {
    if (!ready) return;
    mutate(
      { decision: 'allow', always: { nodeIds: [nodeId, ...chosen] } },
      { onSuccess: () => void SheetManager.hide(sheetId) },
    );
  };
  return (
    <YStack gap="$4">
      <YStack gap="$2">
        <PlainText
          code
          fontSize="$3"
          p="$3"
          rounded="$4"
          bg="$surface"
          borderWidth="$line.hairline"
          borderColor="$borderColor"
        >
          {command.line}
        </PlainText>
        <PlainText>{whereItCounts(command, asking)}</PlainText>
      </YStack>
      {warning ? <Text color="$warningText">{warning}</Text> : null}
      <OtherComputers nodes={others} chosen={chosen} onChange={setChosen} />
      <Text fontSize="$2" color="$textMuted">
        {howLong(command)}
      </Text>
      <FailedAnswer error={error} />
      <Button
        key={ready ? 'always' : 'always later'}
        look="primary"
        icon={Check}
        busy={isPending}
        disabled={!ready || isPending}
        onPress={allow}
      >{t`Always allow`}</Button>
    </YStack>
  );
}

export function AlwaysSheet({ payload }: SheetProps<'always-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Always allow this?`}>
      {payload ? <AlwaysForm {...payload} /> : null}
    </BottomSheet>
  );
}

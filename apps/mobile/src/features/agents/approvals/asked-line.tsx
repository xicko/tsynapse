import type { AgentApproval } from '@tsynapse/api';
import { Swap } from '@tsynapse/ui';
import { useId } from 'react';
import { View, XStack } from 'tamagui';

import { CardButton } from '../card-button';
import { openApproval } from '../open-agent';

import { Action } from './approval-card';
import { useAskedWords } from './asked-words';
import { FewWords } from './card-words';
import { TimeLeft } from './time-left';

type AskedLineProps = { readonly approval: AgentApproval; readonly isClosed: boolean };

export function AskedLine({ approval, isClosed }: AskedLineProps) {
  const { kind, title, label, asked, left } = useAskedWords(approval);
  const id = useId();
  const described = isClosed
    ? { ids: `${id}asked`, words: asked }
    : { ids: `${id}asked ${id}left`, words: `${asked}. ${left}` };
  return (
    <CardButton
      slim
      label={label}
      described={described}
      onPress={isClosed ? undefined : () => openApproval(approval.id)}
    >
      <XStack items="center" gap="$3">
        <View id={`${id}asked`} flex={1} minW={0}>
          <FewWords title={title} asked={asked} isCode={kind === 'permission'} />
        </View>
        {isClosed ? null : <TimeLeft id={`${id}left`} until={approval.expiresAt} />}
        <Swap at={approval.keptAnswer ? 'kept' : approval.status} quick>
          <Action approval={approval} />
        </Swap>
      </XStack>
    </CardButton>
  );
}

import { t } from '@lingui/core/macro';
import type { AgentQuestionObstacle } from '@tsynapse/api';
import { YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { WakeOffer } from '@/features/files/wake-offer';
import { useItemsOf } from '@/queries/items-of';

import { useStartOptions } from '../start/start-queries';
import { useComputers } from '../use-computers';

import { obstacleLine } from './question-words';

type NobodyAnswersProps = { readonly obstacles: readonly AgentQuestionObstacle[] };

export function NobodyAnswers({ obstacles }: NobodyAnswersProps) {
  const { nameOf } = useComputers();
  const options = useItemsOf({ ...useStartOptions(), isLoading: false }, t`computers`);
  const asleep = options.filter(({ sleeps }) => sleeps === true);
  const reasons = obstacles.map((obstacle) => obstacleLine(obstacle, nameOf));
  return (
    <YStack gap="$2">
      <Notice
        title={t`Nobody can answer now`}
        message={reasons.join('\n') || t`No computer with an agent is connected.`}
      />
      {asleep.map(({ node }) => (
        <WakeOffer key={node.id} computer={node} inGap="$2" then={t`Then you can ask.`} />
      ))}
    </YStack>
  );
}

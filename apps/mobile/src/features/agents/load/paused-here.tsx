import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { openOnTab } from '@/navigation/places';

import { partOfAgents } from '../agent-routes';

export function PausedHere({ computer }: { readonly computer: string }) {
  return (
    <YStack gap="$2">
      <Notice
        title={t`Agents on ${computer} are paused`}
        message={t`The limit is 0%. Raise it, and this one continues.`}
      />
      <Button
        height="$true"
        onPress={() => openOnTab(partOfAgents('load'))}
      >{t`Change the limit`}</Button>
    </YStack>
  );
}

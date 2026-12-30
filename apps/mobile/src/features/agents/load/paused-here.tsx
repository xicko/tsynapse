import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { View } from 'tamagui';

import { ActionLine } from '@/components/action-line';
import { openOnTab } from '@/navigation/places';

import { partOfAgents } from '../agent-routes';

export function PausedHere({ computer }: { readonly computer: string }) {
  return (
    <View py="$1.5" px="$3" rounded="$4" borderWidth="$line.hairline" borderColor="$warningBorder">
      <ActionLine
        title={t`Agents on ${computer} are paused`}
        detail={t`The limit is 0%. Raise it, and this one continues.`}
      >
        <Button height="$true" px="$3" onPress={() => openOnTab(partOfAgents('load'))}>
          {t`Change the limit`}
        </Button>
      </ActionLine>
    </View>
  );
}

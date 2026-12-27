import { t } from '@lingui/core/macro';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ProblemMessages } from '@/features/problems/problem-messages';
import { ArrivesTogether } from '@/queries/arrives-together';

import { MessageSettings } from './message-settings';

export function MessagesScreen() {
  return (
    <ArrivesTogether loading={t`Loading the settings…`}>
      <ScrollView bg="$background">
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
          <MessageSettings />
          <ProblemMessages />
        </PageColumn>
      </ScrollView>
    </ArrivesTogether>
  );
}

import { t } from '@lingui/core/macro';
import { ArrowLeft } from '@tamagui/lucide-icons';
import type { AgentHelper } from '@tsynapse/api';
import { IconButton, oneLineOrTwo, StateRing, Text } from '@tsynapse/ui';
import { Line } from '@tsynapse/ui/show/line';
import { useLocalSearchParams } from 'expo-router';
import { View, XStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { useHasDetails } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';

import { openHelper, openSession } from '../open-agent';
import { PagesOf } from '../pages/pages-of';

import { RestsUnseen } from '../sessions/rests-unseen';
import { useHelper, useHelpers } from './helper-queries';
import { HelperTimeline } from './helper-timeline';
import { kindOfHelper, signOf } from './helper-words';
import { WorkOf } from './time-taken';

type HelperPlace = { readonly sessionId: string; readonly helperId: string };

type SummaryProps = { readonly sessionId: string; readonly helper: AgentHelper };

function Summary({ sessionId, helper }: SummaryProps) {
  const { parentId } = helper;
  const goBack = () => (parentId ? openHelper(sessionId, parentId) : openSession(sessionId));
  return (
    <>
      <PageColumn kind="text">
        <XStack items="center" gap="$2" minH="$true">
          {useHasDetails() ? (
            <IconButton
              label={parentId ? t`Back to the helper that started it` : t`Back to the agent`}
              icon={ArrowLeft}
              iconSize="$icon.standard"
              ml="$-3"
              onPress={goBack}
            />
          ) : null}
          <StateRing state={signOf(helper)} />
          <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
            {revealHidden(kindOfHelper(helper))}
          </Text>
          <WorkOf helper={helper} />
        </XStack>
      </PageColumn>
      <Line />
    </>
  );
}

type LoadedHelperProps = { readonly sessionId: string; readonly fetched: AgentHelper };

function LoadedHelper({ sessionId, fetched }: LoadedHelperProps) {
  const { data: helpers } = useHelpers(sessionId);
  const helper = helpers?.byId.get(fetched.id) ?? fetched;
  return (
    <>
      <PageTitle>{revealHidden(helper.description || kindOfHelper(helper))}</PageTitle>
      <Summary sessionId={sessionId} helper={helper} />
      <PagesOf sessionId={sessionId}>
        <HelperTimeline
          sessionId={sessionId}
          helper={helper}
          task={fetched.task ?? ''}
          helpers={helpers}
        />
      </PagesOf>
    </>
  );
}

export function HelperPage({ sessionId, helperId }: HelperPlace) {
  return (
    <View key={helperId} flex={1} bg="$background">
      <QueryView
        query={useHelper(sessionId, helperId)}
        loading={t`Loading the helper…`}
        failed={t`Could not load the helper`}
      >
        {(fetched) => (
          <RestsUnseen>
            <LoadedHelper sessionId={sessionId} fetched={fetched} />
          </RestsUnseen>
        )}
      </QueryView>
    </View>
  );
}

export function HelperScreen() {
  const { sessionId, helperId } = useLocalSearchParams<HelperPlace>();
  return (
    <BesideList list="/agents" itemId={helperId} as="helper" within={sessionId}>
      <HelperPage sessionId={sessionId} helperId={helperId} />
    </BesideList>
  );
}

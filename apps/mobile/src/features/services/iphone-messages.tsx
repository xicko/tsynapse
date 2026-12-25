import { EmptyState } from '@tsynapse/ui';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';

import { BarkMessages } from './bark/bark-messages';
import { useBark } from './bark/bark-queries';
import { Hint } from './service-rows';

export function IphoneMessages() {
  const query = useBark();
  const { data: status } = useHubStatus();
  const hasNtfy = status?.push.some(({ name }) => name === 'ntfy') ?? false;

  if (query.data === undefined && isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which cannot send messages to an iPhone through Bark yet."
      />
    );
  }
  return (
    <QueryView query={query} loading="Asking the hub…" failed="Could not ask the hub">
      {(bark) => (
        <ScrollView bg="$background" keyboardShouldPersistTaps="handled">
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
            <BarkMessages bark={bark} />
            {hasNtfy ? (
              <Hint>
                The hub also sends its messages to ntfy. Use Bark or the app of ntfy on this device,
                or you get each message twice.
              </Hint>
            ) : null}
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}

import { ScrollView } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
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
    return <NeedsUpdate />;
  }
  return (
    <QueryView query={query} loading="Asking the hub…" failed="Could not ask the hub">
      {(bark) => (
        <ScrollView bg="$background" keyboardShouldPersistTaps="handled">
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
            <BarkMessages bark={bark} />
            {hasNtfy ? (
              <Hint>
                The hub also uses ntfy. Take only one of the two, or each message comes twice.
              </Hint>
            ) : null}
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}

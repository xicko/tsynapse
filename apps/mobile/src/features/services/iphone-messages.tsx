import { t } from '@lingui/core/macro';
import { ScrollView } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';

import { BarkMessages } from './bark/bark-messages';
import { useBark } from './bark/bark-queries';
import { IphoneCodes } from './iphone-codes';
import { Hint } from './service-rows';

export function IphoneMessages() {
  const query = useBark();
  const { data: status } = useHubStatus();
  const hasNtfy = status?.push.some(({ name }) => name === 'ntfy') ?? false;

  if (query.data === undefined && isMissing(query.error)) {
    return <NeedsUpdate />;
  }
  return (
    <QueryView query={query} loading={t`Asking the hub…`} failed={t`Could not ask the hub`}>
      {(bark) => (
        <ScrollView bg="$background" keyboardShouldPersistTaps="handled">
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
            <BarkMessages bark={bark} />
            {hasNtfy ? (
              <Hint>{t`Use only one of ntfy and Bark, or each message comes twice.`}</Hint>
            ) : null}
            <IphoneCodes />
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}

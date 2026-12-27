import { t } from '@lingui/core/macro';
import { Plus } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge } from '@/components/page-column';
import { isMissing } from '@/hub/is-missing';
import { GroupedList } from '@/queries/grouped-list';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { NfcOff } from './nfc-off';
import { TagRow } from './tag-row';
import { useTags } from './tags-queries';
import { canUseTags } from './use-nfc';

export function TagsScreen() {
  const query = useTags();
  const now = useNow();
  if (isMissing(query.error)) {
    return <NeedsUpdate />;
  }
  return (
    <View flex={1} bg="$background">
      {canUseTags() ? (
        <PageColumn kind="text" pt={pageEdge} gap="$4">
          <NfcOff />
          <Button
            look="primary"
            icon={Plus}
            onPress={() => void openSheet('tag-sheet')}
          >{t`New tag`}</Button>
        </PageColumn>
      ) : null}
      <GroupedList
        query={query}
        loading={t`Loading tags…`}
        shape={<SkeletonGroup icon rows={3} />}
        failed={t`Could not load your tags`}
        empty={{
          title: t`No tags yet`,
          message: t`Hold the phone on a sticker to wake a computer or run a job.`,
        }}
        keyOf={(tag) => tag.id}
        renderItem={(tag) => <TagRow tag={tag} now={now} />}
      />
    </View>
  );
}

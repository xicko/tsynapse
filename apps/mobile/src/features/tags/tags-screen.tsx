import { Plus } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { isMissing } from '@/hub/is-missing';
import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { NfcOff } from './nfc-off';
import { TagRow } from './tag-row';
import { useTags } from './tags-queries';
import { canUseTags } from './use-nfc';

export function TagsScreen() {
  const query = useTags();
  const now = useNow();
  if (isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which knows no NFC tags."
      />
    );
  }
  return (
    <View flex={1} bg="$background">
      <PageColumn kind="text" pt={pageEdge} gap="$4">
        <NfcOff />
        {canUseTags() ? (
          <Button look="primary" icon={Plus} onPress={() => void SheetManager.show('tag-sheet')}>
            New tag
          </Button>
        ) : null}
      </PageColumn>
      <GroupedList
        query={query}
        loading="Loading tags…"
        failed="Could not load your tags"
        empty={{
          title: 'No tags yet',
          message:
            'Hold the phone on a sticker, and a computer wakes up or a job runs. The app can stay closed.',
        }}
        keyOf={(tag) => tag.id}
        renderItem={(tag) => <TagRow tag={tag} now={now} />}
      />
    </View>
  );
}

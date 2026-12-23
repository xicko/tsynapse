import { FlatList } from 'react-native';
import { ScrollView } from 'tamagui';

import { columnStyle, PageColumn, pageEdge } from '@/components/page-column';
import { leaveShown } from '@/navigation/details/leave-shown';

import { FileDetails } from './file-details';
import { groupIdOf } from './file-entries';
import { GroupDetails } from './group-details';

const stay = () => undefined;

export function EntryPage({ entryId }: { readonly entryId: string }) {
  const groupId = groupIdOf(entryId);
  if (groupId !== undefined) {
    return (
      <GroupDetails
        inRow
        groupId={groupId}
        onStarted={stay}
        onDelete={leaveShown}
        draw={(list) => (
          <FlatList
            {...list}
            contentContainerStyle={{ ...columnStyle('text'), paddingVertical: pageEdge }}
          />
        )}
      />
    );
  }
  return (
    <ScrollView>
      <PageColumn kind="text" py={pageEdge}>
        <FileDetails inRow fileId={entryId} onStarted={stay} onDelete={leaveShown} />
      </PageColumn>
    </ScrollView>
  );
}

import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { leaveShown } from '@/navigation/details/leave-shown';

import { FileDetails } from './file-details';

const stay = () => undefined;

export function FilePage({ fileId }: { readonly fileId: string }) {
  return (
    <ScrollView>
      <PageColumn kind="text" py={pageEdge}>
        <FileDetails inRow fileId={fileId} onStarted={stay} onDelete={leaveShown} />
      </PageColumn>
    </ScrollView>
  );
}

import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { leaveShown } from '@/navigation/details/leave-shown';

import { FileDetails } from './file-details';

const stay = () => undefined;

export function FilePage({ fileId }: { readonly fileId: string }) {
  return (
    <ScrollView>
      <PageColumn kind="controls" py={pageEdge}>
        <FileDetails fileId={fileId} onStarted={stay} onDelete={leaveShown} />
      </PageColumn>
    </ScrollView>
  );
}

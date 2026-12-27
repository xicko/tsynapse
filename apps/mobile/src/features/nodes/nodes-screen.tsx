import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SkeletonCard } from '@tsynapse/ui/show/skeleton-card';
import { View } from 'tamagui';

import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { QueryList } from '@/queries/query-list';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { NodeCard } from './node-card';
import { useNodes } from './nodes-queries';

const addComputer = {
  label: 'Add a computer',
  icon: Plus,
  onPress: () => void openSheet('add-computer-sheet'),
};

export function NodesScreen() {
  const now = useNow();
  const wide = useHasSidebar();
  return (
    <View flex={1} bg="$background">
      <QueryList
        query={useNodes()}
        loading="Loading computers…"
        shape={<SkeletonCard lines={['$4', '$2', '$2', '$2', '$3', '$2']} buttons={1} />}
        failed="Could not load computers"
        empty={{
          title: 'No computers yet',
          message: 'Press “Add a computer” for the command that connects one.',
        }}
        keyOf={(node) => node.id}
        renderItem={(node) => <NodeCard node={node} now={now} />}
      />
      {wide ? (
        <HeaderAction {...addComputer} />
      ) : (
        <FloatingButtons>
          <FloatingButton {...addComputer} />
        </FloatingButtons>
      )}
    </View>
  );
}

import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { QueryList } from '@/queries/query-list';
import { useNow } from '@/time/use-now';

import { NodeCard } from './node-card';
import { useNodes } from './nodes-queries';

const addComputer = {
  label: 'Add a computer',
  icon: Plus,
  onPress: () => void SheetManager.show('add-computer-sheet'),
};

export function NodesScreen() {
  const now = useNow();
  const wide = useHasSidebar();
  return (
    <View flex={1} bg="$background">
      <QueryList
        query={useNodes()}
        loading="Loading computers…"
        failed="Could not load computers"
        empty={{
          title: 'No computers yet',
          message: 'Press “Add a computer” for the command that connects one.',
        }}
        keyOf={(node) => node.id}
        spareEnd={wide ? 0 : 72}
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

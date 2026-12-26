import { Text } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryList } from '@/queries/query-list';

export function ComputerList() {
  return (
    <QueryList
      query={useNodes()}
      loading="Loading computers…"
      failed="Could not load computers"
      empty={{ title: 'No computers yet', message: 'One appears here once it is connected.' }}
      keyOf={({ id }) => id}
      renderItem={({ displayName }) => <Text>{displayName}</Text>}
    />
  );
}

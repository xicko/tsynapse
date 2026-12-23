import { QueryList } from '@/queries/query-list';
import { useNow } from '@/time/use-now';

import { NodeCard } from './node-card';
import { useNodes } from './nodes-queries';

export function NodesScreen() {
  const now = useNow();
  return (
    <QueryList
      query={useNodes()}
      loading="Loading computers…"
      failed="Could not load computers"
      empty={{
        title: 'No computers yet',
        message: 'Run tsyn node on a computer and it appears here.',
      }}
      keyOf={(node) => node.id}
      renderItem={(node) => <NodeCard node={node} now={now} />}
    />
  );
}

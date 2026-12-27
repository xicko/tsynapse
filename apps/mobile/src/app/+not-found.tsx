import { Button, EmptyState } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useWindowTitle } from '@/navigation/use-window-title';

const title = 'There is nothing here';

export default function NotFound() {
  useWindowTitle(title, true);
  return (
    <EmptyState title={title} message="The link may be old or mistyped.">
      <Button onPress={() => router.replace('/')}>Go to devices</Button>
    </EmptyState>
  );
}

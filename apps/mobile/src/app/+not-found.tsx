import { EmptyState } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Button } from 'tamagui';

export default function NotFound() {
  return (
    <EmptyState title="There is nothing here" message="The link may be old or mistyped.">
      <Button onPress={() => router.replace('/')}>Go to devices</Button>
    </EmptyState>
  );
}

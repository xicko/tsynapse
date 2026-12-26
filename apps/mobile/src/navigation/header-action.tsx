import type { X } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { Stack, Tabs } from 'expo-router';
import { View } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import { useHasSidebar } from './layout-store';

type HeaderActionProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: () => void;
};

function ActionButton({ label, icon, onPress }: HeaderActionProps) {
  if (!useHasSidebar()) return null;
  return (
    <View pr={pageEdge}>
      <Button look="primary" icon={icon} onPress={onPress}>
        {label}
      </Button>
    </View>
  );
}

export function HeaderAction(action: HeaderActionProps) {
  return <Tabs.Screen options={{ headerRight: () => <ActionButton {...action} /> }} />;
}

export function NoHeaderAction() {
  return <Tabs.Screen options={{ headerRight: () => null }} />;
}

export function PageAction(action: HeaderActionProps) {
  return <Stack.Screen options={{ headerRight: () => <ActionButton {...action} /> }} />;
}

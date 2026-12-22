import { Text, View } from 'tamagui';

export function OnlineBadge({ online }: { readonly online: boolean }) {
  return (
    <View self="flex-start" rounded="$2" px="$2" py="$1" bg={online ? '$green3' : '$color4'}>
      <Text fontSize="$1" color={online ? '$green10' : '$color10'}>
        {online ? 'ONLINE' : 'OFFLINE'}
      </Text>
    </View>
  );
}

export function Flag({ label }: { readonly label: string }) {
  return (
    <View rounded="$2" px="$2" py="$1" bg="$blue3">
      <Text fontSize="$1" color="$blue10">
        {label}
      </Text>
    </View>
  );
}

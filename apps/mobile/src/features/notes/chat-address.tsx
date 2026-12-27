import { useLocalSearchParams } from 'expo-router';

import { MoveBesideList } from '@/navigation/details/beside-list';

export function ChatAddress() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  return <MoveBesideList list="/message" itemId={deviceId} />;
}

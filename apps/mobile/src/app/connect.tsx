import { Redirect } from 'expo-router';

import { ConnectScreen } from '@/features/connect/connect-screen';
import { useHubStore } from '@/hub/hub-store';

export default function Connect() {
  const connected = useHubStore((state) => state.hubUrl !== null);
  return connected ? <Redirect href="/devices" /> : <ConnectScreen />;
}

import { Redirect } from 'expo-router';

import { lastTab } from '@/navigation/last-tab';

export default function Index() {
  return <Redirect href={`/${lastTab()}`} />;
}

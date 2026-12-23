import { Redirect } from 'expo-router';

import { isPhoneToSetUp } from '@/features/services/setup/first-steps';
import { lastTab } from '@/navigation/last-tab';

export default function Index() {
  return <Redirect href={isPhoneToSetUp() ? '/setup' : `/${lastTab()}`} />;
}

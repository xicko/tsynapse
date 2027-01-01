import { Redirect, type Href } from 'expo-router';
import { useEffect, useState } from 'react';

import { isPhoneToSetUp } from '@/features/services/setup/first-steps';
import { lastTab } from '@/navigation/last-tab';
import { forgetPlace, placeBeforeUpdate } from '@/releases/update-memory';

export default function Index() {
  const [place] = useState(() => placeBeforeUpdate() as Href | undefined);
  useEffect(forgetPlace, []);
  return <Redirect href={isPhoneToSetUp() ? '/setup' : (place ?? `/${lastTab()}`)} />;
}

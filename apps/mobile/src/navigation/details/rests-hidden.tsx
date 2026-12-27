import { RestsWhen } from '@tsynapse/ui';
import { useRoute } from 'expo-router';
import { NavigationContext, NavigationProvider } from 'expo-router/react-navigation';
import { use, type ReactNode } from 'react';

import { PageIsShown } from '@/events/shown-age';

type RestsHiddenProps = { readonly hidden: boolean; readonly children: ReactNode };

export function RestsHidden({ hidden, children }: RestsHiddenProps) {
  const route = useRoute();
  const navigation = use(NavigationContext);
  const isPageShown = use(PageIsShown);
  if (!navigation) return children;
  const notInFront = { ...route, key: `${route.key} hidden` };
  return (
    <NavigationProvider route={hidden ? notInFront : route} navigation={navigation}>
      <PageIsShown value={isPageShown && !hidden}>
        <RestsWhen resting={hidden}>{children}</RestsWhen>
      </PageIsShown>
    </NavigationProvider>
  );
}

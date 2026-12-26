import { ExternalLink } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { openAddress } from '@/features/notes/open-address';
import { useHubAddress } from '@/hub/use-hub-address';

import { viewAddress, type PagePlace } from './page-place';

export function OpenInBrowser({ place }: { readonly place: PagePlace }) {
  const hubAddress = useHubAddress();
  return (
    <Button
      look="ghost"
      width={44}
      height={44}
      p={0}
      aria-label="Open in the browser"
      icon={<ExternalLink size={20} />}
      onPress={() => void openAddress(viewAddress(hubAddress, place))}
    />
  );
}

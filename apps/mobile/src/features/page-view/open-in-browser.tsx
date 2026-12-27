import { t } from '@lingui/core/macro';
import { ExternalLink } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';

import { openAddress } from '@/features/notes/open-address';
import { useHubAddress } from '@/hub/use-hub-address';

import { viewAddress, type PagePlace } from './page-place';

export function OpenInBrowser({ place }: { readonly place: PagePlace }) {
  const hubAddress = useHubAddress();
  return (
    <IconButton
      label={t`Open in the browser`}
      icon={ExternalLink}
      onPress={() => void openAddress(viewAddress(hubAddress, place))}
    />
  );
}

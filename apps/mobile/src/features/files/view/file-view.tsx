import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';
import { PanelsTopLeft } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { useHasDetails } from '@/navigation/layout-store';

import { openFilePage } from '../page/open-file-page';
import { ContentView } from './content-view';
import { useViewOfFile } from './viewed';

type FileViewProps = { readonly file: HubFile; readonly inRow: boolean };

export function FileView({ file, inRow }: FileViewProps) {
  const isBeside = useHasDetails();
  const viewed = useViewOfFile(file);
  const openPage = () => void openFilePage(file.id);
  if (!file.isPage) return <ContentView viewed={viewed} inRow={inRow} onReadHere={openPage} />;
  return (
    <Button
      self={inRow ? 'flex-start' : 'stretch'}
      justify="flex-start"
      look={isBeside ? 'outline' : 'primary'}
      icon={PanelsTopLeft}
      onPress={openPage}
    >{t`Open the page`}</Button>
  );
}

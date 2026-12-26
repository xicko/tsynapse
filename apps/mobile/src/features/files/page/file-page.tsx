import { ExternalLink, Info } from '@tamagui/lucide-icons';
import type { File as HubFile } from '@tsynapse/api';
import { Button, EmptyState, Reveal } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState, type ReactNode } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { useReach } from '@/events/use-reach';
import { PageWithBar } from '@/features/agents/bottom-bar';
import { OpenInBrowser } from '@/features/page-view/open-in-browser';
import { PageContent } from '@/features/page-view/page-content';
import type { FrameState } from '@/features/page-view/page-frame-props';
import { PageHead } from '@/features/page-view/page-head';
import { BesideList } from '@/navigation/details/beside-list';
import { useShownItem } from '@/navigation/details/shown-item';
import { SidePanel, usePanelPlace } from '@/navigation/side-panel/side-panel';
import { QueryView } from '@/queries/query-view';

import { useFile } from '../files-queries';

import { forgetWantedCopy, useCopyOnPhone } from './copy-on-phone';
import { closeFilePage } from './open-file-page';

const words = { heading: 'The page offers this text', take: 'Copy it' };

function Actions({ file }: { readonly file: HubFile }) {
  const isPanel = usePanelPlace() !== undefined;
  return (
    <XStack>
      {isPanel ? null : (
        <Button
          look="ghost"
          width={44}
          height={44}
          p={0}
          aria-label="Details, download and share"
          icon={<Info size={20} />}
          onPress={() => void SheetManager.show('file-sheet', { payload: { fileId: file.id } })}
        />
      )}
      <OpenInBrowser place={`/files/${file.id}/page`} />
    </XStack>
  );
}

type CopyButtonProps = {
  readonly onPress: (() => void) | undefined;
  readonly isLast: boolean;
};

function CopyButton({ onPress, isLast }: CopyButtonProps) {
  const { bottom } = useSafeAreaInsets();
  return (
    <Reveal open={onPress !== undefined}>
      <View items="center" px="$4" pt="$2" pb={16 + (isLast ? bottom : 0)}>
        <Button icon={ExternalLink} disabled={!onPress} onPress={onPress}>
          Open the copy on this phone
        </Button>
      </View>
    </Reveal>
  );
}

function FilePage({ fileId }: { readonly fileId: string }) {
  const query = useFile(fileId);
  const reach = useReach();
  const [frame, setFrame] = useState<FrameState>('loading');
  const file = query.data;
  const isAway = reach !== 'ok' || query.failureCount > 0 || query.isError;
  const isNoPage = file !== undefined && !file.isPage;
  const isLost = frame === 'failed' || (frame === 'loading' && (isAway || isNoPage));
  const openCopy = useCopyOnPhone(fileId, isLost);
  const follow = (state: FrameState) => {
    setFrame(state);
    if (state === 'shown') forgetWantedCopy(fileId);
  };
  return (
    <View flex={1} bg="$background">
      <PageWithBar>
        <PageHead title={file?.name ?? 'Page'} back="Back to the file" onClose={closeFilePage}>
          {file?.isPage ? <Actions file={file} /> : null}
        </PageHead>
        <QueryView query={query} loading="Getting the page…" failed="Could not get the page">
          {({ id, name, isPage }) =>
            isPage ? (
              <PageContent
                place={`/files/${id}/page`}
                title={name}
                words={words}
                onTake={(offered) => void copyText(offered, 'Text')}
                onState={follow}
              />
            ) : (
              <EmptyState
                title="This file cannot be shown as a page"
                message="It is too large, or it holds no text. Download it instead."
              />
            )
          }
        </QueryView>
        <CopyButton onPress={openCopy} isLast={!file?.isPage} />
      </PageWithBar>
    </View>
  );
}

type FileBesideProps = { readonly entryId: string; readonly children: ReactNode };

export function FileBeside({ entryId, children }: FileBesideProps) {
  const isOpen = useShownItem('page').isShown(entryId) === true;
  return (
    <SidePanel label="Page" panel={isOpen ? <FilePage key={entryId} fileId={entryId} /> : null}>
      {children}
    </SidePanel>
  );
}

export function FilePageScreen() {
  const { fileId } = useLocalSearchParams<{ fileId: string }>();
  return (
    <BesideList list="/storage" itemId={fileId} as="page" within={fileId}>
      <FilePage fileId={fileId} />
    </BesideList>
  );
}

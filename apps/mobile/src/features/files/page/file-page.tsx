import { t } from '@lingui/core/macro';
import { ExternalLink, Info } from '@tamagui/lucide-icons';
import type { File as HubFile } from '@tsynapse/api';
import { Button, EmptyState, IconButton, Reveal, scale, Text } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState, type ReactNode } from 'react';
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
import { openSheet } from '@/sheets/open-sheet';

import { fileIsGone } from '../entry-text';
import { useFile } from '../files-queries';
import { DocumentPages } from '../view/document/document-pages';
import { viewKindOf } from '../view/view-kind';

import { forgetWantedCopy, useCopyOnPhone } from './copy-on-phone';
import { closeFilePage } from './open-file-page';

const words = { heading: t`The page offers this text`, take: t`Copy it` };

type ActionsProps = { readonly file: HubFile; readonly place: string | undefined };

function Actions({ file, place }: ActionsProps) {
  const isPanel = usePanelPlace() !== undefined;
  return (
    <XStack items="center">
      {place === undefined ? null : (
        <Text px="$2" fontSize="$2" color="$textMuted">
          {place}
        </Text>
      )}
      {isPanel ? null : (
        <IconButton
          label={t`Details, download and share`}
          icon={Info}
          onPress={() => void openSheet('file-sheet', { fileId: file.id })}
        />
      )}
      {file.isPage ? <OpenInBrowser place={`/files/${file.id}/page`} /> : null}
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
      <View items="center" px="$4" pt="$2" pb={scale.space[4] + (isLast ? bottom : 0)}>
        <Button
          icon={ExternalLink}
          disabled={!onPress}
          onPress={onPress}
        >{t`Open the copy on this phone`}</Button>
      </View>
    </Reveal>
  );
}

const isDocument = (file: HubFile) =>
  DocumentPages !== undefined && viewKindOf(file) === 'document';

function FilePage({ fileId }: { readonly fileId: string }) {
  const query = useFile(fileId);
  const reach = useReach();
  const [frame, setFrame] = useState<FrameState>('loading');
  const [place, setPlace] = useState<string>();
  const file = query.data;
  const isAway = reach !== 'ok' || query.failureCount > 0 || query.isError;
  const opensHere = file !== undefined && (file.isPage || isDocument(file));
  const isNoPage = file !== undefined && !opensHere;
  const isLost = frame === 'failed' || (frame === 'loading' && (isAway || isNoPage));
  const openCopy = useCopyOnPhone(fileId, isLost);
  const follow = (state: FrameState) => {
    setFrame(state);
    if (state === 'shown') forgetWantedCopy(fileId);
  };
  return (
    <View flex={1} bg="$background">
      <PageWithBar>
        <PageHead title={file?.name ?? t`Page`} back={t`Back to the file`} onClose={closeFilePage}>
          {opensHere ? <Actions file={file} place={place} /> : null}
        </PageHead>
        <QueryView
          query={query}
          loading={t`Getting the page…`}
          failed={t`Could not get the page`}
          gone={fileIsGone}
        >
          {(shown) =>
            shown.isPage ? (
              <PageContent
                place={`/files/${shown.id}/page`}
                title={shown.name}
                words={words}
                onTake={(offered) => void copyText(offered, t`Text`)}
                onState={follow}
              />
            ) : DocumentPages && isDocument(shown) ? (
              <DocumentPages file={shown} onState={follow} onPage={setPlace} />
            ) : (
              <EmptyState
                title={t`This file cannot be shown as a page`}
                message={t`It is too large, or it holds no text. Download it instead.`}
              />
            )
          }
        </QueryView>
        <CopyButton onPress={openCopy} isLast={!opensHere} />
      </PageWithBar>
    </View>
  );
}

type FileBesideProps = { readonly entryId: string; readonly children: ReactNode };

export function FileBeside({ entryId, children }: FileBesideProps) {
  const isOpen = useShownItem('page').isShown(entryId) === true;
  return (
    <SidePanel label={t`Page`} panel={isOpen ? <FilePage key={entryId} fileId={entryId} /> : null}>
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

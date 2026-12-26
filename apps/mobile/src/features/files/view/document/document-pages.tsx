import type { File as HubFile } from '@tsynapse/api';
import { ErrorState, LoadingState, motion } from '@tsynapse/ui';
import { useState, type ComponentType } from 'react';
import { StyleSheet } from 'react-native';
import Animated from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useTheme, View } from 'tamagui';

import { askToOpen } from '@/features/terminals/pane/open-link';

import { OpenElsewhere } from '../open-elsewhere';
import { readDecoder } from './decoders';
import type { DocumentPagesProps } from './document-pages-props';
import type { ReaderProblem } from './reader-types';
import ReaderView from './reader-view';
import { useParts } from './use-parts';

const reasons: Readonly<Record<ReaderProblem, string>> = {
  locked: 'It asks for a password. Another app may be able to show it.',
  broken: 'It is damaged, or it needs more memory than this phone gives it.',
  unreachable: 'The hub did not answer.',
};

const isOwnPage = ({ url }: { readonly url: string }) => __DEV__ || url.startsWith('file:');

const locked = {
  useExpoDOMWebView: false,
  domStorageEnabled: false,
  allowFileAccess: false,
  allowUniversalAccessFromFileURLs: false,
  geolocationEnabled: false,
  incognito: true,
  javaScriptCanOpenWindowsAutomatically: false,
  mediaCapturePermissionGrantType: 'deny',
  allowsLinkPreview: false,
  webviewDebuggingEnabled: __DEV__,
  onShouldStartLoadWithRequest: isOwnPage,
  contentInsetAdjustmentBehavior: 'never',
  scrollEnabled: false,
  bounces: false,
  overScrollMode: 'never',
  nestedScrollEnabled: true,
} as const;

type ProblemProps = {
  readonly file: HubFile;
  readonly problem: ReaderProblem;
  readonly onRetry: () => void;
};

function Problem({ file, problem, onRetry }: ProblemProps) {
  return (
    <View flex={1}>
      <ErrorState title="Could not show the PDF" message={reasons[problem]} onRetry={onRetry} />
      {problem === 'unreachable' ? null : (
        <View items="center" px="$4" pb={100}>
          <OpenElsewhere file={file} inRow />
        </View>
      )}
    </View>
  );
}

function Pages({ file, onState, onPage }: DocumentPagesProps) {
  const readPart = useParts(file.id);
  const { bottom } = useSafeAreaInsets();
  const { background } = useTheme();
  const [isShown, setShown] = useState(false);
  const [problem, setProblem] = useState<ReaderProblem>();
  const fail = (next: ReaderProblem) => {
    setShown(false);
    setProblem(next);
    onState('failed');
  };
  const retry = () => {
    setProblem(undefined);
    onState('loading');
  };
  const giveUp = () => fail('broken');

  if (problem) return <Problem file={file} problem={problem} onRetry={retry} />;
  return (
    <View flex={1} pb={bottom}>
      {isShown ? null : (
        <View position="absolute" inset={0}>
          <LoadingState message="Opening the PDF…" />
        </View>
      )}
      <Animated.View style={[styles.pages, { opacity: isShown ? 1 : 0 }]}>
        <ReaderView
          dom={{
            ...locked,
            style: styles.view,
            onRenderProcessGone: giveUp,
            onContentProcessDidTerminate: giveUp,
          }}
          label={file.name}
          background={background.val}
          sizeBytes={file.sizeBytes}
          readPart={readPart}
          readDecoder={readDecoder}
          onPage={(page, pages) => {
            if (!isShown) onState('shown');
            setShown(true);
            onPage(`${page} of ${pages}`);
          }}
          onProblem={fail}
          onLink={(address) => void askToOpen(address)}
        />
      </Animated.View>
    </View>
  );
}

export const DocumentPages: ComponentType<DocumentPagesProps> | undefined = Pages;

const styles = StyleSheet.create({
  pages: { flex: 1, transitionProperty: 'opacity', transitionDuration: motion.quick },
  view: { flex: 1, backgroundColor: 'transparent' },
});

import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';
import { ErrorState, LoadingState, motion } from '@tsynapse/ui';
import { useState, type ComponentType } from 'react';
import { StyleSheet } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useTheme, View } from 'tamagui';

import { askToOpen } from '@/features/terminals/pane/open-link';

import { OpenElsewhere } from '../open-elsewhere';
import { readDecoder } from './decoders';
import type { DocumentPagesProps } from './document-pages-props';
import type { ReaderProblem } from './reader-types';
import ReaderView from './reader-view';
import { useParts } from './use-parts';
import { usePatience } from './use-patience';

const reasons: Readonly<Record<ReaderProblem, string>> = {
  locked: t`It asks for a password. Another app may be able to show it.`,
  broken: t`It is damaged, or it needs more memory than this phone gives it.`,
  unreachable: t`The hub did not answer.`,
  silent: t`It did not open in time. Another app may be able to show it.`,
};

type ProblemProps = {
  readonly file: HubFile;
  readonly problem: ReaderProblem;
  readonly onRetry: () => void;
};

function Problem({ file, problem, onRetry }: ProblemProps) {
  return (
    <ErrorState
      title={t`Could not show the PDF`}
      message={reasons[problem]}
      onRetry={problem === 'locked' ? undefined : onRetry}
    >
      {problem === 'unreachable' ? null : <OpenElsewhere file={file} place="middle" />}
    </ErrorState>
  );
}

function Pages({ file, onState, onPage }: DocumentPagesProps) {
  const { bottom } = useSafeAreaInsets();
  const { background } = useTheme();
  const isCalm = useReducedMotion();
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
  const readPart = usePatience(!isShown && !problem, useParts(file.id), () => fail('silent'));

  if (problem) return <Problem file={file} problem={problem} onRetry={retry} />;
  return (
    <View flex={1} pb={bottom}>
      <ReaderView
        dom={{
          style: styles.view,
          contentInsetAdjustmentBehavior: 'never',
          scrollEnabled: false,
          bounces: false,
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
          onPage(t`${page} of ${pages}`);
        }}
        onProblem={fail}
        onLink={(address) => void askToOpen(address)}
      />
      <Animated.View
        style={[
          styles.cover,
          {
            backgroundColor: background.val,
            opacity: isShown ? 0 : 1,
            transitionProperty: 'opacity',
            transitionDuration: isCalm ? 0 : motion.quick,
          },
        ]}
      >
        {isShown ? null : <LoadingState message={t`Opening the PDF…`} />}
      </Animated.View>
    </View>
  );
}

export const DocumentPages: ComponentType<DocumentPagesProps> | undefined = Pages;

const styles = StyleSheet.create({
  cover: {
    ...StyleSheet.absoluteFill,
    pointerEvents: 'none',
  },
  view: { flex: 1, backgroundColor: 'transparent' },
});

import { t } from '@lingui/core/macro';
import { ErrorState, LoadingState, motion } from '@tsynapse/ui';
import { useState } from 'react';
import { StyleSheet } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { WebView } from 'react-native-webview';
import { View } from 'tamagui';

import { useHubAddress } from '@/hub/use-hub-address';

import { framedAddress, staysInPage } from './page-place';
import type { FrameState, PageFrameProps } from './page-frame-props';
import { NoisyPage } from './noisy-page';
import { useOffers } from './use-offers';

const everyAddressAsksUs = ['*'];
const locked = {
  domStorageEnabled: false,
  allowFileAccess: false,
  allowFileAccessFromFileURLs: false,
  allowUniversalAccessFromFileURLs: false,
  geolocationEnabled: false,
  incognito: true,
  cacheEnabled: false,
  sharedCookiesEnabled: false,
  thirdPartyCookiesEnabled: false,
  javaScriptCanOpenWindowsAutomatically: false,
  mediaCapturePermissionGrantType: 'deny',
  allowsLinkPreview: false,
  webviewDebuggingEnabled: false,
} as const;
const openNothing = () => undefined;

export function PageFrame({ place, title, onOffered, onState }: PageFrameProps) {
  const hubAddress = useHubAddress();
  const isCalm = useReducedMotion();
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<FrameState>('loading');
  const change = (next: FrameState) => {
    setState(next);
    onState?.(next);
  };
  const fail = () => change('failed');
  const openAgain = () => {
    setAttempt(attempt + 1);
    change('loading');
  };
  const { hear, isNoisy, listenAgain } = useOffers(onOffered);

  if (isNoisy) {
    return (
      <NoisyPage
        onRetry={() => {
          listenAgain();
          openAgain();
        }}
      />
    );
  }
  if (state === 'failed') {
    return (
      <ErrorState
        title={t`Could not show the page`}
        message={t`The hub did not answer, or the page needs more memory than this phone gives it.`}
        onRetry={openAgain}
      />
    );
  }
  return (
    <View flex={1}>
      {state === 'loading' ? (
        <View position="absolute" inset={0}>
          <LoadingState message={t`Opening the page…`} />
        </View>
      ) : null}
      <Animated.View
        style={[
          styles.page,
          {
            opacity: state === 'shown' ? 1 : 0,
            transitionProperty: 'opacity',
            transitionDuration: isCalm ? 0 : motion.quick,
          },
        ]}
      >
        <WebView
          key={attempt}
          {...locked}
          aria-label={title}
          source={{ uri: framedAddress(hubAddress, place) }}
          originWhitelist={everyAddressAsksUs}
          onShouldStartLoadWithRequest={({ url }) => staysInPage(url, hubAddress, place)}
          onOpenWindow={openNothing}
          onMessage={({ nativeEvent }) => hear(nativeEvent.data)}
          onLoad={() => change('shown')}
          onError={fail}
          onHttpError={fail}
          onRenderProcessGone={fail}
          onContentProcessDidTerminate={fail}
          bounces={false}
          overScrollMode="never"
          nestedScrollEnabled
          style={styles.page}
        />
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({ page: { flex: 1, backgroundColor: 'transparent' } });

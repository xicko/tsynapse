import { ErrorState, LoadingState, motion } from '@tsynapse/ui';
import { useState } from 'react';
import { StyleSheet } from 'react-native';
import Animated from 'react-native-reanimated';
import { WebView } from 'react-native-webview';
import { View } from 'tamagui';

import { useHubAddress } from '@/hub/use-hub-address';

import { framedAddress, staysInPage } from './page-address';
import type { PageFrameProps } from './page-frame-props';
import { offeredBy } from './reply';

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

export function PageFrame({ pageId, title, onOffered }: PageFrameProps) {
  const hubAddress = useHubAddress();
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<'loading' | 'shown' | 'failed'>('loading');
  const fail = () => setState('failed');

  if (state === 'failed') {
    return (
      <ErrorState
        title="Could not show the page"
        message="The hub did not answer, or the page needs more memory than this phone gives it."
        onRetry={() => {
          setAttempt(attempt + 1);
          setState('loading');
        }}
      />
    );
  }
  return (
    <View flex={1}>
      {state === 'loading' ? (
        <View position="absolute" inset={0}>
          <LoadingState message="Opening the page…" />
        </View>
      ) : null}
      <Animated.View
        style={[
          styles.page,
          {
            opacity: state === 'shown' ? 1 : 0,
            transitionProperty: 'opacity',
            transitionDuration: motion.quick,
          },
        ]}
      >
        <WebView
          key={attempt}
          {...locked}
          aria-label={title}
          source={{ uri: framedAddress(hubAddress, pageId) }}
          originWhitelist={everyAddressAsksUs}
          onShouldStartLoadWithRequest={({ url }) => staysInPage(url, hubAddress, pageId)}
          onOpenWindow={openNothing}
          onMessage={({ nativeEvent }) => {
            const text = offeredBy(nativeEvent.data);
            if (text !== undefined) onOffered(text);
          }}
          onLoad={() => setState('shown')}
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

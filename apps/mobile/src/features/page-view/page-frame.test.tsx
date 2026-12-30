import { screen } from '@testing-library/react-native';
import type { ComponentProps } from 'react';
import type { WebView } from 'react-native-webview';

import { renderInApp } from '@/testing/render-in-app';

import { PageFrame } from './page-frame';

jest.mock('@/hub/use-hub-address', () => ({ useHubAddress: () => 'http://hub.test:7420' }));

const page = 'http://hub.test:7420/api/v1/agent-pages/one/view';

test('on a phone the web view of a page reaches nothing of the phone, and no link leaves it', () => {
  renderInApp(<PageFrame place="/agent-pages/one" title="Plan" onOffered={jest.fn()} />);
  const { props } = screen.getByTestId('web view');
  for (const right of [
    'domStorageEnabled',
    'allowFileAccess',
    'allowFileAccessFromFileURLs',
    'allowUniversalAccessFromFileURLs',
    'geolocationEnabled',
    'cacheEnabled',
    'sharedCookiesEnabled',
    'thirdPartyCookiesEnabled',
    'javaScriptCanOpenWindowsAutomatically',
    'allowsLinkPreview',
    'webviewDebuggingEnabled',
  ]) {
    expect([right, props[right]]).toEqual([right, false]);
  }
  expect(props.incognito).toBe(true);
  expect(props.mediaCapturePermissionGrantType).toBe('deny');
  const isOpened = (url: string) =>
    (props as ComponentProps<typeof WebView>).onShouldStartLoadWithRequest?.({ url } as never);
  expect(isOpened(page)).toBe(true);
  for (const elsewhere of [
    'https://example.com',
    'http://hub.test:7420',
    'file:///data',
    'tel:1',
  ]) {
    expect([elsewhere, isOpened(elsewhere)]).toEqual([elsewhere, false]);
  }
});

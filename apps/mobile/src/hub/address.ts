import { t } from '@lingui/core/macro';
const defaultPort = '7420';
const withScheme = /^[a-z][a-z\d+.-]*:\/\//i;
const bareIPv6 = /^[\da-f]*:[\da-f]*:[\da-f:]*$/i;
const endsWithPort = /:\d+$/;
const loopbackHosts = new Set(['localhost', '127.0.0.1', '[::1]']);

type HubAddress =
  | { readonly url: string; readonly problem?: undefined }
  | { readonly url?: undefined; readonly problem: string };

function complete(text: string): string {
  if (withScheme.test(text)) return text;
  const host = bareIPv6.test(text) ? `[${text}]` : text;
  const [authority = ''] = host.split(/[/?#]/);
  return endsWithPort.test(authority) ? `http://${host}` : `http://${authority}:${defaultPort}`;
}

export function parseHubAddress(input: string): HubAddress {
  const text = input.trim();
  if (text === '') return { problem: t`Enter the address of your hub.` };
  let url: URL;
  try {
    url = new URL(complete(text));
  } catch {
    return { problem: t`This is not an address.` };
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    return { problem: t`The address must start with http:// or https://.` };
  }
  if (url.username || url.password) {
    return { problem: t`Leave the user name and password out of the address.` };
  }
  return { url: `${url.protocol}//${url.host}` };
}

export function isLoopback(hubUrl: string): boolean {
  return loopbackHosts.has(new URL(hubUrl).hostname);
}

import { drawInBrowser } from '@/testing/draw-in-browser';

import { createReader } from './reader';
import ReaderView from './reader-view';

jest.mock('./reader', () => ({ createReader: jest.fn() }));

const inDevelopment = __DEV__;
const rules = () =>
  [...document.head.querySelectorAll('meta[http-equiv="Content-Security-Policy"]')].map((rule) =>
    rule.getAttribute('content'),
  );

afterEach(() => {
  Object.assign(globalThis, { __DEV__: inDevelopment });
  Reflect.deleteProperty(window, 'navigation');
});

test('the page of a PDF locks itself before it reads the PDF', async () => {
  Object.assign(globalThis, { __DEV__: false });
  const navigation = new EventTarget();
  Object.assign(window, { navigation });
  const goes = (hashChange: boolean) =>
    navigation.dispatchEvent(
      Object.assign(new Event('navigate', { cancelable: true }), { hashChange }),
    );
  const whileItReads: unknown[] = [];
  jest.mocked(createReader).mockImplementation(() => {
    whileItReads.push(rules().length, goes(false), goes(true));
    return () => undefined;
  });
  const remove = await drawInBrowser(
    <ReaderView
      label="Plan"
      background="white"
      sizeBytes={1}
      readPart={jest.fn()}
      readDecoder={jest.fn()}
      onPage={jest.fn()}
      onProblem={jest.fn()}
      onLink={jest.fn()}
    />,
  );
  expect(whileItReads).toEqual([1, false, true]);
  const [rule] = rules();
  expect(rule).toContain("default-src 'none'");
  expect(rule).not.toMatch(/https?:|\*|connect-src/);
  await remove();
});

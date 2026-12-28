import { bringNewPage, bringScreens } from './new-page-files';

const start = (release: string) => `<!doctype html><html><head>
<meta name="release" content="${release}">
<link rel="icon" href="/favicon.ico"/>
<link rel="preload" href="/_expo/static/css/a-1.css" as="style">
<link rel="stylesheet" href="/_expo/static/css/a-1.css">
<link rel="preload" as="script" href="/_expo/static/js/web/app-2.js">
</head><body><script type="application/json" id="screens">["/_expo/static/js/web/[deviceId]-2.js"]</script>
<script src="/_expo/static/js/web/index-2.js" defer></script></body></html>`;

const asked: string[] = [];
const ask = jest.fn<Promise<Response>, [string, RequestInit]>();
const usual = globalThis.fetch;

const answer = (text: string, ok = true) =>
  ({
    ok,
    status: ok ? 200 : 404,
    text: () => Promise.resolve(text),
    arrayBuffer: () => Promise.resolve(new ArrayBuffer(0)),
  }) as Response;

beforeEach(() => {
  asked.length = 0;
  ask.mockReset();
  document.head.innerHTML = '<meta name="release" content="1.0.0">';
  ask.mockImplementation((address) => {
    asked.push(address);
    return Promise.resolve(answer(start('1.1.0')));
  });
  globalThis.fetch = ask as unknown as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = usual;
  document.head.replaceChildren();
});

test('the new start page names the files that come before it', async () => {
  await expect(bringNewPage()).resolves.toBe(true);
  expect(asked).toEqual([
    '/',
    '/_expo/static/js/web/index-2.js',
    '/_expo/static/css/a-1.css',
    '/_expo/static/js/web/app-2.js',
    '/_expo/static/js/web/[deviceId]-2.js',
  ]);
  expect(ask.mock.calls[0]?.[1]).toEqual({ cache: 'no-cache' });
});

test('two that ask at the same time wait for the same files', async () => {
  await Promise.all([bringNewPage(), bringNewPage()]);
  expect(asked.filter((address) => address === '/')).toHaveLength(1);
});

test('the page that is open already brings nothing', async () => {
  ask.mockResolvedValue(answer(start('1.0.0')));
  await expect(bringNewPage()).resolves.toBe(false);
  expect(ask).toHaveBeenCalledTimes(1);
});

test('a file that is gone is a failure, and the next time begins anew', async () => {
  ask.mockResolvedValueOnce(answer(start('1.1.0'))).mockResolvedValueOnce(answer('', false));
  await expect(bringNewPage()).rejects.toThrow('404');
  await expect(bringNewPage()).resolves.toBe(true);
});

test('the screens that the open page has not loaded come one after another', async () => {
  document.body.innerHTML =
    '<script type="application/json" id="screens">["/a.js","/b.png"]</script>';
  await bringScreens();
  expect(ask.mock.calls).toEqual([
    ['/a.js', { priority: 'low' }],
    ['/b.png', { priority: 'low' }],
  ]);
  document.body.replaceChildren();
  await bringScreens();
  expect(ask).toHaveBeenCalledTimes(2);
});

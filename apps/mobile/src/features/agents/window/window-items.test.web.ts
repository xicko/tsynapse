import { windowItems } from './window-items.web';

const mockToast = jest.fn();
const mockOpenSession = jest.fn(() => Promise.resolve());
let mockTouch = false;
let mockDesktop = false;

jest.mock('@tsynapse/ui', () => ({ showToast: (toast: object) => void mockToast(toast) }));
jest.mock('@/desktop/shell', () => ({
  findShell: () => (mockDesktop ? { openSession: mockOpenSession } : undefined),
}));
jest.mock('@/features/terminals/uses-touch', () => ({ usesTouch: () => mockTouch }));

const session = '01940000-0000-7000-8000-000000000001';
const run = () => {
  for (const item of windowItems(session)) item.run();
};

type Opened = { location: { href: string; replace: (address: string) => void }; focus: () => void };

function opensAt(href: string): Opened {
  const location = {
    href,
    replace: (address: string) => {
      location.href = address;
    },
  };
  const opened = { location, focus: jest.fn() };
  jest.spyOn(window, 'open').mockReturnValue(opened as unknown as Window);
  return opened;
}

beforeEach(() => {
  mockTouch = false;
  mockToast.mockClear();
  mockDesktop = false;
});

afterEach(() => {
  window.name = '';
  jest.restoreAllMocks();
});

test('a window that is open already comes to the front as it is', () => {
  const opened = opensAt('about:blank');
  run();
  expect(opened.location.href).toBe(`/agents/${session}`);
  opened.location.href = `http://hub.test/agents/changes/${session}`;
  run();
  expect(opened.location.href).toBe(`http://hub.test/agents/changes/${session}`);
  expect(opened.focus).toHaveBeenCalledTimes(2);
});

test('the desktop app opens the window itself', () => {
  mockDesktop = true;
  const open = jest.spyOn(window, 'open');
  run();
  expect(mockOpenSession).toHaveBeenCalledWith(session);
  expect(open).not.toHaveBeenCalled();
});

test('a blocked window is said', () => {
  jest.spyOn(window, 'open').mockReturnValue(null);
  run();
  expect(mockToast).toHaveBeenCalledWith(
    expect.objectContaining({ title: 'The browser blocked the window' }),
  );
});

test('neither a touch screen nor a window of its own offers one', () => {
  expect(windowItems(session)).toHaveLength(1);
  mockTouch = true;
  expect(windowItems(session)).toEqual([]);
  mockTouch = false;
  window.name = `session-${session}`;
  expect(windowItems(session)).toEqual([]);
});

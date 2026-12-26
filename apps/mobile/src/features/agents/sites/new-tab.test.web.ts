import { showToast } from '@tsynapse/ui';

import { newTab } from './new-tab';

jest.mock('@tsynapse/ui', () => ({ showToast: jest.fn() }));

const openTab = jest.spyOn(window, 'open');

function blankTab() {
  const blank = {
    opener: window as Window | null,
    document: { title: '' },
    location: { replace: jest.fn() },
    close: jest.fn(),
  };
  openTab.mockReturnValueOnce(blank as unknown as Window);
  return blank;
}

test('the tab opens at the press, without a way back to the app', async () => {
  const blank = blankTab();
  const tab = newTab();
  expect(openTab).toHaveBeenLastCalledWith('about:blank', '_blank');
  expect(blank.opener).toBeNull();
  await tab.show('http://100.64.0.7:40001/');
  expect(blank.location.replace).toHaveBeenCalledWith('http://100.64.0.7:40001/');
});

test('a browser that blocks the tab is named', async () => {
  openTab.mockReturnValueOnce(null);
  await newTab().show('http://100.64.0.7:40001/');
  expect(showToast).toHaveBeenCalledWith(
    expect.objectContaining({ title: 'The browser blocked the tab' }),
  );
});

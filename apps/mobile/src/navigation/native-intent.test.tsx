import { act, screen } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';

import { redirectSystemPath } from '@/app/+native-intent';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

const hub = installFakeHub();
const path = 'tsynapse://notifications';

test('a link from outside is followed after the open sheet is gone', async () => {
  renderWithHub(hub, <></>);
  let answer: boolean | undefined;
  act(() => {
    void confirm({
      title: 'Delete the job?',
      message: 'Its runs go too.',
      confirmLabel: 'Delete',
      icon: 'delete',
      because: 'lost',
    }).then((given) => (answer = given));
  });
  expect(await screen.findByText('Its runs go too.')).toBeOnTheScreen();
  const followed = await act(async () => redirectSystemPath?.({ path, initial: false }));
  expect({ followed, answer }).toEqual({ followed: path, answer: false });
  expect(screen.queryByText('Its runs go too.')).toBeNull();
});

test('the link that starts the app is followed at once', () => {
  expect(redirectSystemPath?.({ path, initial: true })).toBe(path);
});

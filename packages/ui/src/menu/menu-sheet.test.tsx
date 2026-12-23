import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { Row } from '../components/list';
import { renderThemed } from '../testing/render';
import { WithSheets } from '../testing/sheets';

const wake = jest.fn();
const remove = jest.fn();

function renderRow() {
  renderThemed(
    <WithSheets>
      <Row
        title="laptop"
        onPress={() => undefined}
        actions={[
          { name: 'wake', label: 'Wake', blocked: 'It is on', run: wake },
          { name: 'delete', label: 'Delete', danger: true, run: remove },
        ]}
      />
    </WithSheets>,
  );
  return screen.getByRole('button', { name: 'laptop' });
}

beforeEach(() => jest.clearAllMocks());

test('a long press shows what can be done and why something cannot', async () => {
  fireEvent(renderRow(), 'longPress');
  fireEvent.press(await screen.findByRole('button', { name: 'Wake, It is on' }));
  expect(wake).not.toHaveBeenCalled();
  fireEvent.press(screen.getByRole('button', { name: 'Delete' }));
  await waitFor(() => expect(remove).toHaveBeenCalledTimes(1));
  expect(screen.queryByRole('button', { name: 'Delete' })).toBeNull();
});

test('a screen reader offers what is possible without the menu', () => {
  const row = renderRow();
  expect(row).toHaveProp('accessibilityActions', [{ name: 'delete', label: 'Delete' }]);
  act(() => {
    fireEvent(row, 'accessibilityAction', { nativeEvent: { actionName: 'delete' } });
  });
  expect(remove).toHaveBeenCalledTimes(1);
});

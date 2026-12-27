import { screen, userEvent } from '@testing-library/react-native';
import { PixelRatio, Text } from 'react-native';

import { renderThemed } from '../testing/render';
import { Group } from './group';
import { Row, RowButton, SwitchRow } from './list';

const toggle = () => screen.getByRole('switch', { name: 'Alerts' });

afterEach(() => jest.restoreAllMocks());

test('a row reads its title and detail and opens', async () => {
  const open = jest.fn();
  renderThemed(
    <Group>
      <Row icon="hub" title="Hub" detail="home-hub" onPress={open} />
    </Group>,
  );
  await userEvent.press(screen.getByRole('button', { name: 'Hub, home-hub' }));
  expect(open).toHaveBeenCalledTimes(1);
});

test('a busy row does nothing', async () => {
  const open = jest.fn();
  renderThemed(<Row icon="hub" title="Hub" busy onPress={open} />);
  await userEvent.press(screen.getByRole('button', { name: 'Hub' }));
  expect(open).not.toHaveBeenCalled();
});

test.each([{ busy: true }, { disabled: true }])(
  'a row of its own parts does nothing while it is %p',
  async (state) => {
    const open = jest.fn();
    renderThemed(
      <RowButton title="Hub" {...state} onPress={open}>
        <Text>home-hub</Text>
      </RowButton>,
    );
    await userEvent.press(screen.getByRole('button'));
    expect(open).not.toHaveBeenCalled();
  },
);

test('a switch that is wrong says why and can still be changed', async () => {
  const change = jest.fn();
  renderThemed(
    <SwitchRow icon="notifications" label="Alerts" problem="Not saved" value onChange={change} />,
  );
  await userEvent.press(screen.getByRole('switch', { name: 'Alerts, Not saved' }));
  expect(change).toHaveBeenCalledWith(false);
});

test('a switch with an icon beside it says what is wrong, too', async () => {
  const change = jest.fn();
  renderThemed(
    <SwitchRow
      icon="notifications"
      label="Alerts"
      problem="Not saved"
      value
      onInfo={jest.fn()}
      onChange={change}
    />,
  );
  expect(screen.getByText('Not saved')).toBeOnTheScreen();
  await userEvent.press(screen.getByRole('switch', { name: 'Alerts, Not saved' }));
  expect(change).toHaveBeenCalledWith(false);
});

test.each([undefined, jest.fn()])('a switch explains itself, not only to the eye', (onInfo) => {
  renderThemed(
    <SwitchRow
      label="Alerts"
      icon="notifications"
      hint="A message by day"
      value
      onInfo={onInfo}
      onChange={jest.fn()}
    />,
  );
  expect(toggle().props.accessibilityHint).toBe('A message by day');
});

test('a switch reports the other value and stays usable while it saves', async () => {
  const change = jest.fn();
  renderThemed(<SwitchRow icon="notifications" label="Alerts" value saving onChange={change} />);
  expect(toggle()).toBeChecked();
  expect(toggle()).toBeBusy();
  await userEvent.press(toggle());
  expect(change).toHaveBeenCalledWith(false);
});

test('a switch without a known value cannot be used and says so', async () => {
  const change = jest.fn();
  renderThemed(
    <SwitchRow icon="notifications" label="Alerts" value={undefined} onChange={change} />,
  );
  expect(screen.getByText('No data')).toBeOnTheScreen();
  await userEvent.press(toggle());
  expect(change).not.toHaveBeenCalled();
});

test('a switch that waits for its value is busy and says nothing yet', () => {
  renderThemed(
    <SwitchRow icon="notifications" label="Alerts" value={undefined} saving onChange={jest.fn()} />,
  );
  expect(toggle()).toBeBusy();
  expect(toggle()).toBeDisabled();
  expect(screen.queryByText('No data')).not.toBeOnTheScreen();
});

test('a switch can cut a long hint and show marks below it', () => {
  jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(1);
  renderThemed(
    <SwitchRow
      icon="notifications"
      label="Alerts"
      hint="Something long"
      hintLines={3}
      value
      onChange={jest.fn()}
    >
      <Text>Has scripts</Text>
    </SwitchRow>,
  );
  expect(screen.getByText('Something long')).toHaveProp('numberOfLines', 3);
  expect(screen.getByText('Has scripts')).toBeOnTheScreen();
});

test('the icon beside a switch says more and leaves the switch alone', async () => {
  const change = jest.fn();
  const say = jest.fn();
  renderThemed(
    <SwitchRow
      icon="notifications"
      label="Alerts"
      hint="By day"
      value
      onInfo={say}
      onChange={change}
    />,
  );
  await userEvent.press(screen.getByRole('button', { name: 'About Alerts' }));
  expect(say).toHaveBeenCalledWith('Alerts');
  expect(change).not.toHaveBeenCalled();
  expect(screen.getByText('By day')).toBeOnTheScreen();
  await userEvent.press(toggle());
  expect(change).toHaveBeenCalledWith(false);
});

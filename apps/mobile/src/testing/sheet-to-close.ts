import { screen, waitFor } from '@testing-library/react-native';

export function sheetToClose(textInSheet: string) {
  return waitFor(() => expect(screen.queryByText(textInSheet)).not.toBeOnTheScreen());
}

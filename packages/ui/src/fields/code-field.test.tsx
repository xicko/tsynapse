import { fireEvent, screen } from '@testing-library/react-native';
import { useState } from 'react';

import { renderThemed } from '../testing/render';
import { CodeField } from './code-field';

type CodeProps = { readonly onFull: (code: string) => void };

function Code({ onFull }: CodeProps) {
  const [code, setCode] = useState('');
  return <CodeField label="Code" value={code} onChange={setCode} onFull={onFull} />;
}

test('a pasted code loses all but its digits, and is handed on once when it is whole', () => {
  const onFull = jest.fn();
  renderThemed(<Code onFull={onFull} />);
  const field = screen.getByLabelText('Code');
  fireEvent.changeText(field, '48');
  expect(onFull).not.toHaveBeenCalled();
  fireEvent.changeText(field, 'Code: 481 920.');
  fireEvent.changeText(field, '4819207');
  expect(field).toHaveDisplayValue('481920');
  expect(onFull.mock.calls).toEqual([['481920']]);
});

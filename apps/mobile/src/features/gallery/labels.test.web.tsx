import { TextField } from '@tsynapse/ui';
import { DateField } from '@tsynapse/ui/dates/date-field';
import { CodeField } from '@tsynapse/ui/fields/code-field';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import { RangeSlider } from '@tsynapse/ui/fields/range-slider';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { SelectField } from '@tsynapse/ui/fields/select-field';
import { TextBox } from '@tsynapse/ui/fields/text-box';
import type { ReactElement } from 'react';

import { drawInBrowser } from '@/testing/draw-in-browser';

const label = 'Port';
const offers = [{ value: 'desk', label: 'Desk' }];
const off = { label, disabled: true, onChange: () => undefined };

const fields: Readonly<Record<string, () => ReactElement>> = {
  'a text': () => <TextField {...off} value="7420" />,
  'a longer text': () => <TextBox {...off} value="7420" minH={96} />,
  'a secret': () => <SecretField {...off} value="7420" />,
  'a number': () => <NumberField {...off} value={7420} />,
  'a code': () => <CodeField {...off} value="742000" />,
  'a choice': () => <SelectField {...off} value="desk" offers={offers} />,
  'a day': () => <DateField {...off} value="2026-12-26" />,
};

const labelOfField = () => document.querySelector('label');

test.each(Object.entries(fields))(
  'the label belongs to the field of %s, on a phone and in a window',
  async (_, draw) => {
    for (const width of [360, 1280]) {
      const leave = await drawInBrowser(draw(), width);
      const control = labelOfField()?.control;
      expect(labelOfField()?.textContent).toBe(label);
      expect(control?.getAttribute('aria-label')).toContain(label);
      expect(control?.matches(':disabled')).toBe(true);
      await leave();
    }
  },
);

test('the label of a span belongs to its first end, and the other one has an id of its own', async () => {
  const leave = await drawInBrowser(
    <RangeSlider
      label={label}
      value={[2, 8]}
      least={0}
      most={10}
      step={1}
      onChoose={() => undefined}
    />,
  );
  const [first, second] = [...document.querySelectorAll('[role=slider]')].map(({ id }) => id);
  expect(labelOfField()?.htmlFor).toBe(first);
  expect(second).not.toBe(first);
  await leave();
});

import { RuleTester } from 'eslint';
import { after, describe, it } from 'node:test';
import { parser } from 'typescript-eslint';

import { picturesInRows } from './pictures-in-rows.mjs';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.afterAll = after;

const tester = new RuleTester({
  languageOptions: { parser, parserOptions: { ecmaFeatures: { jsx: true } } },
});

const twice = [{ messageId: 'twice', data: { value: 'backup' } }];

tester.run('picture-once', picturesInRows['picture-once'], {
  valid: [
    '<Group><Row icon="backup" /><SwitchRow icon="lock" /></Group>',
    '<><Group><Row icon="backup" /></Group><Group><Row icon="backup" /></Group></>',
    '<Group>{isOn ? <Row icon="backup" /> : <SwitchRow icon="backup" />}</Group>',
    '<Group>{computers.map(({ id }) => <Row key={id} icon="computer" />)}</Group>',
  ],
  invalid: [
    { code: '<Group><Row icon="backup" /><InfoRow icon="backup" /></Group>', errors: twice },
    {
      code: '<Group><Row icon="backup" />{isOn ? <SwitchRow icon="backup" /> : null}</Group>',
      errors: twice,
    },
    {
      code: "<FactSection><FactRow icon={isOn ? 'lock' : 'backup'} /><FactRow icon=\"backup\" /></FactSection>",
      errors: twice,
    },
  ],
});

const named = [{ messageId: 'named' }];

tester.run('picture-by-name', picturesInRows['picture-by-name'], {
  valid: [
    '<Row icon="backup" />',
    '<Row icon={icon} />',
    '<Row icon={isFolder ? Folder : File} />',
    '<Button icon={Trash2} />',
  ],
  invalid: [
    { code: '<Row icon={Trash2} />', errors: named },
    { code: '<FactRow icon={Globe} label="Address" />', errors: named },
  ],
});

import { RuleTester } from 'eslint';
import { after, describe, it } from 'node:test';
import { parser } from 'typescript-eslint';

import { linesWithAnEnd } from './lines-with-an-end.mjs';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.afterAll = after;

const tester = new RuleTester({
  languageOptions: { parser, parserOptions: { ecmaFeatures: { jsx: true } } },
});

const errors = [{ messageId: 'found' }];

tester.run('end-has-room', linesWithAnEnd['end-has-room'], {
  valid: [
    '<XStack {...endGoesBelow}><Text {...textBeforeAnEnd()}>Off</Text><Button>Wake</Button></XStack>',
    '<XStack><Text flex={1}>Off</Text><Button icon={X} aria-label="Hide" /></XStack>',
    '<XStack><Button flex={1}>Cancel</Button><Button flex={1}>Send</Button></XStack>',
    '<XStack><Text flex={1}>Off</Text></XStack>',
  ],
  invalid: [
    { code: '<XStack><Text flex={1}>Off</Text><Button>Wake</Button></XStack>', errors },
    {
      code: '<XStack><Icon /><YStack flex={1} minW={0} />{isOff ? <Button>Wake</Button> : null}</XStack>',
      errors,
    },
    { code: '<XStack><Problem flex={1} />{again && <Button>Again</Button>}</XStack>', errors },
  ],
});

tester.run('wraps-on-phones', linesWithAnEnd['wraps-on-phones'], {
  valid: [
    '<XStack flexWrap="wrap"><Text grow={1} shrink={0} flexBasis={room} maxW="100%" /></XStack>',
    '<XStack flexWrap="wrap"><Text grow={1} shrink={1} flexBasis={0} /></XStack>',
    '<XStack><Text grow={1} shrink={1} flexBasis={room} /><Icon /></XStack>',
  ],
  invalid: [
    {
      code: '<XStack flexWrap="wrap"><Text grow={1} shrink={1} flexBasis={room} /><Button /></XStack>',
      errors,
    },
    {
      code: '<XStack {...endGoesBelow}><Text grow={1} shrink={1} flexBasis="50%" /><Keys /></XStack>',
      errors,
    },
  ],
});

import { RuleTester } from 'eslint';
import { after, describe, it } from 'node:test';
import { parser } from 'typescript-eslint';

import { ranksOfButtons } from './ranks-of-buttons.mjs';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.afterAll = after;

const tester = new RuleTester({
  languageOptions: { parser, parserOptions: { ecmaFeatures: { jsx: true } } },
});

const errors = [{ messageId: 'found' }];

tester.run('one-filled-button', ranksOfButtons['one-filled-button'], {
  valid: [
    '<XStack><Button look="outline">Later</Button><Button look="primary">Send</Button></XStack>',
    '<XStack>{isNew ? <Button look="primary">Add</Button> : <Button look="primary">Save</Button>}</XStack>',
    '<XStack><Button look={isBeside ? "outline" : "primary"}>Run</Button><Button look="primary">Send</Button></XStack>',
    '<YStack><Card><Button look="primary">Run</Button></Card><Card><Button look="primary">Run</Button></Card></YStack>',
    '<Joined><Button look="primary" icon={ArrowUp} /><Button look="primary" icon={ChevronDown} /></Joined>',
  ],
  invalid: [
    {
      code: '<XStack><Button look="primary">Send</Button><Button look="primary">Save</Button></XStack>',
      errors,
    },
    {
      code: '<><Button look="primary">Send</Button><Text /><WideButton look="primary">Save</WideButton></>',
      errors,
    },
  ],
});

tester.run('deleting-looks-the-same', ranksOfButtons['deleting-looks-the-same'], {
  valid: [
    '<DeleteButton onPress={remove} />',
    '<IconButton icon={Trash2} label="Delete the note" />',
    '<Button icon={Eraser}>Clear</Button>',
    '<Button icon={Trash2} aria-label="Delete the note" />',
    'const item = { name: "delete", label: "Delete", icon: Trash2, run }',
  ],
  invalid: [
    { code: '<Button look="outline" icon={Trash2}>Delete</Button>', errors },
    { code: '<QuietButton icon={pictures.delete}>Delete</QuietButton>', errors },
    { code: 'const action = { name: "delete", words: "Delete", icon: Trash2, run }', errors },
  ],
});

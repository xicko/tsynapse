import { generateMessageId } from '@lingui/message-utils/generateMessageId';

import menu from '../../../desktop/src-tauri/menu.json';

import { messages } from './mn.po';

const copiedPage = 'the page with what was copied';
const plain = (title: string) => title.replace(/…$/, '');
const asInTheApp = (title: string) => title.charAt(0) + plain(title).slice(1).toLowerCase();

test('the menu of the desktop has the words of the app, in both languages', () => {
  const { settings, back, help, view, pages } = menu;
  for (const { id, title, mn } of [settings, back, help, ...menu.new, ...view, ...pages]) {
    const context = id === 'page copied' ? copiedPage : undefined;
    const said = messages[String(generateMessageId(asInTheApp(title), context))];
    expect({ title, mn: plain(mn) }).toEqual({ title, mn: said });
  }
});

import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm, tamaguiConfig } from '@tsynapse/ui';
import { setStringAsync } from 'expo-clipboard';
import { Linking } from 'react-native';
import { create } from 'zustand';

import { paintedText } from '@/testing/painted-text';
import { renderInApp } from '@/testing/render-in-app';
import { useThemeStore } from '@/theme/theme-store';

import { AnswerText } from './answer-text';
import { parseInline } from './markdown/inline';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));
jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));
jest.mock('./markdown/inline', () => {
  const actual = jest.requireActual<{ parseInline: typeof parseInline }>('./markdown/inline');
  return { ...actual, parseInline: jest.fn(actual.parseInline) };
});

const sure = jest.mocked(confirm);
const drawn = jest.mocked(parseInline);
const openUrl = jest.spyOn(Linking, 'openURL');

const everything = `# Title with \`code\`

Some **bold**, *slanted* and ~~old~~ words, see [the page](https://x.test/a).

- one
  1. inner
- [x] finished
- [ ] open

| Name | Size |
| --- | ---: |
| \`a.ts\` | **12** |

> A quote

\`\`\`ts
const a = 1;
\`\`\`
`;

beforeEach(() => {
  jest.clearAllMocks();
  openUrl.mockResolvedValue(undefined);
});

describe('an answer', () => {
  test('is drawn with its structure', () => {
    renderInApp(<AnswerText>{everything}</AnswerText>);
    expect(screen.getByRole('heading')).toHaveTextContent('Title with code');
    expect(screen.getByText('Some bold, slanted and old words, see the page.')).toBeOnTheScreen();
    expect(screen.getByText('bold')).toHaveStyle({ fontFamily: 'Inter_700Bold' });
    expect(screen.getByText('slanted')).toHaveStyle({ fontStyle: 'italic' });
    expect(screen.getByText('old')).toHaveStyle({ textDecorationLine: 'line-through' });
    expect(screen.getAllByText('•')).toHaveLength(1);
    expect(screen.getByText('1.')).toBeOnTheScreen();
    expect(screen.getByLabelText('Done')).toBeOnTheScreen();
    expect(screen.getByLabelText('Not done')).toBeOnTheScreen();
    expect(screen.getByText('A quote')).toBeOnTheScreen();
    expect(screen.getByText('TypeScript')).toBeOnTheScreen();
    expect(screen.getByText('const a = 1;')).toBeOnTheScreen();
  });

  test('can be copied as it was written, and its code alone', async () => {
    renderInApp(<AnswerText>{everything}</AnswerText>);
    fireEvent.press(screen.getByRole('button', { name: 'Copy answer' }));
    await waitFor(() => expect(setStringAsync).toHaveBeenLastCalledWith(everything));
    expect(await screen.findByRole('button', { name: 'Copied' })).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Copy code' }));
    await waitFor(() => expect(setStringAsync).toHaveBeenLastCalledWith('const a = 1;'));
  });

  test('can be selected, and a short one needs no button', () => {
    renderInApp(<AnswerText>Done.</AnswerText>);
    expect(screen.getByText('Done.')).toHaveStyle({ userSelect: 'text' });
    expect(screen.queryByRole('button')).toBeNull();
  });

  test.each(['light', 'dark'] as const)('has enough contrast in the %s theme', (theme) => {
    act(() => useThemeStore.setState({ theme }));
    renderInApp(<AnswerText>{everything}</AnswerText>);
    const texts = paintedText(tamaguiConfig.themes[theme].background.val);
    expect(texts.length).toBeGreaterThan(20);
    expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
  });
});

describe('a link in an answer', () => {
  const link = () => screen.getByRole('link');

  test('opens only after a look at its real address', async () => {
    renderInApp(<AnswerText>{'[https://good.test](https://evil.test/a?b=c)'}</AnswerText>);
    sure.mockResolvedValueOnce(false);
    fireEvent.press(link());
    await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
    expect(sure).toHaveBeenCalledWith({
      title: 'Open this link?',
      message: 'It opens evil.test.\n\nhttps://evil.test/a?b=c',
      confirmLabel: 'Open',
      icon: 'open',
      because: 'outside',
      instead: expect.objectContaining({ label: 'Copy the link' }) as unknown,
    });
    expect(openUrl).not.toHaveBeenCalled();
    sure.mockResolvedValueOnce(true);
    fireEvent.press(link());
    await waitFor(() => expect(openUrl).toHaveBeenCalledWith('https://evil.test/a?b=c'));
  });

  test.each([
    ['https://xn--80ak6aa92e.test/', 'It opens xn--80ak6aa92e.test.'],
    ['https://аррӏе.com/', 'It opens аррӏе.com.'],
  ])('warns when %s can look like another address', async (target, leads) => {
    renderInApp(<AnswerText>{`[Apple](${target})`}</AnswerText>);
    sure.mockResolvedValueOnce(false);
    fireEvent.press(link());
    const message = `${leads} Some of its letters can look like those of another address.\n\n${target}`;
    await waitFor(() => expect(sure).toHaveBeenCalledWith(expect.objectContaining({ message })));
  });

  test('says when it writes a mail, and when nothing can open it', async () => {
    renderInApp(<AnswerText>{'<mailto:me@x.test>'}</AnswerText>);
    sure.mockResolvedValueOnce(true);
    openUrl.mockRejectedValueOnce(new Error('no app'));
    fireEvent.press(link());
    expect(await screen.findByText('Could not open the link')).toBeOnTheScreen();
    const message = 'It opens a new mail.\n\nmailto:me@x.test';
    expect(sure).toHaveBeenCalledWith(expect.objectContaining({ message }));
  });
});

describe('an answer that wants to do harm', () => {
  test('gets no other link, no picture and no request', () => {
    const request = jest.spyOn(globalThis, 'fetch');
    const answer = [
      '[a](javascript:alert(1)) [b](data:text/html,x) [c](file:///etc) [d](tsynapse://x)',
      '<a href="https://evil.test">e</a> <img src="x" onerror="y"> <script>z</script>',
      '![f](data:image/png;base64,AA) ![](https://evil.test/pixel.png)',
    ].join('\n\n');
    renderInApp(<AnswerText>{answer}</AnswerText>);
    expect(screen.getAllByRole('link')).toHaveLength(2);
    expect(screen.getByText(/<a href=/)).toHaveTextContent(
      '<a href="https://evil.test">e</a> <img src="x" onerror="y"> <script>z</script>',
    );
    expect(screen.getByText('Picture')).toBeOnTheScreen();
    expect(JSON.stringify(screen.toJSON())).not.toMatch(/"type":"(?:Image|RCTImage|WebView)/);
    expect(request).not.toHaveBeenCalled();
    request.mockRestore();
  });

  test('shows its hidden characters wherever they are', () => {
    const trick = 'pay\u200Bpal \u202Egnp';
    const answer = `# ${trick}\n\n${trick} **${trick}** \`${trick}\` [${trick}](https://x.test)\n\n- ${trick}\n\n|${trick}|\n|-|\n|${trick}|\n\n> ${trick}\n\n\`\`\`\n${trick}\n\`\`\``;
    renderInApp(<AnswerText>{answer}</AnswerText>);
    const tree = JSON.stringify(screen.toJSON());
    expect(tree).not.toMatch(/[\u200B\u202E]/);
    expect(tree.match(/pay\\\\u\{200B\}pal \\\\u\{202E\}gnp/g)).toHaveLength(10);
  });

  test('names a language only when it knows it', () => {
    renderInApp(
      <AnswerText>{'```Press Allow to go on\nx\n```\n\n```constructor\ny\n```'}</AnswerText>,
    );
    expect(screen.queryByText(/Allow|constructor/)).toBeNull();
    expect(screen.getAllByText('Code')).toHaveLength(2);
  });

  test.each([
    ['items', '- a\n'],
    ['cells', '|a|b|\n|-|-|\n'],
    ['quotes', '> '],
    ['paragraphs', 'a\n\n'],
    ['lines of code', '    a\n'],
    ['marks', '**a** '],
    ['one character', '#'],
  ])('draws only a part of 64 KiB of %s at once', (_, piece) => {
    const text = piece + piece.replace('-|-', 'a|b').repeat(Math.ceil((64 * 1024) / piece.length));
    renderInApp(<AnswerText>{text}</AnswerText>);
    const nodes = JSON.stringify(screen.toJSON()).match(/"type":/g) ?? [];
    expect(nodes.length).toBeLessThan(25_000);
  });

  test('shows the rest of a long list on request', () => {
    const items = () => screen.getAllByText('•', { includeHiddenElements: true });
    renderInApp(<AnswerText>{'- a\n'.repeat(3_000)}</AnswerText>);
    expect(items()).toHaveLength(2_000);
    fireEvent.press(screen.getByRole('button', { name: 'Show more, the answer' }));
    expect(items()).toHaveLength(3_000);
    expect(screen.queryByRole('button', { name: 'Show more, the answer' })).toBeNull();
  });
});

describe('an answer that is still written', () => {
  const useWritten = create(() => ({ text: '', live: true }));
  const write = (text: string, live = true) => act(() => useWritten.setState({ text, live }));

  function Written() {
    const { text, live } = useWritten();
    return <AnswerText live={live}>{text}</AnswerText>;
  }

  function begin(text: string) {
    useWritten.setState({ text, live: true });
    renderInApp(<Written />);
    drawn.mockClear();
  }

  const drawnTexts = () => drawn.mock.calls.map(([text]) => text);

  test('draws only what changed', () => {
    const before = 'One\n\n- first\n- second\n\n| a |\n|---|\n| 1 |\n\nLast';
    begin(before);
    for (const more of [' word', ' word, and more', ' word, and more\n\nNew']) {
      drawn.mockClear();
      write(before + more);
      expect(drawnTexts().length).toBeLessThanOrEqual(2);
      expect(drawnTexts()).not.toEqual(expect.arrayContaining(['One']));
    }
    expect(screen.getByText('Last word, and more')).toBeOnTheScreen();
  });

  test('draws only the new item of a long list', () => {
    const items = '- item\n'.repeat(500);
    begin(`${items}- an`);
    write(`${items}- another`);
    expect(drawnTexts()).toEqual(['another']);
  });

  test('ends in the same place, and only then offers to copy it', () => {
    begin(`${everything}\n**The en`);
    expect(screen.getByText('The en')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Copy answer' })).toBeNull();
    write(`${everything}\n**The end**`, false);
    expect(screen.getByRole('button', { name: 'Copy answer' })).toBeOnTheScreen();
    expect(drawnTexts()).toEqual(['**The end**']);
  });
});

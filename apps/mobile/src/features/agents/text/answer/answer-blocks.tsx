import { t } from '@lingui/core/macro';
import { Square, SquareCheck } from '@tamagui/lucide-icons';
import { scale, Text } from '@tsynapse/ui';
import { memo } from 'react';
import { Line } from '@tsynapse/ui/show/line';
import { View, XStack, YStack } from 'tamagui';

import type { Block, Heading, List, ListItem } from '../markdown/blocks';
import { mayNameADevice } from '../markdown/link-targets';

import { CodeBlock } from './code-block';
import { InlineText } from './inline-text';
import { NamedComputers } from './named-computers';
import { TableBlock } from './table-block';
import { useTextSize, type InlineSize } from './text-sizes';

const headingSizes: readonly InlineSize[] = ['normal', 'largest', 'large'];

type HeadingProps = { readonly heading: Heading; readonly growing: boolean };

function HeadingText({ heading: { level, text }, growing }: HeadingProps) {
  return (
    <InlineText level={level} size={headingSizes[level] ?? 'normal'} weight="700" growing={growing}>
      {text}
    </InlineText>
  );
}

type TaskBoxProps = { readonly done: boolean; readonly height: number };

function TaskBox({ done, height }: TaskBoxProps) {
  const Icon = done ? SquareCheck : Square;
  return (
    <View role="img" aria-label={done ? t`Done` : t`Not done`} height={height} justify="center">
      <Icon size={scale.icon.standard} color="$textMuted" />
    </View>
  );
}

type MarkWidth = '$3' | '$4' | '$5';

function widthOfMarks(first: number | undefined, count: number): MarkWidth {
  if (first === undefined) return '$3';
  return first + count > 10 ? '$5' : '$4';
}

type ItemProps = {
  readonly item: ListItem;
  readonly mark: string;
  readonly markWidth: MarkWidth;
  readonly growing: boolean;
};

const Item = memo(
  function Item({ item: { done, blocks }, mark, markWidth, growing }: ItemProps) {
    const { letters, height, line } = useTextSize('normal');
    return (
      <XStack role="listitem" gap="$2">
        <View minW={markWidth} items="flex-end">
          {done === undefined ? (
            <Text
              select="none"
              fontVariant={['tabular-nums']}
              fontSize={letters}
              lineHeight={height}
              color="$textMuted"
            >
              {mark}
            </Text>
          ) : (
            <TaskBox done={done} height={line} />
          )}
        </View>
        <YStack flex={1} minW={0} gap="$2">
          <Blocks blocks={blocks} growing={growing} />
        </YStack>
      </XStack>
    );
  },
  (before, after) =>
    before.mark === after.mark &&
    before.markWidth === after.markWidth &&
    before.growing === after.growing &&
    before.item.done === after.item.done &&
    before.item.source === after.item.source &&
    (before.item.source !== '' || before.item === after.item),
);

type ListProps = { readonly list: List; readonly growing: boolean };

function ListBlock({ list: { first, items }, growing }: ListProps) {
  const markWidth = widthOfMarks(first, items.length);
  return (
    <YStack role="list" gap="$1">
      {items.map((item, index) => (
        <Item
          key={index}
          item={item}
          mark={first === undefined ? '•' : `${(first + index).toString()}.`}
          markWidth={markWidth}
          growing={growing && index === items.length - 1}
        />
      ))}
    </YStack>
  );
}

type ParagraphProps = { readonly children: string; readonly growing: boolean };

function Paragraph({ children, growing }: ParagraphProps) {
  const text = <InlineText growing={growing}>{children}</InlineText>;
  if (!mayNameADevice(children)) return text;
  return (
    <YStack minW={0}>
      {text}
      <NamedComputers shown={!growing}>{children}</NamedComputers>
    </YStack>
  );
}

type BlockProps = { readonly block: Block; readonly growing: boolean };

const BlockView = memo(function BlockView({ block, growing }: BlockProps) {
  switch (block.kind) {
    case 'paragraph':
      return <Paragraph growing={growing}>{block.text}</Paragraph>;
    case 'heading':
      return <HeadingText heading={block} growing={growing} />;
    case 'code':
      return <CodeBlock language={block.language}>{block.text}</CodeBlock>;
    case 'quote':
      return (
        <YStack pl="$3" gap="$2" borderLeftWidth="$line.strong" borderColor="$borderStrong">
          <Blocks blocks={block.blocks} growing={growing} />
        </YStack>
      );
    case 'list':
      return <ListBlock list={block} growing={growing} />;
    case 'table':
      return <TableBlock table={block} />;
    case 'rule':
      return (
        <View my="$1">
          <Line tone="strong" />
        </View>
      );
  }
});

type BlocksProps = { readonly blocks: readonly Block[]; readonly growing?: boolean };

export function Blocks({ blocks, growing = false }: BlocksProps) {
  return blocks.map((block, index) => (
    <BlockView
      key={`${block.start.toString()} ${block.kind}`}
      block={block}
      growing={growing && index === blocks.length - 1}
    />
  ));
}

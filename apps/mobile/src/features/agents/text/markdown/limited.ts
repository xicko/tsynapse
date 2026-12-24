import type { Block } from './blocks';

const charactersPerPart = 200;
const linesPerPart = 20;

type Limited = { readonly blocks: readonly Block[]; readonly isWhole: boolean };

function firstLines(text: string, count: number): string {
  let end = -1;
  for (let line = 0; line < count; line += 1) {
    end = text.indexOf('\n', end + 1);
    if (end === -1) return text;
  }
  return text.slice(0, end);
}

class Budget {
  constructor(private left: number) {}

  private limitedItems<Item>(items: readonly Item[], draw: (item: Item) => Item): readonly Item[] {
    const drawn: Item[] = [];
    for (const item of items) {
      if (this.left <= 0) return drawn;
      this.left -= 1;
      drawn.push(draw(item));
    }
    return drawn.every((item, index) => item === items[index]) ? items : drawn;
  }

  private limitedCode(block: Block & { readonly kind: 'code' }): Block {
    const text = firstLines(block.text, this.left * linesPerPart);
    this.left -= Math.ceil(text.length / (linesPerPart * charactersPerPart));
    this.left -= Math.floor(text.split('\n').length / linesPerPart);
    return text === block.text ? block : { ...block, text, source: text };
  }

  private limitedBlock(block: Block): Block {
    switch (block.kind) {
      case 'code':
        return this.limitedCode(block);
      case 'quote': {
        const blocks = this.blocks(block.blocks);
        return blocks === block.blocks ? block : { ...block, blocks, source: '' };
      }
      case 'list': {
        const items = this.limitedItems(block.items, (item) => {
          const blocks = this.blocks(item.blocks);
          return blocks === item.blocks ? item : { ...item, blocks, source: '' };
        });
        return items === block.items ? block : { ...block, items, source: '' };
      }
      case 'table': {
        const rows = this.limitedItems(block.rows, (row) => {
          this.left -= row.cells.length;
          return row;
        });
        return rows === block.rows ? block : { ...block, rows, source: '' };
      }
      case 'paragraph':
      case 'heading':
      case 'rule':
        this.left -= Math.floor(block.source.length / charactersPerPart);
        return block;
    }
  }

  blocks(blocks: readonly Block[]): readonly Block[] {
    return this.limitedItems(blocks, (block) => this.limitedBlock(block));
  }
}

export function limited(blocks: readonly Block[], parts: number): Limited {
  const drawn = new Budget(parts).blocks(blocks);
  return { blocks: drawn, isWhole: drawn === blocks };
}

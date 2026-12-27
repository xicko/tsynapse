import { t } from '@lingui/core/macro';

import axolotl from '../../../../assets/characters/axolotl.png';
import blackCat from '../../../../assets/characters/black-cat.png';
import blackHorse from '../../../../assets/characters/black-horse.png';
import brachiosaurus from '../../../../assets/characters/brachiosaurus.png';
import calicoCat from '../../../../assets/characters/calico-cat.png';
import capybara from '../../../../assets/characters/capybara.png';
import caracal from '../../../../assets/characters/caracal.png';
import chinchillaCat from '../../../../assets/characters/chinchilla-cat.png';
import corgi from '../../../../assets/characters/corgi.png';
import dragon from '../../../../assets/characters/dragon.png';
import frog from '../../../../assets/characters/frog.png';
import horse from '../../../../assets/characters/horse.png';
import husky from '../../../../assets/characters/husky.png';
import orangeTabby from '../../../../assets/characters/orange-tabby.png';
import owl from '../../../../assets/characters/owl.png';
import penguin from '../../../../assets/characters/penguin.png';
import redPanda from '../../../../assets/characters/red-panda.png';
import russianBlue from '../../../../assets/characters/russian-blue.png';
import serval from '../../../../assets/characters/serval.png';
import shiba from '../../../../assets/characters/shiba.png';
import siameseCat from '../../../../assets/characters/siamese-cat.png';
import stegosaurus from '../../../../assets/characters/stegosaurus.png';
import tRex from '../../../../assets/characters/t-rex.png';
import tiger from '../../../../assets/characters/tiger.png';
import triceratops from '../../../../assets/characters/triceratops.png';

import { chinchilla, type Goofy } from './goofy';
import { goofyRows, rows } from './sprite-sheet';

export type CharacterOption = {
  readonly name: string;
  readonly label: string;
  readonly source: number;
  readonly goofy?: Goofy;
};

export const noCharacter = 'none';

export const characters: readonly CharacterOption[] = [
  { name: 'chinchilla-cat', label: t`Chinchilla`, source: chinchillaCat, goofy: chinchilla },
  { name: 'orange-tabby', label: t`Tabby`, source: orangeTabby },
  { name: 'black-cat', label: t`Black cat`, source: blackCat },
  { name: 'russian-blue', label: t`Russian blue`, source: russianBlue },
  { name: 'siamese-cat', label: t`Siamese cat`, source: siameseCat },
  { name: 'calico-cat', label: t`Calico cat`, source: calicoCat },
  { name: 'caracal', label: t`Caracal`, source: caracal },
  { name: 'serval', label: t`Serval`, source: serval },
  { name: 'tiger', label: t`Tiger`, source: tiger },
  { name: 'red-panda', label: t`Red panda`, source: redPanda },
  { name: 'husky', label: t`Husky`, source: husky },
  { name: 'shiba', label: t`Shiba`, source: shiba },
  { name: 'corgi', label: t`Corgi`, source: corgi },
  { name: 'capybara', label: t`Capybara`, source: capybara },
  { name: 'horse', label: t`Horse`, source: horse },
  { name: 'black-horse', label: t`Black horse`, source: blackHorse },
  { name: 'owl', label: t`Owl`, source: owl },
  { name: 'penguin', label: t`Penguin`, source: penguin },
  { name: 'frog', label: t`Frog`, source: frog },
  { name: 'axolotl', label: t`Axolotl`, source: axolotl },
  { name: 't-rex', label: t`T-rex`, source: tRex },
  { name: 'triceratops', label: t`Triceratops`, source: triceratops },
  { name: 'stegosaurus', label: t`Stegosaur`, source: stegosaurus },
  { name: 'brachiosaurus', label: t`Brachiosaur`, source: brachiosaurus },
  { name: 'dragon', label: t`Dragon`, source: dragon },
];

export function rowsOf({ goofy }: CharacterOption): number {
  return goofy ? goofyRows : rows;
}

export function characterOf(name: string | undefined): CharacterOption | undefined {
  return characters.find((character) => character.name === name);
}

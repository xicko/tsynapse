import { black, white } from './palette';
import { scale } from './scale';

const { fontSize, lineHeight, ...measures } = scale;

export const letters = { size: fontSize, lineHeight };
export const tokens = { ...measures, color: { white, black } };

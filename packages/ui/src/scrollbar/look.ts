import { motion, settle } from '../theme/motion';

export const thickness = 14;
export const besideEnds = 4;

export const thumbWidth = 6;
const besideEdge = 3;
const curve = `cubic-bezier(${settle.join(',')})`;

export const scrollbarLook = `
@supports not selector(::-webkit-scrollbar) {
  * { scrollbar-width: thin; scrollbar-color: var(--borderStrong) transparent; }
}
@media (hover: hover) and (pointer: fine) {
  *::-webkit-scrollbar { width: 0; height: 0; }
}
@keyframes scrollbar-appears { from { opacity: 0; } }
[data-scrollbar] {
  position: absolute;
  z-index: 1;
  cursor: default;
  touch-action: none;
  -webkit-user-select: none;
  user-select: none;
  animation: scrollbar-appears ${motion.standard}ms ${curve};
  transition: opacity ${motion.relaxed}ms ${curve};
}
[data-scrollbar][data-leaves] { opacity: 0; pointer-events: none; }
[data-scrollbar='x'] { height: ${thickness}px; }
[data-scrollbar='y'] { width: ${thickness}px; }
[data-scrollbar] > div {
  position: absolute;
  border-radius: ${thumbWidth / 2}px;
  background-color: var(--borderStrong);
  pointer-events: none;
  transition: background-color ${motion.quick}ms ${curve};
}
[data-scrollbar='x'] > div { left: 0; bottom: ${besideEdge}px; height: ${thumbWidth}px; }
[data-scrollbar='y'] > div { top: 0; right: ${besideEdge}px; width: ${thumbWidth}px; }
[data-scrollbar]:hover > div, [data-scrollbar][data-held] > div {
  background-color: var(--textFaint);
}
@media (prefers-reduced-motion: reduce) {
  [data-scrollbar], [data-scrollbar] > div { animation: none; transition: none; }
}
`;

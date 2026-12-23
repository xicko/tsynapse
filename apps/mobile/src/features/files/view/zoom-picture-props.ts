import type { PictureProps } from './picture-props';

export type ZoomPictureProps = Omit<PictureProps, 'fit'> & { readonly onLeave: () => void };

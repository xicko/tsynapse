import { Avatar } from '@tsynapse/ui/show/avatar';

export const appIconSize = 40;

type AppIconProps = {
  readonly name: string;
  readonly url: string | undefined;
};

export function AppIcon({ name, url }: AppIconProps) {
  return <Avatar square name={name} picture={url} />;
}

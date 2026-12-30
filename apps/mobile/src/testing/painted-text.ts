import { screen } from '@testing-library/react-native';
import { contrast, mix, toRgb, type Rgb } from '@tsynapse/ui/testing';
import { processColor, StyleSheet, type StyleProp, type TextStyle } from 'react-native';

type Tree = ReturnType<typeof screen.toJSON>;
type Host = Exclude<Tree, null | readonly unknown[]>;
type Show = (color: Rgb) => Rgb;

type PaintedText = {
  readonly text: string;
  readonly contrast: number;
};

function styleOf({ props }: Host) {
  const style = StyleSheet.flatten([props['style'] as StyleProp<TextStyle>]);
  const { backgroundColor, color, height, opacity, position } = style ?? {};
  return {
    background: typeof backgroundColor === 'string' ? backgroundColor : undefined,
    color: typeof color === 'string' ? toRgb(color) : undefined,
    opacity: typeof opacity === 'number' ? opacity : 1,
    covers: position === 'absolute',
    unseen: height === 0 || opacity === 0,
  };
}

function layerOn(under: Rgb, background: string): Rgb {
  const packed = processColor(background);
  const opacity = typeof packed === 'number' ? (packed >>> 24) / 255 : 1;
  return mix(toRgb(background), under, opacity);
}

function readHost(host: Host, under: Rgb, show: Show): readonly PaintedText[] {
  const { background, color, opacity, unseen } = styleOf(host);
  if (unseen) return [];
  const visible = background !== undefined && background !== 'transparent';
  const own = visible ? layerOn(under, background) : under;
  const showInside: Show = (inside) => show(mix(inside, under, opacity));

  const children = host.children ?? [];
  const words = children.filter((child) => typeof child === 'string').join('');
  const painted =
    color && words ? [{ text: words, contrast: contrast(showInside(color), showInside(own)) }] : [];
  const hosts = children.filter((child) => typeof child !== 'string');
  const fills = hosts.flatMap((child) => {
    const fill = styleOf(child);
    if (!fill.covers || fill.background === undefined) return [];
    return [mix(layerOn(own, fill.background), own, fill.opacity)];
  });
  return [
    ...painted,
    ...hosts.flatMap((child) =>
      [own, ...fills].flatMap((behind) => readHost(child, behind, showInside)),
    ),
  ];
}

function findHosts(host: Host, testID: string): readonly Host[] {
  if (host.props['testID'] === testID) return [host];
  return (host.children ?? []).flatMap((child) =>
    typeof child === 'string' ? [] : findHosts(child, testID),
  );
}

export function paintedText(page: string, insideTestID?: string): readonly PaintedText[] {
  const tree = screen.toJSON();
  const roots = tree === null ? [] : Array.isArray(tree) ? tree : [tree];
  const hosts =
    insideTestID === undefined ? roots : roots.flatMap((root) => findHosts(root, insideTestID));
  return hosts.flatMap((host) => readHost(host, toRgb(page), (color) => color));
}

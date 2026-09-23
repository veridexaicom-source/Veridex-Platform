import { pageDiagramFor } from './pageDiagram';
import { siteEdges, siteNodes } from './siteGraph';

export interface WebGraphNode {
  readonly id: string;
  readonly label: string;
  readonly host: string;
  readonly path: string;
  readonly surface: string;
  readonly live: boolean;
  readonly x: number;
  readonly y: number;
}

export interface WebGraphEdge {
  readonly id: string;
  readonly from: string;
  readonly to: string;
  readonly kind: 'hyperlink' | 'preview page' | 'preview surface' | 'proposed transition';
  readonly label: string;
}

const publicHost = 'veridexeai.com';
export const liveWebNodes: readonly WebGraphNode[] = [
  { id: 'live:home', label: 'Home', host: publicHost, path: '/', surface: 'home', live: true, x: 200, y: 170 },
  { id: 'live:plans', label: 'Plans', host: publicHost, path: '/plans', surface: 'home', live: true, x: 500, y: 95 },
  { id: 'live:sitemap', label: 'Site map', host: publicHost, path: '/site-map', surface: 'home', live: true, x: 800, y: 170 },
  { id: 'live:webgraph', label: 'Web graph', host: publicHost, path: '/web-graph', surface: 'home', live: true, x: 680, y: 355 },
];

// All four pages share the header and footer navigation. Self-links are omitted for legibility.
export const liveWebEdges: readonly WebGraphEdge[] = liveWebNodes.flatMap((from) => liveWebNodes.filter((to) => to.id !== from.id).map((to) => ({
  id: `${from.id}->${to.id}`,
  from: from.id,
  to: to.id,
  kind: 'hyperlink' as const,
  label: 'shared navigation',
})));

export const plannedWebNodes: readonly WebGraphNode[] = siteNodes.flatMap((surface, column) =>
  pageDiagramFor(surface).nodes.map((route, row) => ({
    id: route.id,
    label: route.label,
    host: surface.host,
    path: route.path,
    surface: surface.id,
    live: false,
    x: 150 + column * 270,
    y: 125 + row * 78,
  })),
);

const routeId = (surface: string, path: string) => `${surface}:${path}`;
const plannedLinks = new Map<string, WebGraphEdge>();
function addPlannedLink(from: string, to: string, kind: WebGraphEdge['kind'], label: string) {
  if (from === to) return;
  const id = `${from}->${to}`;
  plannedLinks.set(id, { id, from, to, kind, label });
}

// Every preview has a sidebar linking to its surface peers and a top bar linking to each surface entry.
for (const source of siteNodes) {
  for (const route of source.routes) {
    const from = routeId(source.id, route.path);
    for (const peer of source.routes) addPlannedLink(from, routeId(source.id, peer.path), 'preview page', 'page navigation');
    for (const target of siteNodes) addPlannedLink(from, routeId(target.id, target.routes[0].path), 'preview surface', 'surface navigation');
  }
}

// The proposed cross-surface journeys are also linked from their source previews.
// They replace the generic top-bar label for the same directed page pair.
for (const edge of siteEdges) {
  const source = siteNodes.find((node) => node.id === edge.from)!;
  const target = siteNodes.find((node) => node.id === edge.to)!;
  for (const route of source.routes) {
    addPlannedLink(routeId(source.id, route.path), routeId(target.id, target.routes[0].path), 'proposed transition', edge.label);
  }
}

export const plannedWebEdges: readonly WebGraphEdge[] = [...plannedLinks.values()];

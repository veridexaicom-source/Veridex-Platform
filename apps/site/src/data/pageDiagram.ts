import { siteEdges, siteNodes, type SiteNode } from './siteGraph';

export interface PageDiagramNode {
  readonly id: string;
  readonly label: string;
  readonly path: string;
  readonly parentId: string | null;
  readonly depth: number;
  readonly live: boolean;
}

export interface PageDiagramLink {
  readonly id: string;
  readonly label: string;
  readonly target: string;
}

export function pageDiagramFor(surface: SiteNode): { nodes: readonly PageDiagramNode[]; links: readonly PageDiagramLink[] } {
  const paths = surface.routes.map((route) => route.path);
  const rootId = `${surface.id}:@surface`;
  const parentOf = (path: string): string | null => {
    const candidates = paths.filter((candidate) => candidate !== path && (candidate === '/' || path.startsWith(`${candidate}/`) || path.startsWith(`${candidate}#`)));
    return candidates.sort((a, b) => b.length - a.length)[0] ?? null;
  };
  const nodes: PageDiagramNode[] = [];
  const appendChildren = (parentPath: string | null, depth: number) => {
    for (const route of surface.routes.filter((candidate) => parentOf(candidate.path) === parentPath)) {
      nodes.push({
        id: `${surface.id}:${route.path}`,
        label: route.label,
        path: route.path,
        parentId: parentPath === null ? rootId : `${surface.id}:${parentPath}`,
        depth,
        live: surface.id === 'home' && route.path === '/',
      });
      appendChildren(route.path, depth + 1);
    }
  };
  appendChildren(null, 0);
  const links = siteEdges.filter((edge) => edge.from === surface.id).map((edge) => {
    const target = siteNodes.find((node) => node.id === edge.to)!;
    return { id: edge.id, label: edge.label, target: `${target.name} (${target.host})` };
  });
  return { nodes, links };
}

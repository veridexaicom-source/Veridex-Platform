import { siteNodes } from './siteGraph';
import { pageDiagramFor } from './pageDiagram';

export const previewBase = '/site-map/preview';

export function previewPath(surfaceId: string, routePath: string): string | null {
  const surface = siteNodes.find((node) => node.id === surfaceId);
  const index = surface?.routes.findIndex((route) => route.path === routePath) ?? -1;
  return index < 0 ? null : `${previewBase}/${surfaceId}/${index}`;
}

export function resolvePreview(surfaceId: string | undefined, indexText: string | undefined) {
  const surface = siteNodes.find((node) => node.id === surfaceId);
  if (!surface || !indexText || !/^(0|[1-9]\d*)$/.test(indexText)) return null;
  const index = Number(indexText);
  const route = surface.routes[index];
  if (!route) return null;
  const diagram = pageDiagramFor(surface);
  const current = diagram.nodes.find((node) => node.path === route.path)!;
  const byId = new Map(diagram.nodes.map((node) => [node.id, node]));
  const ancestors = [];
  let parentId = current.parentId;
  while (parentId) {
    const parent = byId.get(parentId);
    if (!parent) break;
    ancestors.unshift(parent);
    parentId = parent.parentId;
  }
  return { surface, route, index, diagram, ancestors };
}

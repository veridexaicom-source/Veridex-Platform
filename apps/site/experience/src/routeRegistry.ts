import { matchPath } from 'react-router-dom';
import { siteNodes, siteEdges, type SiteNode, type SiteRoute } from '../../src/data/siteGraph';

export type Page = { surface: SiteNode; route: SiteRoute; href: string; pattern: string };
const samples: Readonly<Record<string, string>> = Object.freeze({ documentId: 'sample-document', gateId: 'sample-gate', reviewId: 'sample-review', token: 'sample-link' });
function localPattern(surfaceId: string, path: string): string {
  return surfaceId === 'admin' ? `/platform-admin${path === '/' ? '' : path.replace('/#', '/')}` : path;
}
export function localHref(surfaceId: string, path: string): string {
  return localPattern(surfaceId, path).replace(/:([A-Za-z]+)/g, (_, key: string) => samples[key] ?? `sample-${key}`);
}
export const pages: readonly Page[] = Object.freeze(siteNodes.flatMap(surface => surface.routes.map(route => Object.freeze({ surface, route, pattern: localPattern(surface.id, route.path), href: localHref(surface.id, route.path) }))));
function cleanPath(pathname: string): string { return pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname; }
export function findPage(pathname: string): Page | undefined {
  const path = cleanPath(pathname);
  const reserved = pages.some(page => page.pattern !== path && page.pattern.includes('/:') && page.pattern.slice(0, page.pattern.indexOf('/:')) === path);
  if (reserved && !pages.some(page => page.pattern === path)) return undefined;
  return pages.find(page => matchPath({ path: page.pattern, end: true }, path) !== null);
}
export function resolvedHref(page: Page, pathname: string): string {
  const current = findPage(pathname);
  const params = current ? matchPath({ path: current.pattern, end: true }, cleanPath(pathname))?.params : undefined;
  return page.pattern.replace(/:([A-Za-z]+)/g, (_, key: string) => encodeURIComponent(params?.[key] ?? samples[key] ?? `sample-${key}`));
}
export function parentsOf(pathname: string, page: Page): readonly { page: Page; href: string }[] {
  const segments = cleanPath(pathname).split('/').filter(Boolean);
  const parents: { page: Page; href: string }[] = [];
  for (let i = 0; i < segments.length; i++) {
    const href = i === 0 ? '/' : `/${segments.slice(0, i).join('/')}`;
    const candidate = findPage(href);
    if (candidate && candidate.pattern !== page.pattern && !parents.some(parent => parent.href === href)) parents.push({ page: candidate, href });
  }
  return parents;
}
export function pageLinks(page: Page): readonly Page[] {
  const related = pages.filter(candidate => candidate.surface.id === page.surface.id && candidate.pattern !== page.pattern);
  const outgoing = siteEdges.filter(edge => edge.from === page.surface.id).map(edge => pages.find(candidate => candidate.surface.id === edge.to)).filter((item): item is Page => Boolean(item));
  return [...new Map([...related, ...outgoing].map(item => [item.pattern, item])).values()];
}



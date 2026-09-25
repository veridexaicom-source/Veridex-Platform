import { describe, expect, it } from 'vitest';
import { previewPath, resolvePreview } from './routePreview';
import { siteNodes } from './siteGraph';

describe('route preview registry', () => {
  it('resolves every sitemap route to one unique preview URL', () => {
    const urls = siteNodes.flatMap((surface) => surface.routes.map((route, index) => {
      const url = previewPath(surface.id, route.path);
      expect(url).toBe(`/site-map/preview/${surface.id}/${index}`);
      expect(resolvePreview(surface.id, String(index))?.route.path).toBe(route.path);
      return url;
    }));
    expect(urls).toHaveLength(70);
    expect(new Set(urls).size).toBe(70);
  });

  it('derives breadcrumbs from parent routes and rejects unknown pages', () => {
    expect(resolvePreview('app', '1')?.ancestors.map((route) => route.path)).toEqual(['/app/documents']);
    expect(resolvePreview('review', '2')?.ancestors.map((route) => route.path)).toEqual(['/review', '/review/gates/:gateId']);
    expect(resolvePreview('admin', '2')?.ancestors.map((route) => route.path)).toEqual(['/']);
    expect(resolvePreview('app', '99')).toBeNull();
    expect(resolvePreview('app', '-1')).toBeNull();
    expect(resolvePreview('missing', '0')).toBeNull();
  });
});

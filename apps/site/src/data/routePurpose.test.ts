import { describe, expect, it } from 'vitest';
import { siteNodes } from './siteGraph';
import { routePurpose, validateRoutePurposes } from './routePurpose';
import { backendDestinations } from './backendDestinations';

describe('planned page content', () => {
  it('provides distinct purpose text for every route', () => {
    expect(validateRoutePurposes()).toEqual([]);
    const purposes = siteNodes.flatMap((surface) => surface.routes.map((route) => routePurpose(surface.id, route.path)));
    expect(purposes).toHaveLength(60);
    expect(new Set(purposes).size).toBe(60);
  });

  it('keeps unverified backend destinations pending and without URLs', () => {
    for (const surface of siteNodes) {
      expect(backendDestinations(surface.id).every((dependency) => dependency.status === 'pending' && !dependency.href)).toBe(true);
    }
    expect(backendDestinations('app').map((dependency) => dependency.name)).toContain('Document API');
    expect(backendDestinations('app', { 'app:Document API': { href: '/verified/documents', verified: true } }).find((dependency) => dependency.name === 'Document API')).toEqual({ name: 'Document API', status: 'active', href: '/verified/documents' });
  });
});

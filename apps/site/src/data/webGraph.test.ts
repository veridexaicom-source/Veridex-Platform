import { describe, expect, it } from 'vitest';
import { siteEdges, siteNodes } from './siteGraph';
import { liveWebEdges, liveWebNodes, plannedWebEdges, plannedWebNodes } from './webGraph';

describe('directed web graph', () => {
  it('contains the live public pages and their shared-navigation links', () => {
    expect(liveWebNodes.map((node) => node.path)).toEqual(['/', '/plans', '/site-map', '/web-graph']);
    expect(liveWebEdges).toHaveLength(12);
    expect(liveWebEdges.every((edge) => edge.kind === 'hyperlink' && edge.from !== edge.to)).toBe(true);
  });

  it('maps every proposed route to a connected preview page', () => {
    expect(plannedWebNodes).toHaveLength(70);
    expect(plannedWebEdges).toHaveLength(1146);
    const ids = new Set(plannedWebNodes.map((node) => node.id));
    expect(ids.size).toBe(70);
    expect(plannedWebEdges.every((edge) => ids.has(edge.from) && ids.has(edge.to) && edge.from !== edge.to)).toBe(true);
    expect(plannedWebNodes.every((node) => plannedWebEdges.some((edge) => edge.from === node.id))).toBe(true);
    for (const surface of siteNodes) {
      for (const route of surface.routes) {
        const from = `${surface.id}:${route.path}`;
        for (const peer of surface.routes.filter((item) => item.path !== route.path)) {
          expect(plannedWebEdges.some((edge) => edge.from === from && edge.to === `${surface.id}:${peer.path}`)).toBe(true);
        }
        for (const target of siteNodes.filter((node) => node.id !== surface.id)) {
          expect(plannedWebEdges.some((edge) => edge.from === from && edge.to === `${target.id}:${target.routes[0].path}`)).toBe(true);
        }
      }
    }
    for (const transition of siteEdges) {
      expect(plannedWebEdges.some((edge) => edge.kind === 'proposed transition' && edge.label === transition.label)).toBe(true);
    }
  });
});

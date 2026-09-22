import { describe, expect, it } from 'vitest';
import { siteContracts, siteEdges, siteNodes, validateSiteGraph, type SiteEdge, type SiteNode } from './siteGraph';

describe('site graph contract', () => {
  it('has a valid, deterministic topology', () => {
    expect(validateSiteGraph(siteNodes, siteEdges)).toEqual([]);
    expect(siteNodes).toHaveLength(7);
    expect(siteEdges).toHaveLength(8);
  });

  it('rejects duplicate nodes, broken edges, self references, and invalid routes', () => {
    const invalidNodes: SiteNode[] = [
      ...siteNodes,
      { ...siteNodes[0], routes: [{ label: 'Broken', path: 'no-leading-slash' }] },
      { ...siteNodes[1], id: 'isolated', routes: [] },
    ];
    const invalidEdges: SiteEdge[] = [
      ...siteEdges,
      { id: siteEdges[0].id, from: 'missing', to: 'missing', label: '' },
      { id: 'self', from: 'app', to: 'app', label: 'loop' },
    ];
    const errors = validateSiteGraph(invalidNodes, invalidEdges);
    expect(errors).toContain('Duplicate node id: home');
    expect(errors).toContain('Route must start with /: home:no-leading-slash');
    expect(errors).toContain('Node has no routes: isolated');
    expect(errors).toContain('Duplicate edge id: discover-signin');
    expect(errors).toContain('Unknown edge source: discover-signin:missing');
    expect(errors).toContain('Self-referencing edge: self');
    expect(errors).toContain('Disconnected node: isolated');
  });

  it('keeps data deeply immutable and free of duplicate host-route pairs', () => {
    const routes = siteNodes.flatMap((node) => node.routes.map((route) => `${node.host}${route.path}`));
    expect(new Set(routes).size).toBe(routes.length);
    expect(Object.isFrozen(siteNodes)).toBe(true);
    expect(Object.isFrozen(siteEdges)).toBe(true);
    expect(siteNodes.every((node) => Object.isFrozen(node) && Object.isFrozen(node.position) && Object.isFrozen(node.routes) && node.routes.every(Object.isFrozen))).toBe(true);
    expect(Object.isFrozen(siteContracts)).toBe(true);
    expect(Object.keys(siteContracts).sort()).toEqual(siteNodes.map((node) => node.id).sort());
    expect(Object.values(siteContracts).every((contract) => Object.isFrozen(contract) && Object.isFrozen(contract.dependencies) && Object.isFrozen(contract.exceptions))).toBe(true);
  });
});

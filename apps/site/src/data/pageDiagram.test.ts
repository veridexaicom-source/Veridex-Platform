import { describe, expect, it } from 'vitest';
import { pageDiagramFor } from './pageDiagram';
import { siteNodes } from './siteGraph';

describe('page-level sitemap diagram', () => {
  it('places nested document and review pages under their parent pages', () => {
    const workspace = pageDiagramFor(siteNodes.find((node) => node.id === 'app')!);
    const documents = workspace.nodes.find((node) => node.path === '/app/documents')!;
    const detail = workspace.nodes.find((node) => node.path === '/app/documents/:documentId')!;
    expect(detail.parentId).toBe(documents.id);
    expect(detail.depth).toBe(documents.depth + 1);
    expect(workspace.nodes.indexOf(detail)).toBe(workspace.nodes.indexOf(documents) + 1);

    const review = pageDiagramFor(siteNodes.find((node) => node.id === 'review')!);
    expect(review.nodes.find((node) => node.path === '/review/gates/:gateId/decision')?.parentId).toBe('review:/review/gates/:gateId');
  });

  it('shows only existing cross-surface transitions and marks proposed pages', () => {
    const marketing = pageDiagramFor(siteNodes.find((node) => node.id === 'home')!);
    expect(marketing.nodes.filter((node) => node.live).map((node) => node.path)).toEqual(['/']);
    expect(marketing.links).toEqual([{ id: 'discover-signin', label: 'sign in', target: 'Identity (auth.veridexeai.com)' }]);
    expect(pageDiagramFor(siteNodes.find((node) => node.id === 'app')!).nodes.every((node) => !node.live)).toBe(true);
  });
});

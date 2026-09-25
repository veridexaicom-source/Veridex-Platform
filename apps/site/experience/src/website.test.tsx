import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, render, screen, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import App from './App';
import { findPage, localHref, pages } from './routeRegistry';
import { siteNodes } from '../../src/data/siteGraph';

afterEach(cleanup);
function renderPath(path: string) { return render(<MemoryRouter initialEntries={[path]}><App /></MemoryRouter>); }
describe('local website prototype routes', () => {
  it('gives every planned page a distinct local URL', () => {
    expect(pages).toHaveLength(70);
    expect(new Set(pages.map(page => page.href)).size).toBe(70);
    expect(siteNodes.every(surface => surface.routes.every(route => pages.some(page => page.href === localHref(surface.id, route.path))))).toBe(true);
  });
  it('renders every page with its heading and only links to registered local pages', () => {
    for (const page of pages) {
      const view = renderPath(page.href);
      expect(screen.getByRole('heading', { name: page.route.label, level: 1 })).toBeInTheDocument();
      for (const link of view.container.querySelectorAll('a[href]')) {
        const href = link.getAttribute('href')!;
        if (href.startsWith('/')) expect(findPage(href), `Broken link ${page.href} → ${href}`).toBeDefined();
        expect(href.startsWith('http'), `External link ${page.href} → ${href}`).toBe(false);
      }
      view.unmount();
    }
  });
  it('supports arbitrary route parameters on detail pages', () => {
    const cases = [
      ['/app/documents/private-123', 'Document detail'],
      ['/review/gates/gate-456', 'Gate router'],
      ['/review/gates/gate-456/decision', 'Gate decision'],
      ['/review/review-789', 'Review workspace'],
      ['/share/private-token/document', 'Shared document'],
      ['/share/private-token/sign', 'E-signature action'],
    ] as const;
    for (const [path, title] of cases) {
      const view = renderPath(path);
      expect(screen.getByRole('heading', { name: title, level: 1 })).toBeInTheDocument();
      view.unmount();
    }
  });
  it('keeps current IDs in breadcrumb links and marks the current sidebar page', () => {
    const view = renderPath('/review/gates/gate-456/decision');
    const crumbs = within(screen.getByRole('navigation', { name: 'Breadcrumb' }));
    expect(crumbs.getByRole('link', { name: 'Gate router' })).toHaveAttribute('href', '/review/gates/gate-456');
    expect(screen.getByRole('navigation', { name: 'Human review pages' }).querySelector('[aria-current="page"]')).toHaveAttribute('href', '/review/gates/gate-456/decision');
    view.unmount();
  });
  it('sets a distinct page title and provides a keyboard skip link', () => {
    const view = renderPath('/app/documents');
    expect(document.title).toBe('Documents · Veridex Workspace');
    expect(screen.getByRole('link', { name: 'Skip to content' })).toHaveAttribute('href', '#main');
    expect(view.container.querySelector('main#main')).toBeInTheDocument();
    view.unmount();
  });
  it('rejects unknown, empty, and lookalike paths', () => {
    for (const path of ['/review/gates/', '/share//document', '/app/documents/one/extra', '/platform-admin/unknown']) {
      expect(findPage(path)).toBeUndefined();
      const view = renderPath(path);
      expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
      view.unmount();
    }
  });
});

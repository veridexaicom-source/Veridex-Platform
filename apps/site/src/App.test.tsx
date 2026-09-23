import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { App } from './App';
import { siteNodes } from './data/siteGraph';
import { previewPath } from './data/routePreview';

afterEach(cleanup);

function renderPath(path: string) {
  return render(<MemoryRouter initialEntries={[path]}><App /></MemoryRouter>);
}

describe('static frontend routes', () => {
  it('renders HomePage at /', () => {
    renderPath('/');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('AI decisions your organization can defend');
  });

  it('renders PlansPage at /plans', () => {
    renderPath('/plans');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Choose control first');
  });

  it('renders the interactive site graph at /site-map', () => {
    renderPath('/site-map');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('One platform. Seven secure surfaces.');
    expect(screen.getByRole('heading', { name: 'Platform topology' })).toBeVisible();
    expect(screen.getByRole('link', { name: /Open Document detail preview/ })).toHaveAttribute('href', '/site-map/preview/app/1');
    expect(screen.getByRole('button', { name: /Workspace/ })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByTestId('graph-canvas').querySelectorAll('[data-edge]')).toHaveLength(8);
    expect(screen.getByRole('table', { name: 'Visible graph connections' }).querySelectorAll('[role="row"]')).toHaveLength(9);
    expect(screen.getByText('Document Experience')).toBeVisible();
    expect(screen.getByText('Session expired · Access denied · Document not found · Upload interrupted · Processing failed')).toBeVisible();
  });

  it('filters graph nodes and updates route details without stale selection', async () => {
    const user = userEvent.setup();
    renderPath('/site-map');
    expect(screen.getByRole('table', { name: 'Workspace routes' })).toHaveTextContent('/app/documents');
    await user.click(screen.getByRole('button', { name: 'Public' }));
    expect(screen.queryByRole('button', { name: /Workspace/ })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Marketing/ })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('table', { name: 'Marketing routes' })).toBeVisible();
    expect(screen.getByTestId('graph-canvas').querySelectorAll('[data-edge]')).toHaveLength(1);
    expect(screen.getByRole('table', { name: 'Visible graph connections' }).querySelectorAll('[role="row"]')).toHaveLength(2);
    await user.click(screen.getByRole('button', { name: /Secure sharing/ }));
    expect(screen.getByRole('table', { name: 'Secure sharing routes' })).toHaveTextContent('/share/:token');
  });

  it('supports keyboard-only surface inspection', async () => {
    const user = userEvent.setup();
    renderPath('/site-map');
    const review = screen.getByRole('button', { name: /Human review/ });
    review.focus();
    await user.keyboard('{Enter}');
    expect(review).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('table', { name: 'Human review routes' })).toBeVisible();
    expect(screen.getByRole('table', { name: 'Human review routes' })).toHaveTextContent('/review/:reviewId');
  });

  it('shows live hyperlinks and planned routes in the web graph', async () => {
    const user = userEvent.setup();
    renderPath('/web-graph');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Veridex Web Graph');
    expect(screen.getByText(/60 pages ·/)).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Live links' }));
    expect(screen.getByText('4 pages · 12 directed links')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Planned routes' }));
    expect(screen.getByTestId('web-link-canvas').querySelectorAll('[data-web-node]')).toHaveLength(60);
    expect(screen.getByRole('link', { name: 'Open Document detail preview' })).toHaveAttribute('href', '/site-map/preview/app/1');
    expect(screen.getByRole('button', { name: /Document detail, app.veridexeai.com/ })).toBeVisible();
    expect(screen.getByText(/real app, review, and admin routes remain disabled/)).toBeVisible();
    expect(screen.getByRole('link', { name: /Search.*\/app\/search/ })).toHaveAttribute('href', '/site-map/preview/app/7');
  });
  it('navigates a nested preview through breadcrumbs and cross-surface links', async () => {
    const user = userEvent.setup();
    renderPath('/site-map/preview/app/1');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Document detail');
    expect(screen.getByText('Inspect one authorized document, its metadata, processing state, and available evidence.')).toBeVisible();
    const backendTrail = screen.getByRole('navigation', { name: 'Backend breadcrumb' });
    expect(backendTrail).toHaveTextContent('Document APIPending');
    expect(backendTrail.querySelectorAll('.backend-pending')).toHaveLength(4);
    expect(backendTrail.querySelectorAll('a')).toHaveLength(0);
    const crumbs = screen.getByRole('navigation', { name: 'Breadcrumb' });
    expect(crumbs.querySelector('a[href="/site-map?surface=app"]')).toHaveTextContent('Workspace');
    expect(crumbs.querySelector('a[href="/site-map/preview/app/0"]')).toHaveTextContent('Documents');
    await user.click(within(screen.getByRole('navigation', { name: 'Workspace page previews' })).getByRole('link', { name: /Search/ }));
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Search');
    await user.click(screen.getByRole('link', { name: /submit for review/ }));
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Review queue');
  });
  it('opens every route preview directly with its own heading and valid page links', () => {
    const validPreviewUrls = new Set(siteNodes.flatMap((surface) => surface.routes.map((route) => previewPath(surface.id, route.path)!)));
    for (const surface of siteNodes) {
      for (const route of surface.routes) {
        const view = renderPath(previewPath(surface.id, route.path)!);
        expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(route.label);
        for (const link of view.container.querySelectorAll<HTMLAnchorElement>('a[href^="/site-map/preview/"]')) {
          expect(validPreviewUrls.has(link.getAttribute('href')!)).toBe(true);
        }
        cleanup();
      }
    }
  });
  it('does not serve the removed conceptual page', () => {
    renderPath('/world-wide-web');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Page not found');
  });
  it('shows 404 for an invalid preview route', () => {
    renderPath('/site-map/preview/app/99');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Page not found');
  });
  it('navigates in both directions', async () => {
    const user = userEvent.setup();
    renderPath('/');
    await user.click(screen.getByRole('link', { name: 'Explore deployment options' }));
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Choose control first');
    await user.click(screen.getByRole('link', { name: /Return home/ }));
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('AI decisions your organization can defend');
  });

  it('does not render a legacy route', () => {
    renderPath('/admin/users');
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Page not found');
    expect(screen.queryByText('Admin Panel')).not.toBeInTheDocument();
  });

  it('provides titles and navigation landmarks', () => {
    renderPath('/plans');
    expect(screen.getByRole('navigation', { name: 'Primary' })).toBeVisible();
    expect(screen.getByRole('main')).toBeVisible();
  });
});

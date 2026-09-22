import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { App } from './App';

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
    expect(screen.getByRole('button', { name: /Workspace/ })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByTestId('graph-canvas').querySelectorAll('[data-edge]')).toHaveLength(8);
    expect(screen.getByRole('table', { name: 'Visible graph connections' }).querySelectorAll('[role="row"]')).toHaveLength(9);
    expect(screen.getByText('Document Experience')).toBeVisible();
    expect(screen.getByText('Session expired · Access denied · Document not found · Upload interrupted · Processing failed')).toBeVisible();
  });

  it('filters graph nodes and updates route details without stale selection', async () => {
    const user = userEvent.setup();
    renderPath('/site-map');
    expect(screen.getByText('/app/documents')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Public' }));
    expect(screen.queryByRole('button', { name: /Workspace/ })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Marketing/ })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('table', { name: 'Marketing routes' })).toBeVisible();
    expect(screen.getByTestId('graph-canvas').querySelectorAll('[data-edge]')).toHaveLength(1);
    expect(screen.getByRole('table', { name: 'Visible graph connections' }).querySelectorAll('[role="row"]')).toHaveLength(2);
    await user.click(screen.getByRole('button', { name: /Secure sharing/ }));
    expect(screen.getByText('/share/:token')).toBeVisible();
  });

  it('supports keyboard-only surface inspection', async () => {
    const user = userEvent.setup();
    renderPath('/site-map');
    const review = screen.getByRole('button', { name: /Human review/ });
    review.focus();
    await user.keyboard('{Enter}');
    expect(review).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('table', { name: 'Human review routes' })).toBeVisible();
    expect(screen.getByText('/review/:reviewId')).toBeVisible();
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

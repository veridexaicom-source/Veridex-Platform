import { useEffect } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { siteNodes } from '../../src/data/siteGraph';
import { routePurpose } from '../../src/data/routePurpose';
import { backendDestinations } from '../../src/data/backendDestinations';
import { findPage, localHref, pageLinks, pages, parentsOf, resolvedHref, type Page } from './routeRegistry';

function actionCopy(page: Page): string {
  const label = page.route.label.toLowerCase();
  if (page.surface.id === 'share') return 'A valid, scoped token is required before any shared material can be shown. The sample URL is for navigation only.';
  if (page.surface.id === 'auth') return 'Identity and session actions will appear here once the approved authentication service is connected.';
  if (label.includes('document') || label.includes('search') || label.includes('upload')) return 'Authorized document content and actions will appear after the tenant-scoped service is connected.';
  if (page.surface.access === 'Privileged') return 'This area requires verified role access and an audited service response before controls are enabled.';
  return 'Live information will appear when its source and access checks are connected.';
}
function LocalPage({ page, pathname }: { page: Page; pathname: string }) {
  const parents = parentsOf(pathname, page);
  const links = pageLinks(page);
  const dependencies = backendDestinations(page.surface.id);
  const isPublic = page.surface.id === 'home';
  useEffect(() => { document.title = `${page.route.label} · Veridex local website`; }, [page.route.label]);
  return <>
    <a className="skip-link" href="#main">Skip to content</a><header className="topbar"><Link className="brand" to="/">◈ <span>Veridex</span></Link><nav aria-label="Site areas">{siteNodes.map(surface => <Link key={surface.id} aria-current={page.surface.id === surface.id ? 'page' : undefined} className={page.surface.id === surface.id ? 'current' : ''} to={localHref(surface.id, surface.routes[0].path)}>{surface.name}</Link>)}</nav><span className="local-badge">LOCAL WEBSITE</span></header>
    <div className="layout"><aside className="sidebar"><div className="sidebar-heading"><span className="eyebrow">{page.surface.access} area</span><h2>{page.surface.name}</h2><p>{page.surface.description}</p></div><nav aria-label={`${page.surface.name} pages`}>{pages.filter(item => item.surface.id === page.surface.id).map(item => <Link key={item.pattern} aria-current={item.pattern === page.pattern ? 'page' : undefined} to={resolvedHref(item, pathname)}>{item.route.label}<span aria-hidden="true">↗</span></Link>)}</nav></aside>
      <main id="main"><nav className="breadcrumbs" aria-label="Breadcrumb">{parents.map(parent => <span className="crumb" key={parent.href}><Link to={parent.href}>{parent.page.route.label}</Link><span aria-hidden="true">/</span></span>)}<span aria-current="page">{page.route.label}</span></nav>
        <div className="hero"><div><span className="eyebrow">{page.surface.name} / {page.surface.access}</span><h1>{page.route.label}</h1><p className="lead">{routePurpose(page.surface.id, page.route.path)}</p></div><span className={isPublic ? 'state public' : 'state planned'}>Local prototype</span></div>
        <section className="feature-grid" aria-label="Page content"><div className="panel primary"><span className="eyebrow">Overview</span><h2>{page.route.label} workspace</h2><p>{actionCopy(page)}</p><div className="empty"><span className="empty-icon" aria-hidden="true">◌</span><strong>{isPublic ? 'Content in progress' : 'Service connection pending'}</strong><span>{isPublic ? 'This page is part of the local website.' : 'No account, tenant, document, or service data is simulated on this page.'}</span></div></div><div className="panel"><span className="eyebrow">Availability</span><h2>Connections</h2><p>These services must be verified before live actions can be enabled.</p><div className="dependency-list">{dependencies.length ? dependencies.map(item => item.status === 'active' && item.href ? <a className="dependency active" href={item.href} key={item.name}>{item.name}<span>Active ↗</span></a> : <span className="dependency pending" key={item.name}>{item.name}<span>Pending</span></span>) : <span className="dependency pending">Published content<span>In progress</span></span>}</div></div></section>
        <section className="related"><div className="section-title"><span className="eyebrow">Keep exploring</span><h2>Connected pages</h2></div><div className="link-grid">{links.map(item => <Link to={resolvedHref(item, pathname)} key={item.pattern} className="route-card"><span className="card-area">{item.surface.name}</span><strong>{item.route.label}</strong><span className="card-arrow">Explore →</span></Link>)}</div></section>
      </main></div><footer><span>Veridex local website · {pages.length} planned pages</span><Link to="/">Home</Link></footer>
  </>;
}
export default function App() { const { pathname } = useLocation(); const page = findPage(pathname); return page ? <LocalPage page={page} pathname={pathname} /> : <div className="not-found"><h1>Page not found</h1><p>This URL is outside the planned website.</p><Link to="/">Return home</Link></div>; }








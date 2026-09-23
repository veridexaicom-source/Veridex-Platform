import { useEffect } from 'react';
import { Link, useParams } from 'react-router-dom';
import { SiteHeader } from '../components/SiteHeader';
import { SiteFooter } from '../components/SiteFooter';
import { siteContracts, siteEdges, siteNodes } from '../data/siteGraph';
import { previewPath, resolvePreview } from '../data/routePreview';
import { routePurpose } from '../data/routePurpose';
import { backendDestinations, type BackendDestination } from '../data/backendDestinations';
import { NotFoundPage } from './NotFoundPage';

function BackendBreadcrumb({ dependencies }: { dependencies: readonly BackendDestination[] }) {
  if (!dependencies.length) return null;
  return <nav className="preview-backend-trail" aria-label="Backend breadcrumb"><ol>
    <li className="backend-trail-label">Backend dependencies</li>
    {dependencies.map((dependency) => <li key={dependency.name}>
      {dependency.status === 'active' && dependency.href
        ? <a className="backend-active" href={dependency.href}>{dependency.name}<span>Active</span></a>
        : <span className="backend-pending" aria-disabled="true" title="No verified backend endpoint is available">{dependency.name}<span>Pending</span></span>}
    </li>)}
  </ol></nav>;
}

export function RoutePreviewPage() {
  const { surfaceId, routeIndex } = useParams();
  const page = resolvePreview(surfaceId, routeIndex);
  useEffect(() => {
    if (!page) return;
    document.title = `${page.route.label} preview | Veridex AI`;
    const canonical = document.querySelector<HTMLLinkElement>('link[rel="canonical"]');
    if (canonical) canonical.href = 'https://veridexeai.com/site-map';
    let robots = document.querySelector<HTMLMetaElement>('meta[name="robots"]');
    if (!robots) {
      robots = document.createElement('meta');
      robots.name = 'robots';
      document.head.appendChild(robots);
    }
    robots.content = 'noindex, nofollow';
    return () => { robots?.remove(); };
  }, [page]);
  if (!page) return <NotFoundPage />;

  const { surface, route, index, ancestors } = page;
  const contract = siteContracts[surface.id];
  const dependencies = backendDestinations(surface.id);
  const outgoing = siteEdges.filter((edge) => edge.from === surface.id);
  const siblings = surface.routes.map((item) => ({ ...item, preview: previewPath(surface.id, item.path)! }));
  const previous = index > 0 ? siblings[index - 1] : null;
  const next = index < siblings.length - 1 ? siblings[index + 1] : null;

  return <div className="page-shell route-preview-page">
    <SiteHeader />
    <div className="preview-banner" role="status">Architecture preview · {surface.name} is {surface.status.toLowerCase()} · No product features or access permissions are active here.</div>
    <div className="preview-topbar"><span>Explore the sitemap</span><nav aria-label="Surface navigation">{siteNodes.map((node) => <Link key={node.id} to={previewPath(node.id, node.routes[0].path)!} aria-current={node.id === surface.id ? 'page' : undefined}>{node.name}</Link>)}</nav></div>
    <main className="preview-layout">
      <div className="preview-content">
        <nav className="preview-breadcrumbs" aria-label="Breadcrumb"><ol>
          <li><Link to="/">Home</Link></li>
          <li><Link to="/site-map">Site map</Link></li>
          <li><Link to={`/site-map?surface=${surface.id}`}>{surface.name}</Link></li>
          {ancestors.map((ancestor) => <li key={ancestor.id}><Link to={previewPath(surface.id, ancestor.path)!}>{ancestor.label}</Link></li>)}
          <li aria-current="page">{route.label}</li>
        </ol></nav>
        <BackendBreadcrumb dependencies={dependencies} />
        <p className="eyebrow">{surface.access} surface · Route {index + 1} of {siblings.length}</p>
        <h1>{route.label}</h1>
        <p className="preview-intro">{routePurpose(surface.id, route.path)}</p>
        <div className="preview-availability" role="status"><strong>Planned page</strong><p>The page navigation works. Its data and actions remain unavailable until the approved backend and access checks are verified.</p></div>
        <dl className="preview-facts"><div><dt>Proposed host</dt><dd>{surface.host}</dd></div><div><dt>Planned route</dt><dd><code>{route.path}</code></dd></div><div><dt>Delivery state</dt><dd>{surface.status === 'Existing' && route.path === '/' ? 'Surface exists; this route is a preview' : 'Planned'}</dd></div></dl>
        <div className="preview-page-panels"><section aria-labelledby="preview-purpose-title"><h2 id="preview-purpose-title">Surface context</h2><p>{surface.description}</p><p className="preview-muted">Accountable area: {contract.owner}. Access boundary: {surface.access.toLowerCase()}.</p></section><section aria-labelledby="preview-readiness-title"><h2 id="preview-readiness-title">Activation requirements</h2><ul><li>Reviewed page and API contract</li><li>Server-enforced authentication and authorization</li><li>Working backend dependency and truthful loading, empty, error, and retry states</li><li>Verified integration, isolation, and accessibility tests</li></ul></section></div>
        <section className="preview-dependencies" aria-labelledby="preview-dependencies-title"><h2 id="preview-dependencies-title">Backend link status</h2><p>These dependencies belong to the {surface.name} surface. Amber entries have no verified endpoint and cannot be opened.</p>{dependencies.length ? <ul>{dependencies.map((dependency) => <li key={dependency.name}><span>{dependency.name}</span><strong className={dependency.status === 'active' ? 'dependency-active' : 'dependency-pending'}>{dependency.status === 'active' ? 'Active' : 'Pending'}</strong></li>)}</ul> : <p>No backend dependency is listed for this surface.</p>}</section>
        <section className="preview-states" aria-labelledby="preview-states-title"><h2 id="preview-states-title">Required failure states</h2><ul>{contract.exceptions.map((state) => <li key={state}>{state}</li>)}</ul></section>
        <nav className="preview-pager" aria-label="Adjacent pages">{previous ? <Link to={previous.preview}>← {previous.label}</Link> : <span />}{next ? <Link to={next.preview}>{next.label} →</Link> : <span />}</nav>
        {outgoing.length > 0 && <section className="preview-crosslinks" aria-labelledby="preview-crosslinks-title"><h2 id="preview-crosslinks-title">Proposed cross-surface journeys</h2><ul>{outgoing.map((edge) => { const target = siteNodes.find((node) => node.id === edge.to)!; return <li key={edge.id}><Link to={previewPath(target.id, target.routes[0].path)!}>{edge.label} → {target.name}</Link></li>; })}</ul></section>}
      </div>
      <aside className="preview-sidebar"><h2>{surface.name} pages</h2><nav aria-label={`${surface.name} page previews`}><ul>{siblings.map((item) => <li key={item.path}><Link to={item.preview} aria-current={item.path === route.path ? 'page' : undefined}>{item.label}<code>{item.path}</code></Link></li>)}</ul></nav><Link className="preview-back" to="/web-graph">View web graph →</Link></aside>
    </main>
    <SiteFooter />
  </div>;
}

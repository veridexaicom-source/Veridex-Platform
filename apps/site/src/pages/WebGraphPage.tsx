import { useMemo, useState } from 'react';
import { PageMeta } from '../components/PageMeta';
import { SiteFooter } from '../components/SiteFooter';
import { SiteHeader } from '../components/SiteHeader';
import { siteContracts, siteEdges, siteNodes, type Access } from '../data/siteGraph';
import { pageDiagramFor } from '../data/pageDiagram';
import { previewPath } from '../data/routePreview';
import { Link, useSearchParams } from 'react-router-dom';

type Filter = Access | 'All';

const filters: readonly Filter[] = ['All', 'Public', 'Authenticated', 'Privileged'];

function edgeGeometry(from: { x: number; y: number }, to: { x: number; y: number }, curve = 0) {
  const start = { x: from.x * 10, y: from.y * 6.2 };
  const end = { x: to.x * 10, y: to.y * 6.2 };
  const dx = end.x - start.x;
  const dy = end.y - start.y;
  const length = Math.hypot(dx, dy) || 1;
  const inset = Math.min(112, length * .25);
  const x1 = start.x + dx / length * inset;
  const y1 = start.y + dy / length * inset;
  const x2 = end.x - dx / length * inset;
  const y2 = end.y - dy / length * inset;
  const cx = (x1 + x2) / 2 - dy / length * curve;
  const cy = (y1 + y2) / 2 + dx / length * curve;
  return { path: `M ${x1} ${y1} Q ${cx} ${cy} ${x2} ${y2}`, labelX: .25 * x1 + .5 * cx + .25 * x2, labelY: .25 * y1 + .5 * cy + .25 * y2 - 8 };
}

export function WebGraphPage() {
  const [searchParams] = useSearchParams();
  const [filter, setFilter] = useState<Filter>('All');
  const [selectedId, setSelectedId] = useState<string>(() => siteNodes.some((node) => node.id === searchParams.get('surface')) ? searchParams.get('surface')! : 'app');
  const visibleNodes = useMemo(() => siteNodes.filter((node) => filter === 'All' || node.access === filter), [filter]);
  const visibleIds = useMemo(() => new Set(visibleNodes.map((node) => node.id)), [visibleNodes]);
  const visibleEdges = useMemo(() => siteEdges.filter((edge) => visibleIds.has(edge.from) && visibleIds.has(edge.to)), [visibleIds]);
  const selectedNode = visibleNodes.find((node) => node.id === selectedId) ?? visibleNodes[0];
  const selectedContract = siteContracts[selectedNode.id];
  const pageDiagram = pageDiagramFor(selectedNode);
  const nodeById = new Map(siteNodes.map((node) => [node.id, node]));
  const visibleRouteCount = visibleNodes.reduce((total, node) => total + node.routes.length, 0);

  return <div className="page-shell graph-page">
    <PageMeta title="Veridex AI | Site Web Graph" path="/site-map" />
    <SiteHeader />
    <main>
      <header className="graph-hero">
        <div><p className="eyebrow">Proposed information architecture · v9.0</p><h1>One platform.<br /> Eight secure surfaces.</h1></div>
        <div className="graph-hero-aside"><p className="lead">This is a proposed route map, not a list of live features. The public Home and Plans pages are available now; other routes require implementation and verification.</p><div className="graph-featured-preview"><span className="section-kicker">Featured page preview</span><strong>Document detail</strong><code>/app/documents/:documentId</code><Link className="button" to={previewPath('app', '/app/documents/:documentId')!}>Open Document detail preview →</Link></div></div>
      </header>

      <section className="graph-section" aria-labelledby="graph-title">
        <div className="graph-toolbar">
          <div><p className="section-kicker">Interactive web graph</p><h2 id="graph-title">Platform topology</h2><p className="graph-instruction" id="graph-instruction">Select a surface to inspect its routes, ownership, security policy, dependencies, and failure states. Arrows show the direction of travel.</p><p className="graph-summary" aria-live="polite">{visibleNodes.length} surfaces · {visibleEdges.length} connections · {visibleRouteCount} routes</p></div>
          <div className="graph-filters" role="group" aria-label="Filter graph by access level">
            {filters.map((item) => <button key={item} className={filter === item ? 'active' : ''} onClick={() => setFilter(item)} aria-pressed={filter === item}>{item}</button>)}
          </div>
        </div>

        <div className="web-graph" aria-describedby="graph-instruction">
          <div className="graph-canvas" data-testid="graph-canvas">
            <svg className="graph-edges" viewBox="0 0 1000 620" preserveAspectRatio="none" role="img" aria-labelledby="edge-title edge-desc">
              <title id="edge-title">Connections between Veridex site surfaces</title>
              <desc id="edge-desc">Directed connections show sign-in, workspace entry, review, administration, and secure sharing journeys.</desc>
              <defs><marker id="arrowhead" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M 0 0 L 10 5 L 0 10 z" /></marker></defs>
              {visibleEdges.map((edge) => {
                const from = nodeById.get(edge.from)!;
                const to = nodeById.get(edge.to)!;
                const geometry = edgeGeometry(from.position, to.position, edge.curve);
                return <g key={edge.id} data-edge={edge.id}>
                  <path d={geometry.path} markerEnd="url(#arrowhead)" />
                  <text x={geometry.labelX} y={geometry.labelY} textAnchor="middle">{edge.label}</text>
                </g>;
              })}
            </svg>
            <div className="graph-nodes" aria-label={`${visibleNodes.length} site surfaces shown`}>
              {visibleNodes.map((node) => <button key={node.id} type="button" className={`graph-node access-${node.access.toLowerCase()} ${selectedNode.id === node.id ? 'selected' : ''}`} style={{ '--node-x': `${node.position.x}%`, '--node-y': `${node.position.y}%` } as React.CSSProperties} onClick={() => setSelectedId(node.id)} aria-pressed={selectedNode.id === node.id} aria-controls="surface-detail">
                <span className="node-topline"><span className="node-index">0{siteNodes.findIndex((item) => item.id === node.id) + 1}</span><span className={`status-badge status-${node.status.toLowerCase()}`}>{node.status}</span></span>
                <span className="node-copy"><strong>{node.name}</strong><small>{node.host}</small></span>
              </button>)}
            </div>
          </div>
        </div>

        <div className="access-legend" aria-label="Access legend"><span><i className="public-dot" />Public or token-scoped</span><span><i className="auth-dot" />Signed-in users</span><span><i className="privileged-dot" />Role-gated access</span></div>

        <article className="surface-detail" id="surface-detail" aria-live="polite">
          <header><div><p className="section-kicker">Selected surface</p><h3>{selectedNode.name}</h3></div><div className="detail-meta"><span>{selectedNode.access}</span><span>{selectedNode.status}</span></div></header>
          <p>{selectedNode.description}</p><code>{selectedNode.host}</code>
          <dl className="contract-grid">
            <div><dt>Accountable owner</dt><dd>{selectedContract.owner}</dd></div>
            <div><dt>Security chain</dt><dd><code>{selectedContract.securityChain}</code></dd></div>
            <div><dt>Backend dependencies</dt><dd>{selectedContract.dependencies.join(' · ')}</dd></div>
            <div><dt>Required exception states</dt><dd>{selectedContract.exceptions.join(' · ')}</dd></div>
          </dl>
          <section className="page-diagram" aria-labelledby="page-diagram-title">
            <div className="page-diagram-heading"><p className="section-kicker">Website structure diagram</p><h4 id="page-diagram-title">Pages and subpages</h4><p>Lines show page hierarchy. Cross-links show proposed journeys to other surfaces.</p></div>
            <div className="page-diagram-root"><strong>{selectedNode.name}</strong><small>{selectedNode.host}</small></div>
            <div className="page-diagram-tree" role="list" aria-label={`${selectedNode.name} page hierarchy`}>
              {pageDiagram.nodes.map((route) => <div className="page-diagram-row" role="listitem" key={route.id} style={{ '--page-depth': route.depth } as React.CSSProperties}>
                <div className="page-diagram-card"><span><strong>{route.label}</strong><code>{route.path}</code></span><small>{route.live ? 'Live' : 'Planned'}</small></div>
              </div>)}
            </div>
            {pageDiagram.links.length > 0 && <div className="page-diagram-crosslinks"><h5>Cross-links</h5><ul>{pageDiagram.links.map((link) => <li key={link.id}><span>{link.label}</span><span aria-hidden="true">→</span><strong>{link.target}</strong></li>)}</ul></div>}
          </section>
          <div className="route-table" role="table" aria-label={`${selectedNode.name} routes`}>
            <div className="route-row route-heading" role="row"><span role="columnheader">Page</span><span role="columnheader">Route</span></div>
            {selectedNode.routes.map((route) => <div className="route-row" role="row" key={`${selectedNode.id}:${route.path}`}><span role="cell">{route.label}</span><code role="cell"><Link to={previewPath(selectedNode.id, route.path)!}>{route.path}</Link></code></div>)}
          </div>
          {selectedNode.note && <p className="node-note">{selectedNode.note}</p>}
        </article>

        <section className="connection-register" aria-labelledby="connection-title">
          <div><p className="section-kicker">Accessible relationship register</p><h3 id="connection-title">Visible connections</h3></div>
          <div className="route-table" role="table" aria-label="Visible graph connections">
            <div className="connection-row route-heading" role="row"><span role="columnheader">From</span><span role="columnheader">Transition</span><span role="columnheader">To</span></div>
            {visibleEdges.map((edge) => <div className="connection-row" role="row" key={edge.id}><span role="cell">{nodeById.get(edge.from)?.name}</span><span role="cell">{edge.label}</span><span role="cell">{nodeById.get(edge.to)?.name}</span></div>)}
            {!visibleEdges.length && <p className="empty-connections">No direct connections exist between surfaces in this access filter. Choose All to restore cross-boundary context.</p>}
          </div>
        </section>
      </section>

      <section className="graph-callout"><p className="eyebrow">Architecture principle</p><h2>Bundle per security chain.</h2><p>Each surface is independently deployable and protected by the access policy appropriate to its audience. Shared navigation connects the experience without flattening its trust boundaries.</p></section>
    </main>
    <SiteFooter />
  </div>;
}

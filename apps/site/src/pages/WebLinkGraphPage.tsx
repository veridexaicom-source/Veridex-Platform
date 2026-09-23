import { useState } from 'react';
import { Link } from 'react-router-dom';
import { PageMeta } from '../components/PageMeta';
import { SiteHeader } from '../components/SiteHeader';
import { SiteFooter } from '../components/SiteFooter';
import { siteNodes } from '../data/siteGraph';
import { liveWebEdges, liveWebNodes, plannedWebEdges, plannedWebNodes, type WebGraphEdge, type WebGraphNode } from '../data/webGraph';
import { previewPath } from '../data/routePreview';

function edgePath(from: WebGraphNode, to: WebGraphNode, index: number): string {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const distance = Math.hypot(dx, dy) || 1;
  const ux = dx / distance;
  const uy = dy / distance;
  const inset = from.live ? 48 : Math.min(84 / (Math.abs(ux) || Number.EPSILON), 28 / (Math.abs(uy) || Number.EPSILON));
  const targetInset = to.live ? 48 : Math.min(84 / (Math.abs(ux) || Number.EPSILON), 28 / (Math.abs(uy) || Number.EPSILON));
  const x1 = from.x + ux * inset;
  const y1 = from.y + uy * inset;
  const x2 = to.x - ux * targetInset;
  const y2 = to.y - uy * targetInset;
  const curve = from.live ? (dx < 0 ? -24 : 24) : ((index % 5) - 2) * 5;
  const cx = (x1 + x2) / 2 - uy * curve;
  const cy = (y1 + y2) / 2 + ux * curve;
  return `M ${x1} ${y1} Q ${cx} ${cy} ${x2} ${y2}`;
}

function Graph({ nodes, edges, selected, onSelect, width, height, planned }: { nodes: readonly WebGraphNode[]; edges: readonly WebGraphEdge[]; selected: string; onSelect: (id: string) => void; width: number; height: number; planned: boolean }) {
  const byId = new Map(nodes.map((node) => [node.id, node]));
  return <div className="web-link-scroll"><div className="web-link-canvas" style={{ width, height }} data-testid="web-link-canvas">
    <svg viewBox={`0 0 ${width} ${height}`} aria-hidden="true" focusable="false">
      <defs><marker id="web-link-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0 L10 5 L0 10z" /></marker></defs>
      {edges.map((edge, index) => {
        const from = byId.get(edge.from);
        const to = byId.get(edge.to);
        if (!from || !to) return null;
        return <path key={edge.id} data-web-edge={edge.id} className={edge.kind === 'hyperlink' ? 'live-edge' : 'planned-edge'} d={edgePath(from, to, index)} markerEnd="url(#web-link-arrow)" />;
      })}
    </svg>
    {planned && siteNodes.map((surface, column) => <div className="web-link-column" key={surface.id} style={{ left: 150 + column * 270 }}>{surface.name}<small>{surface.routes.length} pages</small></div>)}
    {nodes.map((node) => <button key={node.id} type="button" data-web-node={node.id} className={`web-link-node ${node.live ? 'live' : 'planned'} ${selected === node.id ? 'selected' : ''}`} style={{ left: node.x, top: node.y }} onClick={() => onSelect(node.id)} aria-pressed={selected === node.id} aria-label={`${node.label}, ${node.host}${node.path}`}><span>{node.label}</span>{planned && <small>{node.path}</small>}</button>)}
  </div></div>;
}

export function WebLinkGraphPage() {
  const [mode, setMode] = useState<'live' | 'planned'>('planned');
  const [selected, setSelected] = useState('app:/app/documents/:documentId');
  const planned = mode === 'planned';
  const nodes = planned ? plannedWebNodes : liveWebNodes;
  const edges = planned ? plannedWebEdges : liveWebEdges;
  const current = nodes.find((node) => node.id === selected) ?? nodes[0];
  const outgoing = edges.filter((edge) => edge.from === current.id);
  const drawnEdges = planned ? outgoing : edges;
  const byId = new Map(nodes.map((node) => [node.id, node]));
  const chooseMode = (next: 'live' | 'planned') => { setMode(next); setSelected(next === 'live' ? liveWebNodes[0].id : 'app:/app/documents/:documentId'); };
  return <div className="page-shell graph-page web-link-page">
    <PageMeta title="Web Graph | Veridex AI" path="/web-graph" />
    <SiteHeader />
    <main>
      <header className="graph-hero"><div><p className="eyebrow">Directed graph of pages and links</p><h1>Veridex Web Graph</h1></div><p className="lead">Every circle is a page. Select a page to see where its links go. The planned view includes all 60 route previews and keeps them distinct from live product features.</p></header>
      <section className="graph-section" aria-labelledby="web-link-title">
        <div className="graph-toolbar"><div><p className="section-kicker">Page network</p><h2 id="web-link-title">{planned ? 'All 60 planned pages' : 'Live public pages'}</h2><p className="graph-instruction">{planned ? 'All planned pages are shown. Dashed arrows reveal the selected preview page’s outgoing links; select any page to inspect and open its destinations.' : 'Solid arrows represent links in the shared header and footer.'}</p><p className="graph-summary">{nodes.length} pages · {edges.length} directed links</p></div><div className="graph-filters" role="group" aria-label="Web graph view"><button type="button" className={!planned ? 'active' : ''} aria-pressed={!planned} onClick={() => chooseMode('live')}>Live links</button><button type="button" className={planned ? 'active' : ''} aria-pressed={planned} onClick={() => chooseMode('planned')}>Planned routes</button></div></div>
        <div className="web-link-legend" aria-label="Link status legend"><span className="legend-live">Live public page</span><span className="legend-preview">Working preview link</span><span className="legend-pending">Backend pending — no link</span></div>
        {planned && <nav className="web-link-shortcuts" aria-label="Planned surface shortcuts">{siteNodes.map((surface) => <button type="button" key={surface.id} onClick={() => setSelected(`${surface.id}:${surface.routes[0].path}`)}>{surface.name} <span>{surface.routes.length}</span></button>)}</nav>}
        <Graph nodes={nodes} edges={drawnEdges} selected={current.id} onSelect={setSelected} width={planned ? 1920 : 1000} height={planned ? 1240 : 420} planned={planned} />
        <section className="web-link-detail" aria-live="polite"><div><p className="section-kicker">Selected page</p><h3>{current.label}</h3><p><code>{current.host}{current.path}</code> <span>{current.live ? 'Live' : 'Planned preview'}</span></p>{current.live ? <Link to={current.path}>Open page</Link> : <Link to={previewPath(current.surface, current.path)!}>Open {current.label} preview</Link>}</div><div><h4>Links from this page ({outgoing.length})</h4>{outgoing.length ? <ul className="web-link-destinations">{outgoing.map((edge) => { const target = byId.get(edge.to)!; return <li key={edge.id}><Link to={target.live ? target.path : previewPath(target.surface, target.path)!}>{target.label}<small>{target.path}</small></Link><span>{edge.kind === 'proposed transition' ? edge.label : edge.kind}</span></li>; })}</ul> : <p>No outgoing link is defined in this view.</p>}</div></section>
        <p className="web-link-note">Planned pages are navigable architecture previews. The real app, review, and admin routes remain disabled until their security and service gates pass. <Link to="/site-map">View the surface site map</Link>.</p>
      </section>
    </main>
    <SiteFooter />
  </div>;
}

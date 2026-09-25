import { useEffect, useState, type ReactNode } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { siteNodes } from '../../src/data/siteGraph';
import { localHref, pages, parentsOf, resolvedHref, type Page } from './routeRegistry';

export function Badge({ tone, children }: { tone: 'ok' | 'warn' | 'bad' | 'info' | 'muted'; children: ReactNode }) {
  return <span className={`badge badge-${tone}`}>{children}</span>;
}

export function statusTone(status: string): 'ok' | 'warn' | 'bad' | 'info' | 'muted' {
  const s = status.toLowerCase();
  if (/(verified|active|operational|healthy|succeeded|paid|connected|enforced|done|allowed|completed|online)/.test(s)) return 'ok';
  if (/(review|processing|queued|invited|pending|degraded|current|dry-run|onboarding|awaiting|progress|running|paused)/.test(s)) return 'warn';
  if (/(failed|denied|suspended|expired|overdue|revoked)/.test(s)) return 'bad';
  if (/(draft|trial|available)/.test(s)) return 'info';
  return 'muted';
}

export function confidenceTone(value: number): 'ok' | 'warn' | 'bad' | 'muted' {
  if (value >= 90) return 'ok';
  if (value >= 70) return 'warn';
  if (value > 0) return 'bad';
  return 'muted';
}

export function Stat({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return <div className="stat"><span className="stat-label">{label}</span><strong className="stat-value">{value}</strong>{hint && <span className="stat-hint">{hint}</span>}</div>;
}

export function StatRow({ children }: { children: ReactNode }) {
  return <div className="stat-row">{children}</div>;
}

export function Panel({ title, kicker, actions, children, span }: { title?: string; kicker?: string; actions?: ReactNode; children: ReactNode; span?: boolean }) {
  return <section className={span ? 'panel panel-span' : 'panel'}>
    {(title || actions) && <header className="panel-head"><div>{kicker && <span className="eyebrow">{kicker}</span>}{title && <h2>{title}</h2>}</div>{actions}</header>}
    {children}
  </section>;
}

export function DataTable({ head, rows, aria }: { head: string[]; rows: ReactNode[][]; aria: string }) {
  return <div className="table-wrap"><table aria-label={aria}>
    <thead><tr>{head.map((cell) => <th key={cell}>{cell}</th>)}</tr></thead>
    <tbody>{rows.map((cells, index) => <tr key={index}>{cells.map((cell, cellIndex) => <td key={cellIndex}>{cell}</td>)}</tr>)}</tbody>
  </table></div>;
}

export function Meter({ value, label }: { value: number; label: string }) {
  return <div className="meter"><div className="meter-head"><span>{label}</span><strong>{value}%</strong></div><div className="meter-track"><span style={{ width: `${Math.min(100, Math.max(0, value))}%` }} /></div></div>;
}

export function Shell({ page, pathname, children, actions }: { page: Page; pathname: string; children: ReactNode; actions?: ReactNode }) {
  const parents = parentsOf(pathname, page);
  const siblings = pages.filter((item) => item.surface.id === page.surface.id);
  useEffect(() => { document.title = `${page.route.label} · Veridex ${page.surface.name}`; }, [page.route.label, page.surface.name]);
  const surfaceHome = localHref(page.surface.id, page.surface.routes[0].path);
  const [accountOpen, setAccountOpen] = useState(false);
  const location = useLocation();
  useEffect(() => { setAccountOpen(false); }, [location.pathname]);
  const topAreas = siteNodes.filter((surface) => !['auth', 'home'].includes(surface.id));
  const accountLinks = pages.filter((item) => item.surface.id === 'auth' && ['/login', '/logout', '/forgot-password'].includes(item.route.path));
  const sidebarItems = page.surface.id === 'auth' ? siblings.filter((item) => !['/invite', '/select-tenant', '/reset-password'].includes(item.route.path)) : siblings;
  const extraSidebarLinks: { label: string; to: string }[] =
    page.surface.id === 'tenant' ? [{ label: 'Invite', to: '/invite' }, { label: 'Reset password', to: '/reset-password' }] :
    page.surface.id === 'admin' ? [{ label: 'Select tenant', to: '/select-tenant' }, { label: 'Reset password', to: '/reset-password' }] : [];
  return <>
    <a className="skip-link" href="#main">Skip to content</a>
    <header className="topbar">
      <Link className={`brand${page.surface.id === 'home' ? ' current-area' : ''}`} aria-current={page.surface.id === 'home' ? 'page' : undefined} to="/"><span className="brand-mark" aria-hidden="true">◈</span><span>Veridex<small>{page.surface.name}</small></span></Link>
      <nav aria-label="Site areas">{topAreas.map((surface) => <Link key={surface.id} aria-current={page.surface.id === surface.id ? 'page' : undefined} className={page.surface.id === surface.id ? 'current' : ''} to={localHref(surface.id, surface.routes[0].path)}>{surface.name}</Link>)}</nav>
      <div className="account">
        <button type="button" className="user-chip" aria-expanded={accountOpen} aria-haspopup="menu" onClick={() => setAccountOpen((open) => !open)}><span className="avatar" aria-hidden="true">AO</span>Amara Osei</button>
        {accountOpen && <div className="account-menu" role="menu" aria-label="Account and identity">
          <span className="account-menu-head">Amara Osei<br /><small>amara@acme-demo.io</small></span>
          {accountLinks.map((item) => <Link key={item.pattern} role="menuitem" to={item.href}>{item.route.label}</Link>)}
        </div>}
      </div>
      <span className="local-badge">PROTOTYPE</span>
    </header>
    <div className="layout">
      <aside className="sidebar">
      <div className="sidebar-heading"><span className={`eyebrow access-${page.surface.access.toLowerCase()}`}>{page.surface.access} area</span><h2><Link to={surfaceHome}>{page.surface.name}</Link></h2></div>
        <nav aria-label={`${page.surface.name} pages`}>
          {sidebarItems.map((item) => <Link key={item.pattern} aria-current={item.pattern === page.pattern ? 'page' : undefined} to={resolvedHref(item, pathname)}>{item.route.label}</Link>)}
          {extraSidebarLinks.map((item) => <Link key={item.to} aria-current={item.to === pathname ? 'page' : undefined} to={item.to}>{item.label}</Link>)}
        </nav>
      </aside>
      <main id="main">
        <nav className="breadcrumbs" aria-label="Breadcrumb">{parents.map((parent) => <span className="crumb" key={parent.href}><Link to={parent.href}>{parent.page.route.label}</Link><span aria-hidden="true">/</span></span>)}<span aria-current="page">{page.route.label}</span></nav>
        <div className="page-head">
          <div>
            <h1>{page.route.label}</h1>
            <code className="page-route">{page.surface.host}{page.route.path}</code>
            {/* The header account is sample data on every page, so every page carries the label. */}
            {' '}<Badge tone="warn">Sample data</Badge>
          </div>
          {actions && <div className="page-actions">{actions}</div>}
        </div>
        {children}
      </main>
    </div>
  </>;
}

export function Field({ label, type = 'text', placeholder, value }: { label: string; type?: string; placeholder?: string; value?: string }) {
  return <label className="field"><span>{label}</span><input type={type} placeholder={placeholder} defaultValue={value} /></label>;
}

export function Toggle({ label, hint, on = false }: { label: string; hint: string; on?: boolean }) {
  return <div className="toggle-row"><div><strong>{label}</strong><span>{hint}</span></div><span className={on ? 'toggle on' : 'toggle'} role="switch" aria-checked={on} aria-label={label} tabIndex={0} /></div>;
}

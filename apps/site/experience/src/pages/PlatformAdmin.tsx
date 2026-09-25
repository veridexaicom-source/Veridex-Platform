import { Link } from 'react-router-dom';
import { auditEvents, buckets, dsarRequests, healthServices, jobs, policies, tenants } from '../mock';
import { Badge, DataTable, Meter, Panel, Stat, StatRow, statusTone } from '../ui';

function HubCard({ to, kicker, title, body }: { to: string; kicker: string; title: string; body: string }) {
  return <Link className="hub-card" to={to}><span className="eyebrow">{kicker}</span><strong>{title}</strong><span>{body}</span></Link>;
}

export function AdminDashboardPage() {
  return <>
    <StatRow>
      <Stat label="Tenants" value="5" hint="1 onboarding" />
      <Stat label="Total documents" value="77,369" hint="across all regions" />
      <Stat label="Platform health" value="98.7%" hint="ingestion degraded" />
      <Stat label="Open DSARs" value="2" hint="1 awaiting approval" />
    </StatRow>
    <div className="grid-3">
      <HubCard to="/platform-admin/identity" kicker="Hub" title="Identity" body="Providers, sessions, global RBAC and break-glass accounts." />
      <HubCard to="/platform-admin/operations" kicker="Hub" title="Operations" body="Jobs, queues, health and incident state across services." />
      <HubCard to="/platform-admin/data" kicker="Hub" title="Data" body="Storage, retention enforcement and residency pinning." />
      <HubCard to="/platform-admin/ai" kicker="Hub" title="AI" body="Model versions, extraction quality and policy-gated enrichment." />
      <HubCard to="/platform-admin/security" kicker="Hub" title="Security" body="Allowlists, audit integrity and DSAR operations." />
    </div>
    <Panel span title="Tenants needing attention">
      <DataTable aria="Tenant attention" head={['Tenant', 'Plan', 'Region', 'Documents', 'Health']}
        rows={tenants.filter((tenant) => tenant.health !== 'Healthy').map((tenant) => [<strong key="n">{tenant.name}</strong>, tenant.plan, tenant.region, tenant.docs, <Badge key="h" tone={statusTone(tenant.health)}>{tenant.health}</Badge>])} />
    </Panel>
  </>;
}

export function AdminIdentityHubPage() {
  return <>
    <StatRow><Stat label="Users (all tenants)" value="1,912" hint="+41 this month" /><Stat label="SSO coverage" value="100%" hint="password fallback: break-glass only" /><Stat label="MFA adoption" value="94%" hint="privileged roles: 100%" /></StatRow>
    <div className="grid-2">
      <Panel title="Evergreen checks"><ul className="plain-list">
        <li><strong>Break-glass accounts</strong><span>2, sealed · last tested 12 days ago</span></li>
        <li><strong>Stale sessions</strong><span>17 revoked in nightly sweep</span></li>
        <li><strong>Privilege escalations</strong><span>0 in 30 days · all require second approver</span></li>
      </ul></Panel>
      <Panel title="Related"><div className="btn-col"><Link className="btn" to="/platform-admin/roles">Global RBAC</Link><Link className="btn" to="/platform-admin/audit">Platform audit log</Link></div></Panel>
    </div>
  </>;
}

export function AdminOperationsHubPage() {
  return <>
    <StatRow><Stat label="Jobs (24h)" value="1,204" hint="99.5% succeeded" /><Stat label="Queue depth" value="318" hint="ingestion backlog" /><Stat label="Degraded services" value="1" hint="ingestion pipeline" /></StatRow>
    <div className="grid-2">
      <Panel title="Failing job" kicker="audit-log-compaction"><p>Compaction failed at 06:00 with a WORM lock contention. Retried at 06:30 and queued behind retention sweep. No audit data at risk — appends continue to the active segment.</p><Link className="btn" to="/platform-admin/jobs">Open jobs</Link></Panel>
      <Panel title="Related"><div className="btn-col"><Link className="btn" to="/platform-admin/health">Service health</Link><Link className="btn" to="/platform-admin/jobs">All jobs</Link></div></Panel>
    </div>
  </>;
}

export function AdminDataHubPage() {
  return <>
    <StatRow><Stat label="Storage (all regions)" value="1.9 TB" hint="EU-pinned" /><Stat label="WORM-locked" value="310 GB" hint="audit + lineage" /><Stat label="Residency violations" value="0" hint="policy enforced" /></StatRow>
    <div className="grid-2">
      <Panel title="Residency"><Meter value={100} label="EU data in EU regions" /><Meter value={100} label="Backups in-region" /><Meter value={98} label="Tenants with retention policy" /></Panel>
      <Panel title="Related"><div className="btn-col"><Link className="btn" to="/platform-admin/storage">Storage</Link><Link className="btn" to="/platform-admin/policies">Data policies</Link></div></Panel>
    </div>
  </>;
}

export function AdminAiHubPage() {
  return <>
    <StatRow><Stat label="Extraction model" value="vex-extract v4.2" hint="rolled out Sep 18" /><Stat label="Auto-verified rate" value="91%" hint="threshold-gated" /><Stat label="Fields with citations" value="100%" hint="hard requirement" /></StatRow>
    <div className="grid-2">
      <Panel title="Quality"><Meter value={91} label="Auto-verified (tenant avg)" /><Meter value={97} label="Citation precision" /><Meter value={4} label="Enrichment on PII-class docs (blocked at 0)" /></Panel>
      <Panel title="Guardrails"><ul className="plain-list">
        <li><strong>No training on tenant data</strong><span>Contractual + architectural</span></li>
        <li><strong>Human gate above risk threshold</strong><span>Enforced per tenant policy</span></li>
        <li><strong>Model rollback</strong><span>Last exercised Sep 2 · 4 min</span></li>
      </ul></Panel>
    </div>
  </>;
}

export function AdminSecurityHubPage() {
  return <>
    <StatRow><Stat label="IP allowlist entries" value="12" hint="admin surface only" /><Stat label="Denied requests (24h)" value="34" hint="all logged" /><Stat label="Audit integrity" value="Verified" hint="chain check hourly" /></StatRow>
    <div className="grid-2">
      <Panel title="Access boundary"><ul className="plain-list">
        <li><strong>Platform admin surface</strong><span>Requires allowlisted network + superadmin</span></li>
        <li><strong>Sharing surface</strong><span>Token-scoped only, isolated bundle</span></li>
        <li><strong>Cross-tenant reads</strong><span>Architecturally impossible · row-level tenancy</span></li>
      </ul></Panel>
      <Panel title="Related"><div className="btn-col"><Link className="btn" to="/platform-admin/dsar">DSAR console</Link><Link className="btn" to="/platform-admin/audit">Audit log</Link></div></Panel>
    </div>
  </>;
}

export function AdminTenantsPage() {
  return <Panel span title="Tenants" actions={<button className="btn primary" type="button">Provision tenant</button>}>
    <DataTable aria="Tenants" head={['Tenant', 'Plan', 'Region', 'Documents', 'Health', '']}
      rows={tenants.map((tenant) => [<strong key="n">{tenant.name}</strong>, tenant.plan, tenant.region, tenant.docs, <Badge key="h" tone={statusTone(tenant.health)}>{tenant.health}</Badge>, <button key="i" className="btn tiny" type="button">Impersonate (audited)</button>])} />
  </Panel>;
}

export function AdminRolesPage() {
  return <Panel span title="Global RBAC" kicker="Platform-wide roles">
    <DataTable aria="Global roles" head={['Role', 'Holders', 'Scope', 'Last reviewed']}
      rows={[
        ['Superadmin', '2', 'Full platform control · dual approval', 'Sep 1, 2026'],
        ['Support engineer', '4', 'Read-only diagnostics · time-boxed', 'Sep 1, 2026'],
        ['Compliance auditor', '1', 'Audit + DSAR read access', 'Aug 15, 2026'],
        ['Billing operator', '2', 'Invoices and plans only', 'Aug 15, 2026'],
      ].map((row) => row)} />
  </Panel>;
}

export function AdminDsarPage() {
  return <Panel span title="Data subject requests" actions={<button className="btn primary" type="button">Register request</button>}>
    <DataTable aria="DSAR requests" head={['Request', 'Subject', 'Type', 'State', 'Deadline']}
      rows={dsarRequests.map((request) => [<strong key="i">{request.id}</strong>, request.subject, request.type, <Badge key="s" tone={statusTone(request.state)}>{request.state}</Badge>, request.due])} />
  </Panel>;
}

export function AdminJobsPage() {
  return <Panel span title="Jobs" kicker="All queues">
    <DataTable aria="Jobs" head={['Job', 'Queue', 'State', 'Started', 'Duration']}
      rows={jobs.map((job) => [<code key="n">{job.name}</code>, job.queue, <Badge key="s" tone={statusTone(job.state)}>{job.state}</Badge>, job.ran, job.duration])} />
  </Panel>;
}

export function AdminStoragePage() {
  return <Panel span title="Storage" kicker="MinIO · per-region buckets">
    <DataTable aria="Platform storage" head={['Bucket', 'Region', 'Used', 'Objects', 'Policy']}
      rows={buckets.map((bucket) => [<strong key="n">{bucket.name}</strong>, bucket.region, bucket.used, bucket.objects, <Badge key="p" tone="info">{bucket.policy}</Badge>])} />
  </Panel>;
}

export function AdminPoliciesPage() {
  return <Panel span title="Policies">
    <DataTable aria="Platform policies" head={['Policy', 'Scope', 'Effect', 'State']}
      rows={policies.map((policy) => [<strong key="n">{policy.name}</strong>, policy.scope, policy.effect, <Badge key="s" tone={statusTone(policy.state)}>{policy.state}</Badge>])} />
  </Panel>;
}

export function AdminHealthPage() {
  return <Panel span title="Service health" actions={<Badge tone="warn">1 degraded</Badge>}>
    <DataTable aria="Service health" head={['Service', 'State', 'p50 latency']}
      rows={healthServices.map((service) => [<strong key="n">{service.name}</strong>, <Badge key="s" tone={statusTone(service.state)}>{service.state}</Badge>, service.latency])} />
  </Panel>;
}

export function AdminAuditPage() {
  return <Panel span title="Platform audit log" kicker="Append-only · integrity chain verified hourly">
    <DataTable aria="Platform audit" head={['Time', 'Actor', 'Action', 'Target', 'Result']}
      rows={[...auditEvents.map((event) => [event.time, event.actor, event.action, event.target, <Badge key="r" tone={statusTone(event.result)}>{event.result}</Badge>]),
        ['07:12', 'Support engineer', 'Read-only diagnostics', 'Helios Energy ingestion', <Badge key="a" tone="ok">Allowed</Badge>],
        ['06:30', 'System', 'Retry compaction', 'audit-worm segment 441', <Badge key="b" tone="warn">Queued</Badge>],
      ]} />
  </Panel>;
}

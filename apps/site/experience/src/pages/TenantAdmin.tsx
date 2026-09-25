import { auditEvents, buckets, groups, integrations, invitations, members, policies, roles } from '../mock';
import { Badge, DataTable, Meter, Panel, Stat, StatRow, statusTone, Toggle, Field } from '../ui';

export function TenantDashboardPage() {
  return <>
    <StatRow>
      <Stat label="Members" value="7" hint="2 invitations pending" />
      <Stat label="Documents" value="1,284" hint="412 GB governed" />
      <Stat label="Open reviews" value="6" hint="2 high risk" />
      <Stat label="Policy violations (30d)" value="1" hint="download denied" />
    </StatRow>
    <div className="grid-2">
      <Panel title="Governance posture"><Meter value={86} label="Corpus verified" /><Meter value={100} label="SSO coverage" /><Meter value={92} label="MFA adoption" /><Meter value={100} label="Sharing links with expiry" /></Panel>
      <Panel title="Recent audit events">
        <DataTable aria="Audit preview" head={['Time', 'Actor', 'Action', 'Result']}
          rows={auditEvents.slice(0, 4).map((event) => [event.time, event.actor, event.action, <Badge key="r" tone={statusTone(event.result)}>{event.result}</Badge>])} />
      </Panel>
    </div>
  </>;
}

export function TenantUsersPage() {
  return <Panel span title="Members" kicker="Acme Demo Corp" actions={<button className="btn primary" type="button">Invite member</button>}>
    <DataTable aria="Members" head={['Name', 'Email', 'Role', 'Status', 'Last active']}
      rows={members.map((member) => [<strong key="n">{member.name}</strong>, member.email, member.role, <Badge key="s" tone={statusTone(member.status)}>{member.status}</Badge>, member.lastActive])} />
  </Panel>;
}

export function TenantInvitationsPage() {
  return <Panel span title="Invitations" actions={<button className="btn primary" type="button">New invitation</button>}>
    <DataTable aria="Invitations" head={['Email', 'Role', 'Sent', 'Expires', 'Actions']}
      rows={invitations.map((inv) => [inv.email, inv.role, inv.sent, <Badge key="e" tone={inv.expires === 'Expired' ? 'bad' : 'warn'}>{inv.expires}</Badge>, <button key="r" className="btn tiny" type="button">Resend</button>])} />
  </Panel>;
}

export function TenantGroupsPage() {
  return <Panel span title="Groups">
    <DataTable aria="Groups" head={['Group', 'Members', 'Scope']}
      rows={groups.map((group) => [<strong key="n">{group.name}</strong>, String(group.members), group.scope])} />
  </Panel>;
}

export function TenantRolesPage() {
  return <Panel span title="Roles" actions={<button className="btn primary" type="button">Create role</button>}>
    <DataTable aria="Roles" head={['Role', 'Members', 'Permissions', 'Type']}
      rows={roles.map((role) => [<strong key="n">{role.name}</strong>, String(role.members), role.permissions, <Badge key="t" tone={role.builtin ? 'muted' : 'info'}>{role.builtin ? 'Built-in' : 'Custom'}</Badge>])} />
  </Panel>;
}

export function TenantPermissionsPage() {
  const matrix: readonly (readonly [string, boolean, boolean, boolean, boolean])[] = [
    ['View verified documents', true, true, true, true],
    ['Upload & edit drafts', true, true, false, false],
    ['Submit for review', true, true, false, false],
    ['Decide review gates', true, false, true, false],
    ['Create secure share links', true, true, false, false],
    ['Manage members & roles', true, false, false, false],
    ['Configure retention policies', true, false, false, false],
  ];
  const heads = ['Capability', 'Tenant admin', 'Editor', 'Reviewer', 'Viewer'];
  return <Panel span title="Permission matrix">
    <DataTable aria="Permission matrix" head={heads} rows={matrix.map((row) => row.map((cell, index) => index === 0 ? <strong key={index}>{cell}</strong> : <span key={index} className={cell ? 'perm yes' : 'perm no'}>{cell ? '✓' : '—'}</span>))} />
  </Panel>;
}

export function TenantAuditPage() {
  return <Panel span title="Audit log" kicker="Append-only · WORM retained 7 years">
    <DataTable aria="Audit log" head={['Time', 'Actor', 'Action', 'Target', 'Result']}
      rows={auditEvents.map((event) => [event.time, event.actor, event.action, event.target, <Badge key="r" tone={statusTone(event.result)}>{event.result}</Badge>])} />
  </Panel>;
}

export function TenantAuthPage() {
  return <div className="grid-2">
    <Panel title="Single sign-on">
      <Toggle label="Microsoft Entra ID" hint="SAML + SCIM provisioning · enforced for all members" on />
      <Toggle label="Fallback passwords" hint="Allowed only for break-glass account" />
      <Toggle label="Session lifetime" hint="8 hours · sliding refresh" on />
    </Panel>
    <Panel title="Multi-factor">
      <Toggle label="Require TOTP for reviewers" hint="Policy: privilege requires MFA" on />
      <Toggle label="Require passkeys for admins" hint="Phishing-resistant only" on />
      <Toggle label="Remember device 30 days" hint="Off for privileged roles" />
    </Panel>
  </div>;
}

export function TenantDataGovernancePage() {
  return <>
    <div className="grid-2">
      <Panel title="Retention">
        <Toggle label="Trash purges after 30 days" hint="Hard delete, logged" on />
        <Toggle label="Drafts archive after 90 days" hint="Dry-run reporting first" on />
        <Toggle label="Legal hold override" hint="0 active holds" />
      </Panel>
      <Panel title="Classification & privacy">
        <Toggle label="PII enrichment lock" hint="Deny AI enrichment on PII-class docs" on />
        <Toggle label="Region pinning (EU)" hint="Data never leaves EU regions" on />
        <Toggle label="DSAR self-service" hint="Verified export in 12 days SLA" on />
      </Panel>
    </div>
    <Panel span title="Active policies">
      <DataTable aria="Policies" head={['Policy', 'Scope', 'Effect', 'State']}
        rows={policies.slice(0, 3).map((policy) => [<strong key="n">{policy.name}</strong>, policy.scope, policy.effect, <Badge key="s" tone={statusTone(policy.state)}>{policy.state}</Badge>])} />
    </Panel>
  </>;
}

export function TenantFilePoliciesPage() {
  return <Panel span title="File policies">
    <DataTable aria="File policies" head={['Rule', 'Applies to', 'Action', 'State']}
      rows={[
        ['Block executable uploads', 'All folders', 'Quarantine + alert', <Badge key="a" tone="ok">Enforced</Badge>],
        ['Contracts require review', 'Contracts, Legal', 'Route to Gate 6 approver', <Badge key="b" tone="ok">Enforced</Badge>],
        ['Invoices over €10,000', 'Finance', 'Human approval required', <Badge key="c" tone="ok">Enforced</Badge>],
        ['Image OCR language check', 'Ingest', 'Flag non-EN/NO documents', <Badge key="d" tone="warn">Dry-run</Badge>],
      ].map((row) => row)} />
  </Panel>;
}

export function TenantStoragePage() {
  return <>
    <StatRow><Stat label="Used" value="462 GB" hint="of 500 GB quota" /><Stat label="Objects" value="1.6 M" hint="4 buckets" /><Stat label="WORM-locked" value="96 GB" hint="audit material" /></StatRow>
    <Panel span title="Buckets">
      <DataTable aria="Storage buckets" head={['Bucket', 'Region', 'Used', 'Objects', 'Policy']}
        rows={buckets.map((bucket) => [<strong key="n">{bucket.name}</strong>, bucket.region, bucket.used, bucket.objects, policyState(bucket.policy)])} />
    </Panel>
  </>;
}
function policyState(policy: string) { return <Badge tone="info">{policy}</Badge>; }

export function TenantIntegrationsPage() {
  return <div className="grid-3">{integrations.map((integration) => <Panel key={integration.name} title={integration.name} kicker={integration.kind} actions={<Badge tone={statusTone(integration.state)}>{integration.state}</Badge>}>
    {integration.state === 'Available'
      ? <button className="btn" type="button">Connect</button>
      : <form className="form" onSubmit={(event) => event.preventDefault()}><Field label="Webhook / tenant ID" value={`cfg-${integration.name.toLowerCase().replace(/[^a-z]+/g, '-')}`} /><button className="btn" type="submit">Save</button></form>}
  </Panel>)}</div>;
}

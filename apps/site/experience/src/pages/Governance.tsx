import { govControls, govControlTests, govDecisions, govEvidence, govExceptions, govGlossary, govKpis, govPolicies, govRules } from '../mock';
import { Badge, DataTable, Meter, Panel, Stat, StatRow, statusTone } from '../ui';

export function GovDashboardPage() {
  return <>
    <StatRow>
      <Stat label="Active policies" value="3" hint="1 in approval" />
      <Stat label="Active rules" value="3" hint="1 failing tests" />
      <Stat label="Decisions (24h)" value="214" hint="91% auto-approved" />
      <Stat label="Controls passing" value="2 of 4" hint="1 failing · 1 scheduled" />
    </StatRow>
    <div className="grid-2">
      <Panel title="Review SLA" kicker="48h reviewer / 24h compliance / 24h approver">
        <Meter value={96} label="Reviewer SLA" /><Meter value={98} label="Compliance SLA" /><Meter value={91} label="Approver SLA" />
      </Panel>
      <Panel title="Pending approvals" kicker="PolicyApprovalWorkflow">
        <DataTable aria="Pending approvals" head={['Item', 'Kind', 'Waiting on']}
          rows={[
            ['External sharing expiry v2.0', 'Policy', <Badge key="a" tone="warn">Compliance · 12h left</Badge>],
            ['EXC-031 legacy SFTP', 'Exception', <Badge key="b" tone="warn">Approver · 20h left</Badge>],
          ]} />
      </Panel>
    </div>
  </>;
}

export function GovPoliciesPage() {
  return <Panel span title="Policy studio" kicker="Author · version · approve" actions={<button className="btn primary" type="button">New policy</button>}>
    <DataTable aria="Policies" head={['Policy', 'Version', 'State', 'Owner', 'Updated']}
      rows={govPolicies.map((policy) => [<strong key="n">{policy.name}</strong>, <code key="v">{policy.version}</code>, <Badge key="s" tone={policy.state === 'Active' ? 'ok' : policy.state === 'Draft' ? 'info' : 'warn'}>{policy.state}</Badge>, policy.owner, policy.updated])} />
    <p className="muted">Publishing a policy runs a Temporal PolicyApprovalWorkflow — reviewer → compliance → approver, each with SLA timers and escalation.</p>
  </Panel>;
}

export function GovRulesPage() {
  return <>
    <Panel span title="Rule studio" kicker="Visual rule builder with regression tests" actions={<button className="btn primary" type="button">New rule</button>}>
      <DataTable aria="Rules" head={['Rule', 'Regression tests', 'State']}
        rows={govRules.map((rule) => [<code key="n">{rule.name}</code>, rule.tests, <Badge key="s" tone={statusTone(rule.state)}>{rule.state}</Badge>])} />
    </Panel>
    <Panel span title="Rule tester" kicker="Try a fact set">
      <form className="form" onSubmit={(event) => event.preventDefault()}>
        <label className="field"><span>Facts (JSON)</span><textarea rows={3} defaultValue='{ "invoice_total": 48210, "doc": { "class": "Finance" } }' /></label>
        <button className="btn" type="submit">Run test</button>
      </form>
      <p className="success-note">Result: <strong>require_human</strong> — invoice_total exceeds the €10,000 threshold. Decision would route to gate 4 review.</p>
    </Panel>
  </>;
}

export function GovDecisionsPage() {
  return <Panel span title="Decision explorer" kicker="Every decision is replayable">
    <DataTable aria="Decisions" head={['Decision', 'Policy', 'Outcome', 'Approver', 'Latency', 'When']}
      rows={govDecisions.map((decision) => [<strong key="i">{decision.id}</strong>, decision.policy, decision.outcome, decision.approver, decision.latency, decision.when])} />
    <p className="muted">Each decision carries input facts, rule and policy versions, approver identity, and a WORM-stored lineage hash.</p>
  </Panel>;
}

export function GovCompliancePage() {
  return <Panel span title="Compliance console" kicker="Controls across frameworks" actions={<button className="btn" type="button">Map framework</button>}>
    <DataTable aria="Controls" head={['Control', 'Name', 'Framework', 'State', 'Last test']}
      rows={govControls.map((control) => [<strong key="i">{control.id}</strong>, control.name, control.framework, <Badge key="s" tone={control.state.includes('failing') ? 'bad' : control.state.includes('passing') ? 'ok' : 'warn'}>{control.state}</Badge>, control.lastTest])} />
  </Panel>;
}

export function GovExceptionsPage() {
  return <Panel span title="Exception management" kicker="Time-boxed, approved deviations" actions={<button className="btn primary" type="button">Request exception</button>}>
    <DataTable aria="Exceptions" head={['Exception', 'Control', 'Reason', 'Expiry', 'State']}
      rows={govExceptions.map((exception) => [<strong key="i">{exception.id}</strong>, exception.control, exception.reason, exception.expires, <Badge key="s" tone={statusTone(exception.state)}>{exception.state}</Badge>])} />
    <p className="muted">Exceptions run through ExceptionApprovalWorkflow and cannot self-renew; expiry blocks the deviation automatically.</p>
  </Panel>;
}

export function GovEvidencePage() {
  return <Panel span title="Evidence management" kicker="Scheduled collection · hash-pinned">
    <DataTable aria="Evidence" head={['Evidence', 'Control', 'Kind', 'Collected', 'Integrity hash']}
      rows={govEvidence.map((item) => [<strong key="i">{item.id}</strong>, item.control, item.kind, item.collected, <code key="h">{item.hash}</code>])} />
  </Panel>;
}

export function GovMetadataPage() {
  return <>
    <Panel span title="Business glossary" kicker="Canonical vocabulary">
      <DataTable aria="Glossary" head={['Term', 'Definition', 'Domain']}
        rows={govGlossary.map((entry) => [<strong key="t">{entry.term}</strong>, entry.definition, entry.domain])} />
    </Panel>
    <Panel span title="Taxonomy" kicker="Classification tree">
      <ul className="timeline">
        <li><strong>Documents</strong><span>Contract · Invoice · Policy · Report · Correspondence</span></li>
        <li><strong>Sensitivity</strong><span>Public · Internal · Confidential · PII-restricted</span></li>
        <li><strong>Jurisdiction</strong><span>EU · EEA · UK · Norway</span></li>
      </ul>
    </Panel>
  </>;
}

export function GovKpisPage() {
  return <Panel span title="Governance KPIs" kicker="Computed nightly by the governance worker">
    <DataTable aria="Governance KPIs" head={['KPI', 'Current', 'Target', 'Trend']}
      rows={govKpis.map((kpi) => [<strong key="k">{kpi.kpi}</strong>, kpi.value, kpi.target, <Badge key="t" tone={kpi.trend === 'declining' ? 'bad' : kpi.trend === 'improving' ? 'ok' : 'muted'}>{kpi.trend}</Badge>])} />
  </Panel>;
}

export function GovControlTestingPage() {
  return <Panel span title="Control testing" kicker="Scheduled CronJobs via ControlTestWorkflow" actions={<button className="btn" type="button">Run now</button>}>
    <DataTable aria="Control tests" head={['Test', 'Control', 'Last run', 'Result']}
      rows={govControlTests.map((test) => [<strong key="t">{test.test}</strong>, test.control, test.lastRun, <Badge key="r" tone={statusTone(test.result)}>{test.result}</Badge>])} />
    <p className="notice">TLS configuration probe failed on Sep 22 — exception EXC-031 is in approval to cover the gap.</p>
  </Panel>;
}

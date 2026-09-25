import { Link } from 'react-router-dom';
import { featureHighlights, pricingTiers, statusComponents } from '../mock';
import { Badge, DataTable, Panel, Stat, StatRow, statusTone, Field } from '../ui';

export function MarketingHome() {
  return <>
    <section className="mkt-hero">
      <p className="eyebrow">Veridex · Governed Document Intelligence</p>
      <h2 className="mkt-title">Every AI answer, backed by <em>evidence</em>.</h2>
      <p className="mkt-lede">Veridex turns sensitive documents into governed, searchable knowledge. Every extraction is verified, every decision is traced, and everything runs on infrastructure you control.</p>
      <p className="mkt-actions"><Link className="btn primary" to="/pricing">See pricing</Link><Link className="btn" to="/features">Explore features</Link></p>
    </section>
    <StatRow>
      <Stat label="Documents governed" value="77,369" hint="across demo tenants" />
      <Stat label="Fields verified" value="4.1 M" hint="with source citations" />
      <Stat label="Decisions traced" value="312 K" hint="full lineage retained" />
      <Stat label="Uptime" value="99.97%" hint="last 90 days" />
    </StatRow>
    <div className="grid-3">
      <Panel kicker="01" title="Verify"><p>Every extraction is checked against its source by a person or a policy before it is trusted.</p></Panel>
      <Panel kicker="02" title="Trace"><p>Every decision carries its full chain: what was read, what was asserted, who approved it, and when.</p></Panel>
      <Panel kicker="03" title="Control"><p>The whole pipeline runs on your infrastructure, under your retention and residency rules.</p></Panel>
    </div>
    <Panel title="The seven governance gates" kicker="Pipeline">
      <ol className="gate-list">
        {['Ingest — provenance attached at entry, before anything is read', 'Review — scope and authority confirmed for the workload', 'Extract — structured data pulled with citations', 'Validate — extractions checked against the source', 'Enrich — context added only under policy', 'Approve — a person signs off on material decisions', 'Deliver / Archive — results ship with a complete audit trail'].map((gate, index) => <li key={gate}><span className="gate-num">{String(index + 1).padStart(2, '0')}</span>{gate}</li>)}
      </ol>
    </Panel>
  </>;
}

export function MarketingFeatures() {
  return <div className="grid-2">{featureHighlights.map((feature) => <Panel key={feature.title} title={feature.title}><p>{feature.body}</p></Panel>)}</div>;
}

export function MarketingPricing() {
  return <>
    <div className="grid-3">{pricingTiers.map((tier) => <section key={tier.name} className={tier.featured ? 'panel price featured' : 'panel price'}>
      {tier.featured && <span className="ribbon">Most popular</span>}
      <h2>{tier.name}</h2>
      <p className="price-line"><strong>{tier.price}</strong><span>{tier.unit}</span></p>
      <p>{tier.blurb}</p>
      <ul className="check-list">{tier.points.map((point) => <li key={point}>{point}</li>)}</ul>
      <Link className={tier.featured ? 'btn primary' : 'btn'} to="/contact">{tier.cta}</Link>
    </section>)}</div>
    <Panel title="Every plan includes" span><p>Source citations on every extraction · full decision lineage · EU-region processing · export anytime · no training on your data.</p></Panel>
  </>;
}

export function MarketingSecurity() {
  return <>
    <StatRow>
      <Stat label="Deployment" value="Your cluster" hint="Kubernetes + MinIO" />
      <Stat label="Encryption" value="AES-256 / TLS 1.3" hint="at rest & in transit" />
      <Stat label="Audit retention" value="WORM" hint="append-only, 7 years" />
      <Stat label="Data residency" value="EU-pinned" hint="policy enforced" />
    </StatRow>
    <div className="grid-2">
      <Panel title="Custody first"><p>Documents never leave infrastructure you control. Object storage runs as MinIO inside your cluster with bucket-level retention policies and WORM locks on audit material.</p></Panel>
      <Panel title="Zero-trust access"><p>Each surface — workspace, review, tenant admin, platform admin, sharing — is an independently deployed bundle with its own security chain and failure modes.</p></Panel>
      <Panel title="Privacy engineering"><p>PII classification blocks enrichment by policy. DSAR export and erasure workflows are first-class, audited operations.</p></Panel>
      <Panel title="Assurance"><p>SOC 2 Type II program in flight, annual penetration testing, and a public status page tied to real telemetry.</p></Panel>
    </div>
  </>;
}

export function MarketingAbout() {
  return <>
    <Panel title="Why we exist" span>
      <p>Generic AI over sensitive documents fails in three ways: answers without lineage, decisions without oversight, and custody handed to someone else's cloud. Veridex was built to fix all three at once — verification, traceability, and control as architecture, not add-ons.</p>
    </Panel>
    <div className="grid-3">
      <Panel title="Founded"><p>2024, Oslo. Built by engineers from regulated industries who needed document AI an auditor would accept.</p></Panel>
      <Panel title="Team"><p>14 people across platform, applied ML, design, and compliance operations.</p></Panel>
      <Panel title="Principle"><p>If a decision matters, a person should be able to see exactly why it was made — and be able to overrule it.</p></Panel>
    </div>
  </>;
}

export function MarketingContact() {
  return <div className="grid-2">
    <Panel title="Talk to us" span={false}>
      <form className="form" onSubmit={(event) => event.preventDefault()}>
        <Field label="Work email" type="email" placeholder="you@company.com" />
        <Field label="Company" placeholder="Company AS" />
        <label className="field"><span>What are you trying to govern?</span><textarea rows={4} placeholder="Contracts, invoices, board materials…" /></label>
        <button className="btn primary" type="submit">Request a demo</button>
      </form>
    </Panel>
    <Panel title="Other ways">
      <ul className="plain-list">
        <li><strong>Sales</strong><span>Response within one business day</span></li>
        <li><strong>Support</strong><span>In-app once you have a workspace</span></li>
        <li><strong>Security reviews</strong><span>Send your questionnaire with the demo request</span></li>
      </ul>
    </Panel>
  </div>;
}

export function MarketingDocs() {
  const sections = [
    ['Getting started', ['Deployment topologies', 'First tenant setup', 'Inviting your team']],
    ['Governance', ['The seven gates', 'Confidence thresholds', 'Lineage exports']],
    ['Administration', ['Roles & permissions', 'Sharing policies', 'Storage & retention']],
    ['Reference', ['API overview', 'Event catalog', 'Glossary']],
  ] as const;
  return <div className="grid-2">{sections.map(([section, items]) => <Panel key={section} title={section}><ul className="plain-list">{items.map((item) => <li key={item}><strong>{item}</strong><span>Guide</span></li>)}</ul></Panel>)}</div>;
}

export function MarketingLegal() {
  return <>
    <Panel title="Terms of service" kicker="Updated 1 Sep 2026"><p>The standard terms governing evaluation and production use of Veridex, including acceptable use, service levels, and liability allocation for self-hosted deployments.</p></Panel>
    <Panel title="Privacy policy" kicker="Updated 1 Sep 2026"><p>What telemetry we collect (minimal), what we never collect (your documents), and how DSAR rights are honored end-to-end.</p></Panel>
    <Panel title="Data processing agreement" kicker="Template"><p>Pre-signed controller/processor terms aligned to GDPR Art. 28, with EU region pinning commitments.</p></Panel>
    <Panel title="Subprocessor list" kicker="Current"><p>Self-hosted deployments have zero subprocessors for document data. Managed control-plane metadata subprocessors are listed and versioned.</p></Panel>
  </>;
}

export function MarketingStatus() {
  return <>
    <div className="status-banner"><Badge tone="ok">All systems operational</Badge><span>Ingestion pipeline running slower than normal; no data loss. Investigating.</span></div>
    <Panel title="Components" span>
      <DataTable aria="Component status" head={['Component', 'State', '90-day uptime']} rows={statusComponents.map((component) => [<strong key="n">{component.name}</strong>, <Badge key="s" tone={statusTone(component.state)}>{component.state}</Badge>, component.uptime])} />
    </Panel>
    <Panel title="Past incidents" span>
      <ul className="timeline">
        <li><strong>Sep 12</strong><span>Elevated ingestion latency, 41 min — resolved, no data loss.</span></li>
        <li><strong>Aug 28</strong><span>Scheduled maintenance: control-plane upgrade — completed early.</span></li>
        <li><strong>Aug 03</strong><span>Share-link delivery delays, 18 min — resolved.</span></li>
      </ul>
    </Panel>
  </>;
}

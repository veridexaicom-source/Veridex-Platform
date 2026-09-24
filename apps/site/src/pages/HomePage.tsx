import { Link } from 'react-router-dom';
import { PageMeta } from '../components/PageMeta';
import { SiteHeader } from '../components/SiteHeader';
import { SiteFooter } from '../components/SiteFooter';

const gaps: ReadonlyArray<readonly [string, string]> = [
  ['No lineage', 'A fluent answer you cannot source is an answer you cannot use. Generic automation produces output, not evidence.'],
  ['No oversight', 'When every decision runs unattended, material mistakes compound quietly until an auditor finds them first.'],
  ['No custody', 'Uploading sensitive documents to someone else\'s cloud trades away retention, residency and access control.'],
];

const pillars: ReadonlyArray<readonly [string, string, string]> = [
  ['01', 'Verify', 'Every extraction is checked against its source by a person or a policy before it is trusted.'],
  ['02', 'Trace', 'Every decision carries its full chain: what was read, what was asserted, who approved it, and when.'],
  ['03', 'Control', 'The whole pipeline runs on your infrastructure, under your retention and residency rules.'],
];

const gates: ReadonlyArray<readonly [string, string]> = [
  ['01', 'Ingest — provenance attached at entry, before anything is read'],
  ['02', 'Review — scope and authority confirmed for the workload'],
  ['03', 'Extract — structured data pulled with citations'],
  ['04', 'Validate — extractions checked against the source'],
  ['05', 'Enrich — context added only under policy'],
  ['06', 'Approve — a person signs off on material decisions'],
  ['07', 'Deliver / Archive — results ship with a complete audit trail'],
];

const artifacts: readonly string[] = [
  'Source citation',
  'Reviewer identity',
  'Version history',
  'Applied policy',
  'Timestamp',
  'Lineage chain',
];

export function HomePage() {
  return (
    <div className="page-shell home">
      <PageMeta title="Veridex AI | Governed Document Intelligence" path="/" />
      <SiteHeader />
      <main>
        <section className="hp-hero">
          <div className="hp-hero-copy">
            <p className="hp-eyebrow">Veridex · Governed Document Intelligence</p>
            <h1 className="hp-title">Every AI answer, backed by <em>evidence</em>.</h1>
            <p className="hp-lede">
              Veridex turns sensitive documents into governed, searchable knowledge. Every extraction
              is verified, every decision is traced, and everything runs on infrastructure you control.
            </p>
            <p className="hp-actions">
              <Link className="hp-btn hp-btn-primary" to="/plans">See deployment plans</Link>
              <a className="hp-btn hp-btn-outline" href="#gates">How governance works</a>
            </p>
          </div>
          <aside className="hp-ledger" aria-label="Example decision ledger shown in reverse">
            <header className="hp-ledger-head">
              <span className="hp-ledger-dot" aria-hidden="true" />
              Decision ledger · Contract-042.pdf
            </header>
            <ol className="hp-ledger-rows">
              <li><span className="hp-ledger-gate">gate 07</span><span className="hp-ledger-act">deliver</span><span className="hp-ledger-meta">audit trail sealed</span></li>
              <li><span className="hp-ledger-gate">gate 06</span><span className="hp-ledger-act">approve</span><span className="hp-ledger-meta">R. Ahlmark · material</span></li>
              <li><span className="hp-ledger-gate">gate 04</span><span className="hp-ledger-act">validate</span><span className="hp-ledger-meta">26 extractions · 0 drift</span></li>
              <li><span className="hp-ledger-gate">gate 03</span><span className="hp-ledger-act">extract</span><span className="hp-ledger-meta">Contract-042.pdf v3</span></li>
              <li><span className="hp-ledger-gate">gate 02</span><span className="hp-ledger-act">review</span><span className="hp-ledger-meta">scope confirmed</span></li>
              <li><span className="hp-ledger-gate">gate 01</span><span className="hp-ledger-act">ingest</span><span className="hp-ledger-meta">provenance attached</span></li>
            </ol>
          </aside>
        </section>

        <section className="hp-strip" aria-label="Target audiences">
          <span className="hp-strip-label">For teams who answer to auditors</span>
          <span>Legal</span><i aria-hidden="true" /><span>Healthcare</span><i aria-hidden="true" /><span>Finance</span><i aria-hidden="true" /><span>Insurance</span><i aria-hidden="true" /><span>Government</span>
        </section>

        <section className="hp-section">
          <div className="hp-split">
            <div>
              <p className="hp-kicker">01 · The problem</p>
              <h2 className="hp-h2">Automation that can't show its work is a liability.</h2>
            </div>
            <p className="hp-side">
              Regulated organizations don't get to be right most of the time. When an answer decides
              a contract, a claim or a filing, you need to show where it came from — months later,
              under pressure.
            </p>
          </div>
          <div className="hp-gaps">
            {gaps.map(([title, description]) => (
              <article key={title} className="hp-gap">
                <h3>{title}</h3>
                <p>{description}</p>
              </article>
            ))}
          </div>
        </section>

        <section className="hp-section hp-pillars">
          <p className="hp-kicker">02 · The Veridex answer</p>
          {pillars.map(([number, title, description]) => (
            <div key={number} className="hp-pillar">
              <span className="hp-pillar-num">{number}</span>
              <h3>{title}</h3>
              <p>{description}</p>
            </div>
          ))}
        </section>

        <section className="hp-gates" id="gates">
          <p className="hp-kicker hp-kicker-dark">03 · The Seven Gates™</p>
          <h2 className="hp-h2">Automation earns its way forward.</h2>
          <p className="hp-gates-lede">
            Routine work moves quickly. Material decisions receive human oversight. Nothing is
            trusted until it has cleared the gate that governs it.
          </p>
          <ol className="hp-gate-rows">
            {gates.map(([number, description]) => (
              <li key={number} className="hp-gate-row">
                <span className="hp-gate-num">{number}</span>
                <span className="hp-gate-desc">{description}</span>
              </li>
            ))}
          </ol>
          <figure className="hp-gates-figure">
            <img
              src="/seven-gates.png"
              alt="Seven Gates workflow diagram: ingest, review, extract, validate, enrich, approve, and deliver or archive"
            />
            <figcaption>Each gate records what happened, who approved it, and which evidence was used.</figcaption>
          </figure>
          <p className="hp-note">
            Product transparency: this is the target governance framework. Availability varies by
            build phase and deployment scope.
          </p>
        </section>

        <section className="hp-section hp-evidence">
          <div className="hp-split">
            <div>
              <p className="hp-kicker">04 · What's recorded</p>
              <h2 className="hp-h2">One decision. Seven artifacts.</h2>
            </div>
            <p className="hp-side">
              When you need to defend a decision, you don't reconstruct it from memory. You open the
              record — every artifact already there, in order.
            </p>
          </div>
          <ul className="hp-artifacts">
            {artifacts.map((artifact) => <li key={artifact}>{artifact}</li>)}
          </ul>
        </section>

        <section className="hp-section hp-deploy">
          <div className="hp-split">
            <div>
              <p className="hp-kicker">05 · Deployment</p>
              <h2 className="hp-h2">Your infrastructure. Your rules.</h2>
            </div>
            <p className="hp-side">
              Self-hosted is the core model. Documents never leave your cluster; deployment is
              reproducible GitOps, not bespoke installers.
            </p>
          </div>
          <ul className="hp-deploy-list">
            <li><b>Tenant-aware boundaries</b> — every workload isolated by tenant and purpose</li>
            <li><b>Human review for material decisions</b> — oversight where it matters, speed elsewhere</li>
            <li><b>Versioned evidence and history</b> — nothing is overwritten, everything is dated</li>
            <li><b>Reproducible GitOps deployment</b> — the cluster is rebuilt from Git, not hope</li>
          </ul>
        </section>

        <section className="hp-final">
          <p className="hp-kicker hp-kicker-dark">Every decision deserves evidence</p>
          <h2 className="hp-final-h2">Put your documents under governance.</h2>
          <p className="hp-final-actions">
            <a className="hp-btn hp-btn-light" href="mailto:gesseldaniel@yahoo.com?subject=Veridex%20platform%20inquiry">Start a conversation</a>
            <Link className="hp-btn hp-btn-ghost" to="/plans">Compare deployment plans</Link>
          </p>
        </section>
      </main>
      <SiteFooter />
    </div>
  );
}

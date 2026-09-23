import { Link } from 'react-router-dom';
import { PageMeta } from '../components/PageMeta';
import { SiteHeader } from '../components/SiteHeader';
import { SiteFooter } from '../components/SiteFooter';

const cards: ReadonlyArray<readonly [string, string]> = [
  ['Traceable by design', 'Preserve provenance, versions and review history for every document and decision.'],
  ['Intelligence with oversight', 'Route risk and uncertainty to the right reviewer before automation proceeds.'],
  ['Answers with evidence', 'Ground every answer in authorized, cited sources your auditors can inspect.'],
  ['Control where data lives', 'Deploy on infrastructure you control, under your retention and residency rules.'],
];

const gates: readonly string[] = [
  'Ingest',
  'Review',
  'Extract',
  'Validate',
  'Enrich',
  'Approve',
  'Deliver / Archive',
];

export function HomePage() {
  return (
    <div className="page-shell home">
      <PageMeta title="Veridex AI | Governed Document Intelligence" path="/" />
      <SiteHeader />
      <main>
        <section className="hero">
          <div className="hero-copy">
            <p className="eyebrow">Governed Document Intelligence</p>
            <h1>AI decisions your organization can <span className="hl">defend</span>.</h1>
            <p className="lead">
              Turn sensitive documents into trusted, searchable knowledge through governed AI, human
              verification and complete decision lineage.
            </p>
            <p className="actions">
              <Link className="button" to="/plans">Explore deployment options</Link>
              <a className="button outline" href="#gates">See the Seven Gates</a>
            </p>
            <ul className="promises">
              <li>Verify every extraction</li>
              <li>Trace every decision</li>
              <li>Control your deployment</li>
            </ul>
          </div>
          <aside className="evidence" aria-label="Example decision evidence record">
            <header>
              <span className="evidence-title">Decision evidence</span> <b>● Verified</b>
            </header>
            <div className="paper">
              <span className="paper-chip">Contract-042.pdf</span>
            </div>
            <dl>
              <div><dt>Source evidence</dt><dd>Cited</dd></div>
              <div><dt>Reviewer decision</dt><dd>Approved</dd></div>
              <div><dt>Version history</dt><dd>Retained</dd></div>
              <div className="path-row"><dt>Verification path</dt><dd>Gates 1 → 4 → 6 → 7</dd></div>
            </dl>
          </aside>
        </section>

        <section className="audience" aria-label="Target audiences">
          <span className="audience-label">Built for regulated teams</span>
          <span>Legal</span><span>Healthcare</span><span>Finance</span><span>Insurance</span><span>Government</span>
        </section>

        <section className="section">
          <div className="split">
            <div>
              <p className="eyebrow">Trust is a system property</p>
              <h2>Move faster without surrendering accountability.</h2>
            </div>
            <p>
              Generic automation stops at an answer. Veridex preserves the evidence and controls
              behind it, so speed never costs you defensibility.
            </p>
          </div>
          <div className="cards">
            {cards.map(([title, description], i) => (
              <article key={title}>
                <em>0{i + 1}</em>
                <h3>{title}</h3>
                <p>{description}</p>
              </article>
            ))}
          </div>
        </section>

        <section className="gates" id="gates">
          <p className="eyebrow">The Seven Gates™</p>
          <h2>Automation earns its way forward.</h2>
          <p>Routine work moves quickly. Material decisions receive human oversight.</p>
          <ol aria-label="The seven governance gates">
            {gates.map((name, i) => (
              <li key={name}>
                <b>{String(i + 1).padStart(2, '0')}</b>
                <span>{name}</span>
              </li>
            ))}
          </ol>
          <figure className="gates-visual">
            <img
              src="/seven-gates.png"
              alt="Seven Gates workflow diagram: ingest, review, extract, validate, enrich, approve, and deliver or archive"
            />
            <figcaption>
              Each gate records what happened, who approved it, and which evidence was used.
            </figcaption>
          </figure>
          <p className="status">
            <b>Product transparency:</b> This is the target governance framework. Availability varies
            by build phase and deployment scope.
          </p>
        </section>

        <section className="section architecture">
          <div>
            <p className="eyebrow">Customer-controlled by default</p>
            <h2>Your documents stay on infrastructure you control.</h2>
            <p>Self-hosted deployment is the core model for regulated organizations.</p>
            <ul>
              <li>Tenant-aware boundaries</li>
              <li>Human review for material decisions</li>
              <li>Versioned evidence and history</li>
              <li>Reproducible GitOps deployment</li>
            </ul>
          </div>
          <div className="stack" aria-label="Platform layers">
            <small>Your environment</small>
            <p>Experience <b>Search · Review</b></p>
            <p>Intelligence <b>Extract · Retrieve</b></p>
            <p>Governance <b>Evidence · Audit</b></p>
            <strong>◆ Your infrastructure &amp; data</strong>
          </div>
        </section>

        <section className="cta">
          <p className="eyebrow">Every decision deserves evidence</p>
          <h2>Make document intelligence accountable.</h2>
          <a className="button light" href="mailto:gesseldaniel@yahoo.com?subject=Veridex%20platform%20inquiry">
            Start a conversation
          </a>
        </section>
      </main>
      <SiteFooter />
    </div>
  );
}

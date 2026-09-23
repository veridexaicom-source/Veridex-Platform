import { Link } from 'react-router-dom';
import { PageMeta } from '../components/PageMeta';
import { SiteHeader } from '../components/SiteHeader';
import { SiteFooter } from '../components/SiteFooter';

const contact = 'mailto:gesseldaniel@yahoo.com';

const tiers: ReadonlyArray<{ name: string; summary: string; features: readonly string[] }> = [
  {
    name: 'Starter',
    summary: 'A defensible first workflow for one team.',
    features: ['Core deployment', 'Initial workflow', 'Audit trail', 'Onboarding'],
  },
  {
    name: 'Professional',
    summary: 'Scale across teams with integrations and insight.',
    features: ['SSO', 'Analytics', 'Model registry', 'Integration support'],
  },
  {
    name: 'Enterprise',
    summary: 'Organization-wide governance and dedicated support.',
    features: ['Custom integrations', 'SLA', 'Training', 'Compliance consulting'],
  },
];

const hostedTiers: ReadonlyArray<{ name: string; features: readonly string[] }> = [
  { name: 'Micro', features: ['Up to 3 users', '500 documents/month target', 'Core verification', 'Email support'] },
  { name: 'Growth', features: ['Up to 10 users', '2,500 documents/month target', 'Analytics', 'Migration path to self-hosted'] },
];

const faqs: ReadonlyArray<readonly [string, string]> = [
  ['Is every Seven Gates capability live?', 'No. Proposals separate proven, in-progress and planned capabilities, with dates and exit criteria for each.'],
  ['Who holds our documents?', 'You do in the self-hosted model. Managed custody applies only to the micro-business offering.'],
  ['How is pricing determined?', 'By document volume, workflow risk, integration surface and availability requirements — never by an arbitrary seat count. Every proposal lists its assumptions explicitly.'],
  ['What does a deployment require?', 'A Kubernetes-capable environment (or a managed equivalent) and an identity provider for SSO. We provide the GitOps deployment pattern and support through cutover.'],
  ['Can we migrate from hosted to self-hosted?', 'Yes. The Micro Business SaaS tiers include a documented migration path so early customers are never locked into managed custody.'],
];

export function PlansPage() {
  return (
    <div className="page-shell">
      <PageMeta title="Plans | Veridex AI" path="/plans" />
      <SiteHeader />
      <main className="plans">
        <section className="plans-hero">
          <p className="eyebrow">Deployment &amp; plans</p>
          <h1>Choose control first. Then choose scale.</h1>
          <p className="lead">
            Self-hosted by default. Every engagement is sized around document volume, risk,
            integration and availability—not an arbitrary seat count.
          </p>
          <p className="disclosure">
            <b>Transparent by design.</b> Commercial pricing is being validated. Request a scoped
            proposal with explicit assumptions.
          </p>
        </section>

        <section className="section">
          <div className="split">
            <div>
              <p className="eyebrow">Primary offering</p>
              <h2>Self-hosted platform</h2>
            </div>
            <p>
              You retain infrastructure control and document custody. Veridex supplies the platform,
              deployment pattern and support.
            </p>
          </div>
          <div className="plan-grid">
            {tiers.map((tier, i) => (
              <article key={tier.name} className={i === 1 ? 'plan featured' : 'plan'}>
                {i === 1 && <em>Recommended</em>}
                <h3>{tier.name}</h3>
                <p>{tier.summary}</p>
                <strong>Custom proposal</strong>
                <a className="button" href={`${contact}?subject=${encodeURIComponent(`Veridex ${tier.name} plan`)}`}>
                  Discuss this plan
                </a>
                <ul className="plan-features">
                  {tier.features.map((feature) => <li key={feature}>{feature}</li>)}
                </ul>
              </article>
            ))}
          </div>
        </section>

        <section className="hosted">
          <div>
            <p className="eyebrow">Narrow hosted exception</p>
            <h2>Micro Business SaaS</h2>
            <p>
              Early access for businesses without infrastructure to self-host. Not intended for
              regulated mid-market or enterprise deployments.
            </p>
          </div>
          <div className="hosted-grid">
            {hostedTiers.map((tier) => (
              <article key={tier.name}>
                <h3>{tier.name}</h3>
                <ul className="plan-features">
                  {tier.features.map((feature) => <li key={feature}>{feature}</li>)}
                </ul>
              </article>
            ))}
          </div>
        </section>

        <section className="faq section">
          <div>
            <p className="eyebrow">Evidence before claims</p>
            <h2>Clear answers, before commitment.</h2>
          </div>
          <div>
            {faqs.map(([question, answer], i) => (
              <details key={question} open={i === 0}>
                <summary>{question}</summary>
                <p>{answer}</p>
              </details>
            ))}
          </div>
        </section>

        <section className="cta">
          <h2>Scope a defensible first workflow.</h2>
          <p className="actions">
            <a className="button light" href={`${contact}?subject=${encodeURIComponent('Veridex proposal request')}`}>
              Request a proposal
            </a>
            <Link className="button outline" to="/">Return home</Link>
          </p>
        </section>
      </main>
      <SiteFooter />
    </div>
  );
}

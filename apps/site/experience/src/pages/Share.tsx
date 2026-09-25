import { Link, useParams } from 'react-router-dom';
import { Badge } from '../ui';

function ShareFrame({ children }: { children: React.ReactNode }) {
  return <div className="share-wrap">{children}</div>;
}

export function ShareLandingPage() {
  const { token = 'sample-link' } = useParams();
  return <ShareFrame><section className="panel share-card">
    <span className="eyebrow">Veridex secure sharing</span>
    <h2>You've received a document</h2>
    <p className="auth-sub">This link is token-scoped, watermarked, and expires in 58 hours.</p>
    <ul className="plain-list">
      <li><strong>From</strong><span>Amara Osei · Acme Demo Corp</span></li>
      <li><strong>Document</strong><span>Master Services Agreement — Northwind</span></li>
      <li><strong>Access</strong><span><Badge tone="info">View only</Badge> <Badge tone="warn">Expires in 58h</Badge></span></li>
      <li><strong>Audit</strong><span>Your access is logged with timestamp and IP</span></li>
    </ul>
    <div className="btn-col">
      <Link className="btn primary" to={`/share/${token}/document`}>Open document</Link>
      <Link className="btn" to={`/share/${token}/sign`}>Go to signature request</Link>
    </div>
  </section></ShareFrame>;
}

export function ShareDocumentPage() {
  const { token = 'sample-link' } = useParams();
  return <ShareFrame><section className="panel share-wide">
    <header className="panel-head"><div><span className="eyebrow">Secure document</span><h2>Master Services Agreement — Northwind</h2></div><Badge tone="info">View only</Badge></header>
    <div className="doc-viewer watermarked">
      <div className="doc-page">
        <p className="doc-line"><strong>§12.2 Termination for convenience.</strong> Either party may terminate this Agreement for convenience upon ninety (90) days prior written notice to the other party.</p>
        <p className="doc-line"><strong>§12.4 Termination for cause.</strong> Either party may terminate if the other materially breaches and fails to cure within thirty (30) days of written notice.</p>
        <p className="doc-line muted">… page 29 of 38 · rendered server-side from the verified source</p>
      </div>
      <span className="wm" aria-hidden="true">legal@northwind.example · expires in 58h</span>
    </div>
    <div className="btn-row">
      <Link className="btn primary" to={`/share/${token}/sign`}>Proceed to signature</Link>
      <span className="muted">Downloads disabled by the sender's policy.</span>
    </div>
  </section></ShareFrame>;
}

export function ShareSignPage() {
  const { token = 'sample-link' } = useParams();
  return <ShareFrame><section className="panel share-card">
    <span className="eyebrow">E-signature request</span>
    <h2>Sign the agreement</h2>
    <p className="auth-sub">Your signature is bound to this token link, timestamped, and appended to the document's decision lineage.</p>
    <form className="form" onSubmit={(event) => event.preventDefault()}>
      <label className="field"><span>Full legal name</span><input defaultValue="J. Hartmann" /></label>
      <label className="field"><span>Title</span><input defaultValue="General Counsel, Northwind Traders" /></label>
      <div className="sig-pad" aria-label="Signature pad (prototype)"><span>Sign here</span></div>
      <label className="consent"><input type="checkbox" /> I agree to sign electronically and understand this action is recorded.</label>
      <button className="btn primary" type="submit">Sign document</button>
      <Link className="btn" to={`/share/${token}/document`}>Review document again</Link>
    </form>
  </section></ShareFrame>;
}

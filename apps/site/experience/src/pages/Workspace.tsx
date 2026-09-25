import { useState } from 'react';
import { Link } from 'react-router-dom';
import { auditEvents, chatTranscript, documents, invoices, workflows, type MockDocument } from '../mock';
import { Badge, confidenceTone, DataTable, Meter, Panel, Stat, StatRow, statusTone, Field, Toggle } from '../ui';

function DocTable({ docs, aria }: { docs: readonly MockDocument[]; aria: string }) {
  return <Panel span><DataTable aria={aria} head={['Document', 'Status', 'Confidence', 'Folder', 'Updated', '']}
    rows={docs.map((doc) => [
      <span key="n" className="doc-cell"><span className={`file-ic ic-${doc.kind.toLowerCase()}`} aria-hidden="true">{doc.kind}</span><Link to={`/app/documents/${doc.id}`}>{doc.name}</Link></span>,
      <Badge key="s" tone={statusTone(doc.status)}>{doc.status}</Badge>,
      doc.confidence ? <Badge key="c" tone={confidenceTone(doc.confidence)}>{doc.confidence}%</Badge> : <span key="c" className="muted">—</span>,
      doc.folder,
      doc.updated,
      <Link key="o" className="btn tiny" to={`/app/documents/${doc.id}`}>Open</Link>,
    ])} /></Panel>;
}

export function DocumentsPage() {
  return <>
    <StatRow>
      <Stat label="Total documents" value="1,284" hint="+36 this week" />
      <Stat label="Verified" value="1,102" hint="86% of corpus" />
      <Stat label="In review" value="24" hint="6 assigned to you" />
      <Stat label="Storage used" value="412 GB" hint="of 500 GB" />
    </StatRow>
    <DocTable docs={documents.filter((doc) => !doc.trashed)} aria="All documents" />
  </>;
}

export function DocumentDetailPage({ id }: { id: string }) {
  const doc = documents.find((item) => item.id === id) ?? documents[0];
  const fields = [
    ['Parties', 'Acme Demo Corp; Northwind Traders', '99%', 'Page 1, preamble'],
    ['Effective date', '1 October 2026', '98%', 'Page 2, §1.1'],
    ['Term', '36 months, auto-renewing', '97%', 'Page 14, §9.1'],
    ['Termination notice', '90 days (convenience); 30-day cure (cause)', '96%', 'Page 29, §12.2–12.4'],
    ['Governing law', 'Norway', '99%', 'Page 31, §15.3'],
    ['Liability cap', '12 months of fees', '88%', 'Page 27, §11.2'],
  ] as const;
  return <>
    <div className="doc-layout">
      <aside className="doc-meta panel">
        <span className={`file-ic big ic-${doc.kind.toLowerCase()}`} aria-hidden="true">{doc.kind}</span>
        <h2>{doc.name}</h2>
        <ul className="plain-list">
          <li><strong>Status</strong><Badge tone={statusTone(doc.status)}>{doc.status}</Badge></li>
          <li><strong>Confidence</strong><Badge tone={confidenceTone(doc.confidence)}>{doc.confidence}%</Badge></li>
          <li><strong>Size</strong><span>{doc.size} · {doc.pages} pages</span></li>
          <li><strong>Folder</strong><span>{doc.folder}</span></li>
          <li><strong>Owner</strong><span>{doc.owner}</span></li>
          <li><strong>Updated</strong><span>{doc.updated}</span></li>
        </ul>
        <div className="btn-col">
          <Link className="btn primary" to="/app/chat">Ask about this document</Link>
          <Link className="btn" to="/share/sample-link">Create secure link</Link>
          <Link className="btn" to="/review">Submit for review</Link>
        </div>
      </aside>
      <div className="doc-main">
        <Panel title="Extracted fields" kicker="Verified against source" actions={<Badge tone="ok">6 of 212 shown</Badge>}>
          <DataTable aria="Extracted fields" head={['Field', 'Value', 'Confidence', 'Citation']}
            rows={fields.map(([field, value, confidence, cite]) => [<strong key="f">{field}</strong>, value, confidence, <code key="c">{cite}</code>])} />
        </Panel>
        <Panel title="Decision lineage" kicker="Audit trail">
          <ul className="timeline">
            <li><strong>Ingest</strong><span>Uploaded by {doc.owner} · SHA-256 pinned · provenance attached</span></li>
            <li><strong>Extract</strong><span>212 fields extracted · 100% cite a source span</span></li>
            <li><strong>Validate</strong><span>Policy threshold 85% · 194 auto-verified, 18 flagged</span></li>
            <li><strong>Approve</strong><span>Priya Nair approved remaining fields · 14:02 today</span></li>
            <li><strong>Deliver</strong><span>Published to tenant search index · lineage version 7</span></li>
          </ul>
        </Panel>
      </div>
    </div>
  </>;
}

export function UploadPage() {
  const [files, setFiles] = useState<string[]>([]);
  return <>
    <Panel title="Upload documents" kicker="Gate 1 · Ingest" span>
      <label className="dropzone" onDragOver={(event) => event.preventDefault()} onDrop={(event) => { event.preventDefault(); setFiles(Array.from(event.dataTransfer.files).map((file) => file.name)); }}>
        <input type="file" multiple onChange={(event) => setFiles(Array.from(event.target.files ?? []).map((file) => file.name))} />
        <strong>Drop files here or choose files</strong>
        <span>PDF, DOCX, XLSX, images up to 100 MB. Provenance is pinned at ingest.</span>
      </label>
    </Panel>
    {files.length > 0 && <Panel title="Ingesting" kicker={`${files.length} file(s)`} span>
      {files.map((name) => <div className="ingest-row" key={name}><span className="file-ic ic-pdf" aria-hidden="true">FILE</span><strong>{name}</strong><Badge tone="warn">Provenance pinned</Badge><Meter value={64} label="Uploading" /></div>)}
    </Panel>}
    <Panel title="What happens next" span><p>Each file receives a content hash and provenance record before it is read. Extraction runs under your tenant policy; anything below the confidence threshold routes to human review.</p></Panel>
  </>;
}

export function RecentPage() {
  return <DocTable docs={[...documents].filter((doc) => !doc.trashed).slice(0, 6)} aria="Recent documents" />;
}

export function FavoritesPage() {
  return <DocTable docs={documents.filter((doc) => doc.favorite)} aria="Favorite documents" />;
}

export function SharedPage() {
  return <>
    <DocTable docs={documents.filter((doc) => doc.shared)} aria="Shared documents" />
    <Panel title="Active external links" span>
      <DataTable aria="Active share links" head={['Document', 'Recipient', 'Expires', 'Scope']}
        rows={[
          [<Link key="a" to="/app/documents/doc-1042">Master Services Agreement — Northwind</Link>, 'legal@northwind.example', '58 hours', <Badge key="s" tone="info">View only</Badge>],
          [<Link key="b" to="/app/documents/doc-1039">Vendor DPA — Cloudhaven Ltd</Link>, 'dpo@cloudhaven.example', '12 hours', <Badge key="s2" tone="info">View + sign</Badge>],
        ]} />
    </Panel>
  </>;
}

export function TrashPage() {
  return <>
    <div className="notice">Items in trash are permanently removed after 30 days under the tenant retention policy.</div>
    <DocTable docs={documents.filter((doc) => doc.trashed)} aria="Trashed documents" />
  </>;
}

export function SearchPage() {
  const [query, setQuery] = useState('termination notice');
  const results = query.trim() ? documents.filter((doc) => !doc.trashed).slice(0, 4) : [];
  return <>
    <form className="search-bar" onSubmit={(event) => event.preventDefault()} role="search">
      <input aria-label="Search documents" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search 1,284 verified documents…" />
      <button className="btn primary" type="submit">Search</button>
    </form>
    {results.length > 0 && <Panel span kicker="Hybrid search" title={`${results.length} results, all with citations`}>
      <div className="result-list">{results.map((doc) => <Link className="result" key={doc.id} to={`/app/documents/${doc.id}`}>
        <strong>{doc.name}</strong>
        <p>“…either party may terminate for convenience with <mark>ninety (90) days written notice</mark>…”</p>
        <span className="muted">{doc.folder} · page 29 · confidence {doc.confidence}%</span>
      </Link>)}</div>
    </Panel>}
  </>;
}

export function ChatPage() {
  const [messages, setMessages] = useState(chatTranscript);
  const [draft, setDraft] = useState('');
  const send = () => {
    if (!draft.trim()) return;
    setMessages([...messages, { role: 'user', text: draft }, { role: 'assistant', text: 'I checked the verified corpus. The governing-law clause in the Northwind MSA designates Norway (§15.3, page 31, confidence 99%). No conflicting clause was found in related documents.', citations: ['MSA §15.3 — page 31'] }]);
    setDraft('');
  };
  return <div className="chat panel">
    <header className="panel-head"><div><span className="eyebrow">Grounded chat</span><h2>Ask the verified corpus</h2></div><Badge tone="ok">Citations enforced</Badge></header>
    <div className="chat-log">{messages.map((message, index) => <div key={index} className={`chat-msg ${message.role}`}>
      <p>{message.text}</p>
      {message.citations && <div className="citations">{message.citations.map((cite) => <Link key={cite} to="/app/documents/doc-1042">{cite}</Link>)}</div>}
    </div>)}</div>
    <form className="chat-input" onSubmit={(event) => { event.preventDefault(); send(); }}>
      <input aria-label="Ask a question" value={draft} onChange={(event) => setDraft(event.target.value)} placeholder="Ask about contracts, invoices, board packs…" />
      <button className="btn primary" type="submit">Send</button>
    </form>
  </div>;
}

export function WorkflowsPage() {
  return <>
    <StatRow>
      <Stat label="Active workflows" value="3" hint="1 paused" />
      <Stat label="Runs this month" value="551" hint="98.2% succeeded" />
      <Stat label="Median cycle time" value="6m 12s" hint="ingest → verified" />
    </StatRow>
    <Panel span title="Workflows">
      <DataTable aria="Workflows" head={['Workflow', 'Trigger', 'Steps', 'Runs (30d)', 'State']}
        rows={workflows.map((wf) => [<strong key="n">{wf.name}</strong>, wf.trigger, String(wf.steps), String(wf.runs), <Badge key="s" tone={statusTone(wf.state)}>{wf.state}</Badge>])} />
    </Panel>
    <Panel span title="Pipeline anatomy" kicker="Contract review">
      <ol className="gate-list">
        {['Ingest — hash + provenance', 'Scope check — authority confirmed', 'Extract — clause library v4', 'Validate — threshold 85%', 'Enrich — counterparty registry', 'Approve — legal reviewer sign-off', 'Deliver — archive + share with lineage'].map((step, index) => <li key={step}><span className="gate-num">{String(index + 1).padStart(2, '0')}</span>{step}</li>)}
      </ol>
    </Panel>
  </>;
}

export function ProfilePage() {
  return <div className="grid-2">
    <Panel title="Profile">
      <form className="form" onSubmit={(event) => event.preventDefault()}>
        <Field label="Full name" value="Amara Osei" />
        <Field label="Email" type="email" value="amara@acme-demo.io" />
        <Field label="Title" value="Head of Legal Operations" />
        <button className="btn primary" type="submit">Save changes</button>
      </form>
    </Panel>
    <Panel title="Security">
      <Toggle label="Authenticator app (TOTP)" hint="Required for reviewers and admins" on />
      <Toggle label="Passkey sign-in" hint="1 passkey registered" on />
      <Toggle label="Email notifications" hint="Review assignments and decisions" on />
      <ul className="plain-list" style={{ marginTop: '1rem' }}>
        <li><strong>This device</strong><span>Windows · Oslo · current session</span></li>
        <li><strong>MacBook Air</strong><span>macOS · last active 2 days ago</span></li>
      </ul>
    </Panel>
  </div>;
}

export function BillingPage() {
  return <>
    <StatRow>
      <Stat label="Plan" value="Business" hint="€1,900 / month" />
      <Stat label="Seats" value="7 of 50" hint="1 invitation pending" />
      <Stat label="Storage" value="412 of 500 GB" hint="82% used" />
    </StatRow>
    <div className="grid-2">
      <Panel title="Usage this cycle">
        <Meter value={82} label="Storage" />
        <Meter value={14} label="Seats" />
        <Meter value={61} label="AI extraction credits" />
      </Panel>
      <Panel title="Invoices">
        <DataTable aria="Invoices" head={['Invoice', 'Period', 'Amount', 'State']} rows={invoices.map((inv) => [inv.id, inv.period, inv.amount, <Badge key="s" tone={statusTone(inv.state)}>{inv.state}</Badge>])} />
      </Panel>
    </div>
  </>;
}

export function AuditMiniPanel() {
  return <Panel title="Recent activity" kicker="Tenant audit" span>
    <DataTable aria="Recent audit events" head={['Time', 'Actor', 'Action', 'Target', 'Result']}
      rows={auditEvents.slice(0, 5).map((event) => [event.time, event.actor, event.action, event.target, <Badge key="r" tone={statusTone(event.result)}>{event.result}</Badge>])} />
  </Panel>;
}

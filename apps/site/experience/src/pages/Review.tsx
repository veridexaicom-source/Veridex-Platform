import { Link } from 'react-router-dom';
import { flaggedFields, pipelineGates, reviewQueue } from '../mock';
import { Badge, confidenceTone, DataTable, Meter, Panel, Stat, StatRow, statusTone } from '../ui';

export function ReviewQueuePage() {
  return <>
    <StatRow>
      <Stat label="Open items" value="6" hint="2 high risk" />
      <Stat label="Assigned to you" value="2" hint="1 overdue" />
      <Stat label="Median decision time" value="3m 48s" hint="this week" />
      <Stat label="Auto-approved by policy" value="91%" hint="below review load" />
    </StatRow>
    <Panel span title="Queue" kicker="Risk-ordered">
      <DataTable aria="Review queue" head={['Item', 'Document', 'Gate', 'Risk', 'Confidence', 'Assignee', 'Due', '']}
        rows={reviewQueue.map((item) => [
          <strong key="i">{item.id}</strong>,
          item.doc,
          item.gate,
          <Badge key="r" tone={item.risk === 'High' ? 'bad' : item.risk === 'Medium' ? 'warn' : 'ok'}>{item.risk}</Badge>,
          <Badge key="c" tone={confidenceTone(item.confidence)}>{item.confidence}%</Badge>,
          item.assignee,
          <span key="d" className={item.due === 'Overdue' ? 'overdue' : undefined}>{item.due}</span>,
          <Link key="o" className="btn tiny" to={`/review/${item.id}`}>Open</Link>,
        ])} />
    </Panel>
  </>;
}

export function GateRouterPage({ gateId }: { gateId: string }) {
  return <>
    <Panel span title={`Pipeline for gate ${gateId}`} kicker="Q3 Board Pack — Consolidated">
      <ol className="pipeline">{pipelineGates.map((gate) => <li key={gate.n} className={gate.state}>
        <span className="gate-num">{String(gate.n).padStart(2, '0')}</span>
        <strong>{gate.name}</strong>
        <span>{gate.note}</span>
        <Badge tone={gate.state === 'done' ? 'ok' : gate.state === 'current' ? 'warn' : 'muted'}>{gate.state === 'done' ? 'Complete' : gate.state === 'current' ? 'Awaiting decision' : 'Upcoming'}</Badge>
      </li>)}</ol>
    </Panel>
    <Panel span title="Why this is waiting on a person">
      <p>18 of 212 extracted fields fell below the tenant confidence threshold of 85%. Policy <strong>High-value invoice approval</strong> requires human sign-off before enrichment can proceed.</p>
      <p><Link className="btn primary" to={`/review/gates/${gateId}/decision`}>Make the gate decision</Link></p>
    </Panel>
  </>;
}

export function GateDecisionPage({ gateId }: { gateId: string }) {
  return <>
    <div className="grid-2">
      <Panel title="Flagged fields" kicker="3 need a decision" span>
        <DataTable aria="Flagged extractions" head={['Field', 'Extracted value', 'Source', 'Confidence']}
          rows={flaggedFields.map((field) => [<strong key="f">{field.field}</strong>, <code key="v">{field.extracted}</code>, field.source, <Badge key="c" tone={confidenceTone(field.confidence)}>{field.confidence}%</Badge>])} />
      </Panel>
      <Panel title="Decision">
        <form className="form" onSubmit={(event) => event.preventDefault()}>
          <label className="field"><span>Decision</span><select defaultValue="approve-corrected"><option value="approve-corrected">Approve with corrections</option><option value="approve">Approve as extracted</option><option value="reject">Reject — re-extract</option><option value="escalate">Escalate to tenant admin</option></select></label>
          <label className="field"><span>Rationale (recorded in lineage)</span><textarea rows={3} defaultValue="IBAN confirmed against vendor master record; payment terms corrected to Net 45 per §7.2." /></label>
          <button className="btn primary" type="submit">Submit decision</button>
        </form>
      </Panel>
      <Panel title="Evidence in scope">
        <ul className="plain-list">
          <li><strong>Source document</strong><span><Link to="/app/documents/doc-1034">Supplier Invoice Batch 88</Link></span></li>
          <li><strong>Applied policy</strong><span>High-value invoice approval</span></li>
          <li><strong>Gate</strong><span>{gateId} · Gate 4 · Validate</span></li>
          <li><strong>Your authority</strong><span>Reviewer role · recorded on submit</span></li>
        </ul>
      </Panel>
    </div>
  </>;
}

export function ReviewWorkspacePage({ reviewId }: { reviewId: string }) {
  const item = reviewQueue.find((entry) => entry.id === reviewId) ?? reviewQueue[0];
  return <>
    <StatRow>
      <Stat label="Review item" value={item.id} hint={item.gate} />
      <Stat label="Risk" value={item.risk} hint={`${item.confidence}% confidence`} />
      <Stat label="Due" value={item.due} hint={`Assigned to ${item.assignee}`} />
    </StatRow>
    <div className="review-split">
      <Panel title="Source" kicker={item.doc}>
        <div className="doc-viewer"><div className="doc-page"><p className="doc-line">…(14) SUBTOTAL ……………………… €44,640.00</p><p className="doc-line mark">…(15) VAT 8% ………………………… €3,570.00</p><p className="doc-line mark">…(16) TOTAL DUE …………………… €48,210.00</p><p className="doc-line">Payment terms: refer to §7.2 of the underlying agreement.</p></div></div>
        <Meter value={item.confidence} label="Overall extraction confidence" />
      </Panel>
      <Panel title="Extractions" kicker="Click a row to inspect" actions={<span className="muted">{item.id}</span>}>
        <DataTable aria="Extraction review" head={['Field', 'Value', 'Confidence']}
          rows={flaggedFields.map((field) => [<strong key="f">{field.field}</strong>, <code key="v">{field.extracted}</code>, <Badge key="c" tone={confidenceTone(field.confidence)}>{field.confidence}%</Badge>])} />
        <div className="btn-row">
          <Link className="btn primary" to={`/review/gates/sample-gate/decision`}>Decide gate</Link>
          <Badge tone={statusTone(item.risk)}>{item.risk} risk</Badge>
        </div>
      </Panel>
    </div>
  </>;
}

export type DocStatus = 'Verified' | 'In review' | 'Processing' | 'Draft' | 'Failed';
export interface MockDocument { id: string; name: string; kind: string; size: string; pages: number; status: DocStatus; confidence: number; updated: string; owner: string; folder: string; favorite?: boolean; shared?: boolean; trashed?: boolean; }

export const documents: readonly MockDocument[] = [
  { id: 'doc-1042', name: 'Master Services Agreement — Northwind', kind: 'PDF', size: '2.4 MB', pages: 38, status: 'Verified', confidence: 98, updated: '2 hours ago', owner: 'Amara Osei', folder: 'Contracts', favorite: true, shared: true },
  { id: 'doc-1041', name: 'Q3 Board Pack — Consolidated', kind: 'PDF', size: '11.8 MB', pages: 124, status: 'In review', confidence: 87, updated: '3 hours ago', owner: 'Daniel Reyes', folder: 'Board', favorite: true },
  { id: 'doc-1039', name: 'Vendor DPA — Cloudhaven Ltd', kind: 'DOCX', size: '640 KB', pages: 19, status: 'Verified', confidence: 96, updated: 'Yesterday', owner: 'Priya Nair', folder: 'Legal', shared: true },
  { id: 'doc-1037', name: 'Insurance Certificate 2026', kind: 'PDF', size: '312 KB', pages: 4, status: 'Processing', confidence: 0, updated: 'Yesterday', owner: 'Amara Osei', folder: 'Compliance' },
  { id: 'doc-1035', name: 'Employee Handbook v9', kind: 'PDF', size: '4.1 MB', pages: 86, status: 'Verified', confidence: 99, updated: '2 days ago', owner: 'Lena Fischer', folder: 'HR' },
  { id: 'doc-1034', name: 'Supplier Invoice Batch 88', kind: 'XLSX', size: '1.1 MB', pages: 12, status: 'In review', confidence: 74, updated: '2 days ago', owner: 'Marco Bellini', folder: 'Finance' },
  { id: 'doc-1031', name: 'Product Requirements — Atlas', kind: 'DOCX', size: '890 KB', pages: 27, status: 'Draft', confidence: 0, updated: '3 days ago', owner: 'Daniel Reyes', folder: 'Product' },
  { id: 'doc-1029', name: 'Penetration Test Report', kind: 'PDF', size: '6.7 MB', pages: 54, status: 'Failed', confidence: 41, updated: '4 days ago', owner: 'Priya Nair', folder: 'Security' },
  { id: 'doc-1027', name: 'Lease Agreement — Oslo Office', kind: 'PDF', size: '1.9 MB', pages: 22, status: 'Verified', confidence: 97, updated: '5 days ago', owner: 'Lena Fischer', folder: 'Real Estate', favorite: true, trashed: false },
  { id: 'doc-1022', name: 'Offboarding Checklist Template', kind: 'DOCX', size: '210 KB', pages: 6, status: 'Draft', confidence: 0, updated: '1 week ago', owner: 'Marco Bellini', folder: 'HR', trashed: true },
  { id: 'doc-1019', name: 'Old Marketing One-Pager', kind: 'PDF', size: '980 KB', pages: 2, status: 'Draft', confidence: 0, updated: '2 weeks ago', owner: 'Amara Osei', folder: 'Marketing', trashed: true },
];

export interface Member { name: string; email: string; role: string; status: 'Active' | 'Invited' | 'Suspended'; lastActive: string; }
export const members: readonly Member[] = [
  { name: 'Amara Osei', email: 'amara@acme-demo.io', role: 'Tenant admin', status: 'Active', lastActive: 'Online now' },
  { name: 'Daniel Reyes', email: 'daniel@acme-demo.io', role: 'Editor', status: 'Active', lastActive: '12 min ago' },
  { name: 'Priya Nair', email: 'priya@acme-demo.io', role: 'Reviewer', status: 'Active', lastActive: '1 hour ago' },
  { name: 'Lena Fischer', email: 'lena@acme-demo.io', role: 'Editor', status: 'Active', lastActive: '3 hours ago' },
  { name: 'Marco Bellini', email: 'marco@acme-demo.io', role: 'Viewer', status: 'Active', lastActive: 'Yesterday' },
  { name: 'Sofia Lindqvist', email: 'sofia@acme-demo.io', role: 'Reviewer', status: 'Invited', lastActive: '—' },
  { name: 'Jonas Weber', email: 'jonas@acme-demo.io', role: 'Viewer', status: 'Suspended', lastActive: '3 weeks ago' },
];

export const invitations = [
  { email: 'sofia@acme-demo.io', role: 'Reviewer', sent: '2 days ago', expires: '5 days' },
  { email: 'tomas@acme-demo.io', role: 'Editor', sent: '4 days ago', expires: '3 days' },
  { email: 'external.counsel@lexpartners.example', role: 'Viewer', sent: '1 week ago', expires: 'Expired' },
];

export const groups = [
  { name: 'Legal review', members: 4, scope: 'Contracts, Legal folders' },
  { name: 'Finance ops', members: 6, scope: 'Finance, Invoices' },
  { name: 'Board observers', members: 3, scope: 'Board pack (read-only)' },
  { name: 'External counsel', members: 2, scope: 'Shared via secure links only' },
];

export const roles = [
  { name: 'Tenant admin', members: 1, permissions: 'Full workspace control', builtin: true },
  { name: 'Editor', members: 2, permissions: 'Upload, edit, submit for review', builtin: true },
  { name: 'Reviewer', members: 2, permissions: 'Decide review gates, annotate', builtin: true },
  { name: 'Viewer', members: 2, permissions: 'Read verified documents', builtin: true },
  { name: 'Financial approver', members: 0, permissions: 'Approve invoices above threshold', builtin: false },
];

export const auditEvents = [
  { time: '14:02', actor: 'Priya Nair', action: 'Approved extraction', target: 'Vendor DPA — Cloudhaven Ltd', result: 'Allowed' },
  { time: '13:47', actor: 'Daniel Reyes', action: 'Uploaded document', target: 'Q3 Board Pack — Consolidated', result: 'Allowed' },
  { time: '13:15', actor: 'Policy engine', action: 'Routed to human review', target: 'Supplier Invoice Batch 88', result: 'Gate 4' },
  { time: '12:58', actor: 'Amara Osei', action: 'Created secure link', target: 'Master Services Agreement — Northwind', result: 'Allowed' },
  { time: '11:31', actor: 'Jonas Weber', action: 'Download attempt', target: 'Penetration Test Report', result: 'Denied' },
  { time: '10:04', actor: 'System', action: 'Retention sweep', target: '12 expired drafts', result: 'Archived' },
  { time: '09:22', actor: 'Lena Fischer', action: 'Updated role', target: 'Marco Bellini → Viewer', result: 'Allowed' },
  { time: '08:50', actor: 'Sofia Lindqvist', action: 'Invitation sent', target: 'Reviewer seat', result: 'Pending' },
];

export interface ReviewItem { id: string; doc: string; gate: string; risk: 'High' | 'Medium' | 'Low'; confidence: number; assignee: string; due: string; }
export const reviewQueue: readonly ReviewItem[] = [
  { id: 'rev-301', doc: 'Q3 Board Pack — Consolidated', gate: 'Gate 6 · Approve', risk: 'High', confidence: 87, assignee: 'Priya Nair', due: 'Today 17:00' },
  { id: 'rev-298', doc: 'Supplier Invoice Batch 88', gate: 'Gate 4 · Validate', risk: 'Medium', confidence: 74, assignee: 'Unassigned', due: 'Tomorrow' },
  { id: 'rev-295', doc: 'Insurance Certificate 2026', gate: 'Gate 3 · Extract', risk: 'Medium', confidence: 68, assignee: 'Sofia Lindqvist', due: 'Tomorrow' },
  { id: 'rev-291', doc: 'Penetration Test Report', gate: 'Gate 2 · Review scope', risk: 'High', confidence: 41, assignee: 'Priya Nair', due: 'Overdue' },
  { id: 'rev-287', doc: 'Vendor DPA — Cloudhaven Ltd', gate: 'Gate 5 · Enrich', risk: 'Low', confidence: 94, assignee: 'Amara Osei', due: 'Fri' },
  { id: 'rev-284', doc: 'Employee Handbook v9', gate: 'Gate 6 · Approve', risk: 'Low', confidence: 99, assignee: 'Lena Fischer', due: 'Fri' },
];

export const pipelineGates = [
  { n: 1, name: 'Ingest', state: 'done', note: 'Provenance attached at entry' },
  { n: 2, name: 'Review scope', state: 'done', note: 'Workload authority confirmed' },
  { n: 3, name: 'Extract', state: 'done', note: '212 fields extracted with citations' },
  { n: 4, name: 'Validate', state: 'current', note: '18 of 212 fields below threshold' },
  { n: 5, name: 'Enrich', state: 'upcoming', note: 'Policy-gated context' },
  { n: 6, name: 'Approve', state: 'upcoming', note: 'Human sign-off required' },
  { n: 7, name: 'Deliver', state: 'upcoming', note: 'Ships with audit trail' },
];

export const flaggedFields = [
  { field: 'invoice_total', extracted: '€48,210.00', source: 'Page 3, table row 14', confidence: 62 },
  { field: 'payment_terms', extracted: 'Net 45', source: 'Page 5, §7.2', confidence: 58 },
  { field: 'vendor_iban', extracted: 'DE89 3704 0044 0532 0130 00', source: 'Page 1, footer', confidence: 71 },
];

export const tenants = [
  { name: 'Acme Demo Corp', plan: 'Enterprise', region: 'EU-Central', docs: '18,204', health: 'Healthy' },
  { name: 'Northwind Traders', plan: 'Business', region: 'EU-West', docs: '6,811', health: 'Healthy' },
  { name: 'Helios Energy', plan: 'Enterprise', region: 'EU-North', docs: '42,109', health: 'Degraded' },
  { name: 'Bluefin Legal', plan: 'Business', region: 'UK-South', docs: '9,433', health: 'Healthy' },
  { name: 'Atlas Manufacturing', plan: 'Trial', region: 'EU-Central', docs: '812', health: 'Onboarding' },
];

export const jobs = [
  { name: 'nightly-lineage-rebuild', queue: 'maintenance', state: 'Succeeded', ran: '02:00', duration: '11m 42s' },
  { name: 'ingest-backfill-2026-38', queue: 'ingestion', state: 'Running', ran: '11:12', duration: '43m so far' },
  { name: 'embed-batch-8841', queue: 'ai', state: 'Queued', ran: '—', duration: '—' },
  { name: 'retention-sweep-eu', queue: 'maintenance', state: 'Succeeded', ran: '04:30', duration: '3m 05s' },
  { name: 'share-token-expiry', queue: 'sharing', state: 'Succeeded', ran: 'hourly', duration: '8s' },
  { name: 'audit-log-compaction', queue: 'maintenance', state: 'Failed', ran: '06:00', duration: '1m 12s' },
];

export const healthServices = [
  { name: 'API gateway', state: 'Operational', latency: '42 ms' },
  { name: 'Identity provider', state: 'Operational', latency: '88 ms' },
  { name: 'Document service', state: 'Operational', latency: '61 ms' },
  { name: 'Ingestion pipeline', state: 'Degraded', latency: '1.8 s' },
  { name: 'Search / RAG', state: 'Operational', latency: '240 ms' },
  { name: 'Review workflow (Temporal)', state: 'Operational', latency: '97 ms' },
  { name: 'Object storage (MinIO)', state: 'Operational', latency: '18 ms' },
];

export const buckets = [
  { name: 'docs-primary-eu', region: 'EU-Central', used: '412 GB', objects: '1.2 M', policy: 'WORM 7y' },
  { name: 'ingest-staging', region: 'EU-Central', used: '38 GB', objects: '94 K', policy: '30-day quarantine' },
  { name: 'share-delivery', region: 'EU-West', used: '12 GB', objects: '8.4 K', policy: 'Token-scoped, 72h' },
  { name: 'audit-worm', region: 'EU-North', used: '96 GB', objects: '310 K', policy: 'Append-only' },
];

export const policies = [
  { name: 'PII enrichment lock', scope: 'All tenants', effect: 'Deny enrichment on PII class docs', state: 'Enforced' },
  { name: 'High-value invoice approval', scope: 'Finance', effect: 'Human gate above €10,000', state: 'Enforced' },
  { name: 'External sharing expiry', scope: 'Sharing', effect: 'Links expire after 72 hours', state: 'Enforced' },
  { name: 'Region pinning', scope: 'Storage', effect: 'EU data stays in EU regions', state: 'Enforced' },
  { name: 'Draft auto-archive', scope: 'Workspace', effect: 'Archive drafts after 90 days', state: 'Dry-run' },
];

export const dsarRequests = [
  { id: 'DSAR-2026-041', subject: 'j.hartmann@example.com', type: 'Export', state: 'In progress', due: '12 days left' },
  { id: 'DSAR-2026-038', subject: 'former.employee@example.com', type: 'Erasure', state: 'Awaiting approval', due: '4 days left' },
  { id: 'DSAR-2026-031', subject: 'customer.441@example.com', type: 'Export', state: 'Completed', due: '—' },
];

export const integrations = [
  { name: 'Microsoft Entra ID', kind: 'SSO / SCIM', state: 'Connected' },
  { name: 'Slack', kind: 'Notifications', state: 'Connected' },
  { name: 'DocuSign', kind: 'E-signature', state: 'Available' },
  { name: 'Salesforce', kind: 'CRM sync', state: 'Available' },
  { name: 'SAP S/4HANA', kind: 'ERP documents', state: 'Available' },
  { name: 'Webhook egress', kind: 'Custom events', state: 'Connected' },
];

export const chatTranscript: readonly { role: 'user' | 'assistant'; text: string; citations?: string[] }[] = [
  { role: 'user', text: 'What are the termination notice requirements in the Northwind MSA?' },
  { role: 'assistant', text: 'Either party may terminate for convenience with 90 days written notice. For cause, the cure period is 30 days after written notice of a material breach.', citations: ['MSA §12.2 — page 29', 'MSA §12.4 — page 30'] },
  { role: 'user', text: 'Does that differ from the Cloudhaven DPA?' },
  { role: 'assistant', text: 'Yes. The Cloudhaven DPA allows termination for convenience with 60 days notice and has no separate cure period for security incidents — those permit immediate suspension.', citations: ['DPA §9.1 — page 14', 'DPA §9.3 — page 15'] },
];

export const workflows = [
  { name: 'Contract review', trigger: 'Upload → Contracts folder', steps: 7, runs: 142, state: 'Active' },
  { name: 'Invoice validation', trigger: 'Email ingest', steps: 5, runs: 389, state: 'Active' },
  { name: 'Board pack assembly', trigger: 'Manual', steps: 9, runs: 12, state: 'Paused' },
  { name: 'Offboarding archive', trigger: 'HR event webhook', steps: 4, runs: 8, state: 'Active' },
];

export const invoices = [
  { id: 'INV-2041', period: 'Sep 2026', amount: '€2,400.00', state: 'Current' },
  { id: 'INV-2010', period: 'Aug 2026', amount: '€2,400.00', state: 'Paid' },
  { id: 'INV-1983', period: 'Jul 2026', amount: '€2,150.00', state: 'Paid' },
];

export const featureHighlights = [
  { title: 'Verified extraction', body: 'Every field pulled from a document carries a citation to its source paragraph, and anything below your confidence threshold routes to a human.' },
  { title: 'Decision lineage', body: 'Each answer assembles its full evidence chain — source, policy, reviewer, timestamp — into an exportable ledger.' },
  { title: 'Your infrastructure', body: 'Deployed on your Kubernetes cluster with MinIO object storage. Retention and residency rules are yours, not ours.' },
  { title: 'Human gates', body: 'Risk-based review queues put people exactly where the model is uncertain — and nowhere else.' },
  { title: 'Secure sharing', body: 'Token-scoped external links with expiry, watermarking, and e-signature, isolated from your workspace trust boundary.' },
  { title: 'Role-based access', body: 'Tenant, reviewer, and platform-admin chains with audited privilege escalation and last-admin protection.' },
];

export const pricingTiers = [
  { name: 'Team', price: '€490', unit: 'per month', blurb: 'For a single team getting governance in place.', points: ['Up to 10 seats', '50 GB governed storage', 'Human review queues', 'Community support'], cta: 'Start trial' },
  { name: 'Business', price: '€1,900', unit: 'per month', blurb: 'For departments with compliance obligations.', points: ['Up to 50 seats', '500 GB governed storage', 'Custom workflows & policies', 'SSO / SCIM', 'Priority support'], cta: 'Talk to us', featured: true },
  { name: 'Enterprise', price: 'Custom', unit: 'annual', blurb: 'For regulated, multi-tenant deployments.', points: ['Unlimited seats', 'Your cluster, your keys', 'Region pinning & WORM retention', 'Dedicated success engineer', '99.9% SLA'], cta: 'Contact sales' },
];

export const statusComponents = [
  { name: 'Marketing site', uptime: '100.00%', state: 'Operational' },
  { name: 'Authentication', uptime: '99.99%', state: 'Operational' },
  { name: 'Workspace app', uptime: '99.97%', state: 'Operational' },
  { name: 'Review service', uptime: '99.95%', state: 'Operational' },
  { name: 'Secure sharing', uptime: '99.98%', state: 'Operational' },
  { name: 'Ingestion pipeline', uptime: '99.90%', state: 'Degraded' },
];

export const govPolicies = [
  { name: 'High-value invoice approval', version: 'v3.2', state: 'Active', owner: 'Finance ops', updated: 'Sep 20' },
  { name: 'PII enrichment lock', version: 'v1.8', state: 'Active', owner: 'Compliance', updated: 'Sep 12' },
  { name: 'External sharing expiry', version: 'v2.0', state: 'In approval', owner: 'Legal', updated: 'Sep 22' },
  { name: 'Contract clause baseline', version: 'v0.9', state: 'Draft', owner: 'Legal', updated: 'Sep 23' },
];

export const govRules = [
  { name: 'invoice_total > 10000 → require_human', tests: '42 passed', state: 'Active' },
  { name: 'doc.class == PII → deny_enrichment', tests: '18 passed', state: 'Active' },
  { name: 'share_link.ttl <= 72h', tests: '9 passed', state: 'Active' },
  { name: 'clause.deviation > 15% → flag', tests: '2 failed', state: 'Failing tests' },
];

export const govDecisions = [
  { id: 'dec-9912', policy: 'High-value invoice approval', outcome: 'Approved with corrections', approver: 'Priya Nair', latency: '3m 12s', when: 'Today 14:02' },
  { id: 'dec-9911', policy: 'High-value invoice approval', outcome: 'Auto-approved (under threshold)', approver: 'Policy engine', latency: '0.4s', when: 'Today 13:10' },
  { id: 'dec-9907', policy: 'PII enrichment lock', outcome: 'Enrichment denied', approver: 'Policy engine', latency: '0.2s', when: 'Today 11:44' },
  { id: 'dec-9901', policy: 'Clause baseline', outcome: 'Escalated to compliance', approver: 'Sofia Lindqvist', latency: '22m 05s', when: 'Yesterday' },
];

export const govControls = [
  { id: 'AC-2', name: 'Account management', framework: 'ISO 27001', state: 'Tested · passing', lastTest: 'Sep 21' },
  { id: 'AU-6', name: 'Audit review and reporting', framework: 'ISO 27001', state: 'Tested · passing', lastTest: 'Sep 21' },
  { id: 'DP-5', name: 'Erasure within 30 days', framework: 'GDPR', state: 'Test scheduled', lastTest: '—' },
  { id: 'SC-8', name: 'Transmission confidentiality', framework: 'ISO 27001', state: 'Tested · failing', lastTest: 'Sep 22' },
];

export const govExceptions = [
  { id: 'EXC-031', control: 'SC-8', reason: 'Legacy SFTP partner pending TLS 1.3 upgrade', expires: '30 days', state: 'In approval' },
  { id: 'EXC-027', control: 'AU-6', reason: 'Trial tenant excluded from audit coverage', expires: 'Expired', state: 'Closed' },
];

export const govEvidence = [
  { id: 'EV-2291', control: 'AC-2', kind: 'Access review export', collected: 'Sep 21 02:00', hash: 'sha256:9f2c…41ab' },
  { id: 'EV-2290', control: 'AU-6', kind: 'Audit integrity chain proof', collected: 'Sep 21 02:05', hash: 'sha256:77de…09c1' },
  { id: 'EV-2284', control: 'DP-5', kind: 'Erasure completion report', collected: 'Sep 19 04:30', hash: 'sha256:b3a1…c820' },
];

export const govGlossary = [
  { term: 'Decision', definition: 'A policy evaluation outcome with full input, rule version, and approval lineage.', domain: 'Decision platform' },
  { term: 'Exception', definition: 'Time-boxed, approved deviation from a control with mandatory expiry.', domain: 'Compliance' },
  { term: 'Lineage', definition: 'Append-only chain linking source content to every derived assertion.', domain: 'Governance core' },
  { term: 'Policy gate', definition: 'A workflow checkpoint where a policy decides auto-approve, deny, or human review.', domain: 'Policy platform' },
];

export const govKpis = [
  { kpi: 'Decisions with full lineage', value: '100%', target: '≥ 99.5%', trend: 'stable' },
  { kpi: 'Human review SLA (48h)', value: '96.2%', target: '≥ 95%', trend: 'improving' },
  { kpi: 'Controls tested on schedule', value: '88%', target: '100%', trend: 'declining' },
  { kpi: 'Open exceptions past expiry', value: '0', target: '0', trend: 'stable' },
];

export const govControlTests = [
  { test: 'Nightly access-review diff', control: 'AC-2', lastRun: 'Today 02:00', result: 'Passed' },
  { test: 'Audit chain verification', control: 'AU-6', lastRun: 'Hourly', result: 'Passed' },
  { test: 'TLS configuration probe', control: 'SC-8', lastRun: 'Sep 22 06:00', result: 'Failed' },
  { test: 'Erasure SLA sample audit', control: 'DP-5', lastRun: 'Scheduled Fri', result: 'Queued' },
];

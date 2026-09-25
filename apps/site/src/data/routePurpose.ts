import { siteNodes } from './siteGraph';

// Copy describes intent only. It is not evidence that a route or its backend exists.
const purposes: Readonly<Record<string, Readonly<Record<string, string>>>> = {
  home: {
    '/': 'Introduce Veridex and direct visitors to the public product and deployment information.',
    '/features': 'Explain the planned document intelligence capabilities and their availability.',
    '/pricing': 'Present the commercial offering and the process for obtaining a scoped proposal.',
    '/security': 'Describe the security model and link to reviewed security evidence as it becomes available.',
    '/about': 'Introduce the organization and the people accountable for the platform.',
    '/contact': 'Provide an approved way for visitors to contact the team.',
    '/docs': 'Organize public product and implementation documentation.',
    '/legal': 'Provide reviewed legal notices and policies.',
    '/status': 'Show verified service status when a status integration exists.',
  },
  auth: {
    '/login': 'Start an authenticated session through the approved identity service.',
    '/logout': 'End the current session and confirm that access has been revoked.',
    '/forgot-password': 'Begin the approved account recovery flow.',
    '/reset-password': 'Complete password recovery using a valid, time-limited request.',
    '/invite': 'Accept or reject an invitation using the approved identity flow.',
    '/select-tenant': 'Choose an eligible tenant after the server verifies membership.',
  },
  app: {
    '/app/documents': 'Browse documents that the current tenant and user are permitted to see.',
    '/app/documents/:documentId': 'Inspect one authorized document, its metadata, processing state, and available evidence.',
    '/app/upload': 'Submit a document to the tenant-isolated intake workflow.',
    '/app/recent': 'Review recently accessed documents within the current tenant.',
    '/app/favorites': 'Find documents explicitly saved by the current user.',
    '/app/shared': 'Review documents shared with the current user or tenant.',
    '/app/trash': 'Review and recover eligible deleted documents under retention policy.',
    '/app/search': 'Search only content the current user is authorized to retrieve.',
    '/app/chat': 'Ask questions over authorized documents with traceable source citations.',
    '/app/workflows': 'Track document workflows and their verified progress.',
    '/app/profile': 'Review the current user profile and permitted account settings.',
    '/app/billing': 'Show commercial account information after billing ownership and contracts are approved.',
  },
  review: {
    '/review': 'Show review work assigned to an authorized reviewer.',
    '/review/gates/:gateId': 'Inspect the policy gate and evidence requiring human review.',
    '/review/gates/:gateId/decision': 'Submit an authorized, auditable decision for a policy gate.',
    '/review/:reviewId': 'Work through an assigned review and inspect its history.',
  },
  tenant: {
    '/app/admin': 'Summarize tenant configuration and governance activity for authorized administrators.',
    '/app/admin/users': 'Review tenant members and their permitted access.',
    '/app/admin/invitations': 'Review and manage tenant invitations.',
    '/app/admin/groups': 'Organize tenant members into governed groups.',
    '/app/admin/roles': 'Review tenant roles and their assigned permissions.',
    '/app/admin/permissions': 'Inspect the effective tenant permission model.',
    '/app/admin/audit': 'Inspect tenant audit records within the authorized scope.',
    '/app/admin/authentication': 'Review tenant authentication settings and policy.',
    '/app/admin/data-governance': 'Review tenant data controls and retention decisions.',
    '/app/admin/file-policies': 'Review rules that govern tenant file handling.',
    '/app/admin/storage': 'Inspect tenant storage allocation and usage.',
    '/app/admin/integrations': 'Review approved tenant integrations and their status.',
  },
  admin: {
    '/': 'Summarize platform operations for authorized platform administrators.',
    '/#identity': 'Navigate the platform identity operations area.',
    '/#operations': 'Navigate the platform operations area.',
    '/#data': 'Navigate the platform data operations area.',
    '/#ai': 'Navigate the platform AI operations area.',
    '/#security': 'Navigate the platform security operations area.',
    '/tenants': 'Review platform tenants and their lifecycle.',
    '/roles': 'Review global roles and authorization policy.',
    '/dsar': 'Track governed data subject requests.',
    '/jobs': 'Inspect platform jobs and their verified outcomes.',
    '/storage': 'Inspect platform storage health and capacity.',
    '/policies': 'Review global platform policies.',
    '/health': 'Inspect verified platform health signals.',
    '/audit': 'Inspect platform audit records under approved access controls.',
  },
  governance: {
    '/governance': 'Summarize governance KPIs, ownership, and SLA posture for authorized administrators.',
    '/governance/policies': 'Author, version, and approve enterprise policies through the policy studio.',
    '/governance/rules': 'Create and test business rules against governed data via the rule studio.',
    '/governance/decisions': 'Inspect decision traces and analytics in the decision explorer.',
    '/governance/compliance': 'Manage controls and their operational state in the compliance console.',
    '/governance/exceptions': 'Track policy exceptions and their governed approval workflow.',
    '/governance/evidence': 'Collect and review evidence backing controls and decisions.',
    '/governance/metadata': 'Browse the canonical business glossary and taxonomy.',
    '/governance/kpis': 'Review computed governance KPIs and their lineage.',
    '/governance/control-testing': 'Run and review scheduled control tests and their outcomes.',
  },
  share: {
    '/share/:token': 'Validate a scoped sharing token before showing any document information.',
    '/share/:token/document': 'Display a document only after the sharing token and policy are verified.',
    '/share/:token/sign': 'Present an e-signature action only after legal and service contracts are approved.',
  },
};

export function routePurpose(surfaceId: string, path: string): string {
  const purpose = purposes[surfaceId]?.[path];
  if (!purpose) throw new Error(`Missing planned page purpose: ${surfaceId}:${path}`);
  return purpose;
}

export function validateRoutePurposes(): readonly string[] {
  const errors: string[] = [];
  for (const surface of siteNodes) {
    const paths = new Set(surface.routes.map((route) => route.path));
    for (const path of paths) if (!purposes[surface.id]?.[path]) errors.push(`Missing purpose: ${surface.id}:${path}`);
    for (const path of Object.keys(purposes[surface.id] ?? {})) if (!paths.has(path)) errors.push(`Orphan purpose: ${surface.id}:${path}`);
  }
  for (const id of Object.keys(purposes)) if (!siteNodes.some((surface) => surface.id === id)) errors.push(`Unknown surface: ${id}`);
  return errors;
}

export type Access = 'Public' | 'Authenticated' | 'Privileged';
export type DeliveryStatus = 'Existing' | 'Planned';

export interface SiteRoute {
  readonly label: string;
  readonly path: string;
}

export interface SiteNode {
  readonly id: string;
  readonly name: string;
  readonly host: string;
  readonly access: Access;
  readonly status: DeliveryStatus;
  readonly description: string;
  readonly position: Readonly<{ x: number; y: number }>;
  readonly routes: readonly SiteRoute[];
  readonly note?: string;
}

export interface SiteEdge {
  readonly id: string;
  readonly from: string;
  readonly to: string;
  readonly label: string;
  readonly curve?: number;
}

export interface SiteContract {
  readonly owner: string;
  readonly securityChain: string;
  readonly dependencies: readonly string[];
  readonly exceptions: readonly string[];
}

function deepFreeze<T>(value: T): Readonly<T> {
  if (value && typeof value === 'object' && !Object.isFrozen(value)) {
    Object.values(value as Record<string, unknown>).forEach((nested) => deepFreeze(nested));
    Object.freeze(value);
  }
  return value;
}

export const siteNodes: readonly SiteNode[] = deepFreeze([
  { id: 'home', name: 'Marketing', host: 'veridexeai.com', access: 'Public', status: 'Existing', description: 'Discovery, trust, product, legal, and service information.', position: { x: 12, y: 18 }, routes: [{ label: 'Home', path: '/' }, { label: 'Features', path: '/features' }, { label: 'Pricing', path: '/pricing' }, { label: 'Security', path: '/security' }, { label: 'About', path: '/about' }, { label: 'Contact', path: '/contact' }, { label: 'Docs', path: '/docs' }, { label: 'Legal', path: '/legal' }, { label: 'Status', path: '/status' }] },
  { id: 'auth', name: 'Identity', host: 'auth.veridexeai.com', access: 'Public', status: 'Planned', description: 'Authentication, invitations, recovery, and tenant selection.', position: { x: 42, y: 12 }, routes: [{ label: 'Login', path: '/login' }, { label: 'Logout', path: '/logout' }, { label: 'Forgot password', path: '/forgot-password' }, { label: 'Reset password', path: '/reset-password' }, { label: 'Invite', path: '/invite' }, { label: 'Select tenant', path: '/select-tenant' }] },
  { id: 'app', name: 'Workspace', host: 'app.veridexeai.com', access: 'Authenticated', status: 'Planned', description: 'The primary tenant document and AI workspace.', position: { x: 48, y: 45 }, routes: [{ label: 'Documents', path: '/app/documents' }, { label: 'Document detail', path: '/app/documents/:documentId' }, { label: 'Upload', path: '/app/upload' }, { label: 'Recent', path: '/app/recent' }, { label: 'Favorites', path: '/app/favorites' }, { label: 'Shared', path: '/app/shared' }, { label: 'Trash', path: '/app/trash' }, { label: 'Search', path: '/app/search' }, { label: 'AI chat', path: '/app/chat' }, { label: 'Workflows', path: '/app/workflows' }, { label: 'Profile', path: '/app/profile' }, { label: 'Billing', path: '/app/billing' }] },
  { id: 'review', name: 'Human review', host: 'review.veridexeai.com', access: 'Privileged', status: 'Planned', description: 'Risk and confidence-based human-in-the-loop decisions.', position: { x: 82, y: 19 }, routes: [{ label: 'Review queue', path: '/review' }, { label: 'Gate router', path: '/review/gates/:gateId' }, { label: 'Gate decision', path: '/review/gates/:gateId/decision' }, { label: 'Review workspace', path: '/review/:reviewId' }] },
  { id: 'tenant', name: 'Tenant admin', host: 'app.veridexeai.com', access: 'Privileged', status: 'Planned', description: 'Workspace governance, membership, access, and configuration.', position: { x: 84, y: 66 }, routes: [{ label: 'Dashboard', path: '/app/admin' }, { label: 'Users', path: '/app/admin/users' }, { label: 'Invitations', path: '/app/admin/invitations' }, { label: 'Groups', path: '/app/admin/groups' }, { label: 'Roles', path: '/app/admin/roles' }, { label: 'Permissions', path: '/app/admin/permissions' }, { label: 'Audit', path: '/app/admin/audit' }, { label: 'Authentication', path: '/app/admin/authentication' }, { label: 'Data governance', path: '/app/admin/data-governance' }, { label: 'File policies', path: '/app/admin/file-policies' }, { label: 'Storage', path: '/app/admin/storage' }, { label: 'Integrations', path: '/app/admin/integrations' }] },
  { id: 'admin', name: 'Platform admin', host: 'admin.veridexeai.com', access: 'Privileged', status: 'Planned', description: 'Global operations, governance, health, and access control.', position: { x: 48, y: 84 }, routes: [{ label: 'Dashboard', path: '/' }, { label: 'Identity hub', path: '/#identity' }, { label: 'Operations hub', path: '/#operations' }, { label: 'Data hub', path: '/#data' }, { label: 'AI hub', path: '/#ai' }, { label: 'Security hub', path: '/#security' }, { label: 'Tenants', path: '/tenants' }, { label: 'Global RBAC', path: '/roles' }, { label: 'DSAR', path: '/dsar' }, { label: 'Jobs', path: '/jobs' }, { label: 'Storage', path: '/storage' }, { label: 'Policies', path: '/policies' }, { label: 'Health', path: '/health' }, { label: 'Audit', path: '/audit' }] },
  { id: 'share', name: 'Secure sharing', host: 'share.veridexeai.com', access: 'Public', status: 'Planned', description: 'Token-scoped external document access.', position: { x: 13, y: 70 }, routes: [{ label: 'Share landing', path: '/share/:token' }, { label: 'Shared document', path: '/share/:token/document' }, { label: 'E-signature action', path: '/share/:token/sign' }], note: 'Design places sharing in an isolated bundle; the service is not implemented.' },
  { id: 'governance', name: 'Governance', host: 'app.veridexeai.com', access: 'Privileged', status: 'Planned', description: 'Enterprise governance, policy, rules, decisions, compliance, and metadata.', position: { x: 92, y: 44 }, routes: [{ label: 'Governance dashboard', path: '/governance' }, { label: 'Policy studio', path: '/governance/policies' }, { label: 'Rule studio', path: '/governance/rules' }, { label: 'Decision explorer', path: '/governance/decisions' }, { label: 'Compliance console', path: '/governance/compliance' }, { label: 'Exceptions', path: '/governance/exceptions' }, { label: 'Evidence', path: '/governance/evidence' }, { label: 'Metadata browser', path: '/governance/metadata' }, { label: 'Governance KPIs', path: '/governance/kpis' }, { label: 'Control testing', path: '/governance/control-testing' }], note: 'Per the GPBRMS specification, the portal extends the admin-rbac bundle and inherits the tenant-admin security chain.' },
] as const);

export const siteEdges: readonly SiteEdge[] = deepFreeze([
  { id: 'discover-signin', from: 'home', to: 'auth', label: 'sign in' },
  { id: 'enter-workspace', from: 'auth', to: 'app', label: 'authenticated entry' },
  { id: 'submit-review', from: 'app', to: 'review', label: 'submit for review', curve: 34 },
  { id: 'review-decision', from: 'review', to: 'app', label: 'decision + evidence', curve: 34 },
  { id: 'manage-tenant', from: 'app', to: 'tenant', label: 'manage workspace' },
  { id: 'return-workspace', from: 'tenant', to: 'app', label: 'return to workspace', curve: 34 },
  { id: 'admin-entry', from: 'auth', to: 'admin', label: 'operator entry', curve: 140 },
  { id: 'publish-share', from: 'app', to: 'share', label: 'create secure link' },
  { id: 'open-governance', from: 'tenant', to: 'governance', label: 'open governance portal', curve: 40 },
] as const);

export const siteContracts: Readonly<Record<string, SiteContract>> = deepFreeze({
  home: { owner: 'Growth & Trust', securityChain: 'public-chain-anonymous', dependencies: ['Static content', 'Status service'], exceptions: ['Page not found', 'Service unavailable'] },
  auth: { owner: 'Identity & Access', securityChain: 'public-chain-login', dependencies: ['Identity provider', 'Session service', 'Tenant directory'], exceptions: ['Invalid credentials', 'Expired invitation', 'Expired reset token', 'No eligible tenant'] },
  app: { owner: 'Document Experience', securityChain: 'auth-chain', dependencies: ['Document API', 'Ingestion API', 'Search/RAG API', 'Workflow event gateway'], exceptions: ['Session expired', 'Access denied', 'Document not found', 'Upload interrupted', 'Processing failed'] },
  review: { owner: 'Review Operations', securityChain: 'auth-chain-reviewer', dependencies: ['Review API', 'Temporal workflows', 'Workflow event gateway'], exceptions: ['Queue unavailable', 'Assignment conflict', 'Decision already submitted', 'Insufficient permission'] },
  tenant: { owner: 'Workspace Governance', securityChain: 'auth-chain-tenant-admin', dependencies: ['Tenant API', 'RBAC API', 'Audit API'], exceptions: ['Admin permission required', 'Last-admin protection', 'Policy conflict', 'Invitation failure'] },
  admin: { owner: 'Platform Operations', securityChain: 'auth-chain-admin + IP allowlist', dependencies: ['Global RBAC API', 'Audit API', 'Operations telemetry'], exceptions: ['Network not allowed', 'Superadmin required', 'Control-plane unavailable'] },
  share: { owner: 'Secure Collaboration', securityChain: 'public-chain-anonymous + token', dependencies: ['Share-token API', 'Document delivery', 'E-signature service'], exceptions: ['Invalid token', 'Expired link', 'Revoked link', 'Document unavailable'] },
  governance: { owner: 'Governance Platform', securityChain: 'auth-chain-tenant-admin', dependencies: ['governance-service', 'policy-service', 'rule-service', 'metadata-service', 'Temporal approval workflows'], exceptions: ['Admin permission required', 'Policy approval conflict', 'Rule regression failure', 'Evidence collection incomplete'] },
});

export function validateSiteGraph(nodes: readonly SiteNode[], edges: readonly SiteEdge[]): readonly string[] {
  const errors: string[] = [];
  const nodeIds = new Set<string>();
  const edgeIds = new Set<string>();

  for (const node of nodes) {
    if (nodeIds.has(node.id)) errors.push(`Duplicate node id: ${node.id}`);
    nodeIds.add(node.id);
    if (!node.routes.length) errors.push(`Node has no routes: ${node.id}`);
    if (node.position.x < 0 || node.position.x > 100 || node.position.y < 0 || node.position.y > 100) errors.push(`Node position is outside the canvas: ${node.id}`);
    const routePaths = new Set<string>();
    for (const route of node.routes) {
      if (!route.path.startsWith('/')) errors.push(`Route must start with /: ${node.id}:${route.path}`);
      if (routePaths.has(route.path)) errors.push(`Duplicate route in ${node.id}: ${route.path}`);
      routePaths.add(route.path);
    }
  }

  const connected = new Set<string>();
  for (const edge of edges) {
    if (edgeIds.has(edge.id)) errors.push(`Duplicate edge id: ${edge.id}`);
    edgeIds.add(edge.id);
    if (!nodeIds.has(edge.from)) errors.push(`Unknown edge source: ${edge.id}:${edge.from}`);
    if (!nodeIds.has(edge.to)) errors.push(`Unknown edge target: ${edge.id}:${edge.to}`);
    if (edge.from === edge.to) errors.push(`Self-referencing edge: ${edge.id}`);
    if (!edge.label.trim()) errors.push(`Edge has no label: ${edge.id}`);
    connected.add(edge.from);
    connected.add(edge.to);
  }
  for (const node of nodes) if (!connected.has(node.id)) errors.push(`Disconnected node: ${node.id}`);
  return errors;
}

const graphErrors = [...validateSiteGraph(siteNodes, siteEdges)];
for (const node of siteNodes) {
  const contract = siteContracts[node.id];
  if (!contract?.owner || !contract.securityChain || !contract.dependencies.length || !contract.exceptions.length) graphErrors.push(`Incomplete surface contract: ${node.id}`);
}
for (const contractId of Object.keys(siteContracts)) if (!siteNodes.some((node) => node.id === contractId)) graphErrors.push(`Contract has no node: ${contractId}`);
if (graphErrors.length) throw new Error(`Invalid site graph:\n${graphErrors.join('\n')}`);

import { matchPath, Link, useLocation } from 'react-router-dom';
import { findPage } from './routeRegistry';
import { Shell } from './ui';
import { MarketingAbout, MarketingContact, MarketingDocs, MarketingFeatures, MarketingHome, MarketingLegal, MarketingPricing, MarketingSecurity, MarketingStatus } from './pages/Marketing';
import { ForgotPasswordPage, InvitePage, LoginPage, LogoutPage, ResetPasswordPage, SelectTenantPage } from './pages/Identity';
import { BillingPage, ChatPage, DocumentDetailPage, DocumentsPage, FavoritesPage, ProfilePage, RecentPage, SearchPage, SharedPage, TrashPage, UploadPage, WorkflowsPage } from './pages/Workspace';
import { GateDecisionPage, GateRouterPage, ReviewQueuePage, ReviewWorkspacePage } from './pages/Review';
import { TenantAuditPage, TenantAuthPage, TenantDashboardPage, TenantDataGovernancePage, TenantFilePoliciesPage, TenantGroupsPage, TenantIntegrationsPage, TenantInvitationsPage, TenantPermissionsPage, TenantRolesPage, TenantStoragePage, TenantUsersPage } from './pages/TenantAdmin';
import { AdminAiHubPage, AdminAuditPage, AdminDashboardPage, AdminDataHubPage, AdminDsarPage, AdminHealthPage, AdminIdentityHubPage, AdminJobsPage, AdminOperationsHubPage, AdminPoliciesPage, AdminRolesPage, AdminSecurityHubPage, AdminStoragePage, AdminTenantsPage } from './pages/PlatformAdmin';
import { ShareDocumentPage, ShareLandingPage, ShareSignPage } from './pages/Share';
import { GovCompliancePage, GovControlTestingPage, GovDashboardPage, GovDecisionsPage, GovEvidencePage, GovExceptionsPage, GovKpisPage, GovMetadataPage, GovPoliciesPage, GovRulesPage } from './pages/Governance';

type Renderer = (params: Record<string, string | undefined>) => React.ReactNode;

const renderers: Readonly<Record<string, Renderer>> = {
  'home:/': () => <MarketingHome />,
  'home:/features': () => <MarketingFeatures />,
  'home:/pricing': () => <MarketingPricing />,
  'home:/security': () => <MarketingSecurity />,
  'home:/about': () => <MarketingAbout />,
  'home:/contact': () => <MarketingContact />,
  'home:/docs': () => <MarketingDocs />,
  'home:/legal': () => <MarketingLegal />,
  'home:/status': () => <MarketingStatus />,
  'auth:/login': () => <LoginPage />,
  'auth:/logout': () => <LogoutPage />,
  'auth:/forgot-password': () => <ForgotPasswordPage />,
  'auth:/reset-password': () => <ResetPasswordPage />,
  'auth:/invite': () => <InvitePage />,
  'auth:/select-tenant': () => <SelectTenantPage />,
  'app:/app/documents': () => <DocumentsPage />,
  'app:/app/documents/:documentId': (params) => <DocumentDetailPage id={params.documentId ?? ''} />,
  'app:/app/upload': () => <UploadPage />,
  'app:/app/recent': () => <RecentPage />,
  'app:/app/favorites': () => <FavoritesPage />,
  'app:/app/shared': () => <SharedPage />,
  'app:/app/trash': () => <TrashPage />,
  'app:/app/search': () => <SearchPage />,
  'app:/app/chat': () => <ChatPage />,
  'app:/app/workflows': () => <WorkflowsPage />,
  'app:/app/profile': () => <ProfilePage />,
  'app:/app/billing': () => <BillingPage />,
  'review:/review': () => <ReviewQueuePage />,
  'review:/review/gates/:gateId': (params) => <GateRouterPage gateId={params.gateId ?? ''} />,
  'review:/review/gates/:gateId/decision': (params) => <GateDecisionPage gateId={params.gateId ?? ''} />,
  'review:/review/:reviewId': (params) => <ReviewWorkspacePage reviewId={params.reviewId ?? ''} />,
  'tenant:/app/admin': () => <TenantDashboardPage />,
  'tenant:/app/admin/users': () => <TenantUsersPage />,
  'tenant:/app/admin/invitations': () => <TenantInvitationsPage />,
  'tenant:/app/admin/groups': () => <TenantGroupsPage />,
  'tenant:/app/admin/roles': () => <TenantRolesPage />,
  'tenant:/app/admin/permissions': () => <TenantPermissionsPage />,
  'tenant:/app/admin/audit': () => <TenantAuditPage />,
  'tenant:/app/admin/authentication': () => <TenantAuthPage />,
  'tenant:/app/admin/data-governance': () => <TenantDataGovernancePage />,
  'tenant:/app/admin/file-policies': () => <TenantFilePoliciesPage />,
  'tenant:/app/admin/storage': () => <TenantStoragePage />,
  'tenant:/app/admin/integrations': () => <TenantIntegrationsPage />,
  'admin:/': () => <AdminDashboardPage />,
  'admin:/#identity': () => <AdminIdentityHubPage />,
  'admin:/#operations': () => <AdminOperationsHubPage />,
  'admin:/#data': () => <AdminDataHubPage />,
  'admin:/#ai': () => <AdminAiHubPage />,
  'admin:/#security': () => <AdminSecurityHubPage />,
  'admin:/tenants': () => <AdminTenantsPage />,
  'admin:/roles': () => <AdminRolesPage />,
  'admin:/dsar': () => <AdminDsarPage />,
  'admin:/jobs': () => <AdminJobsPage />,
  'admin:/storage': () => <AdminStoragePage />,
  'admin:/policies': () => <AdminPoliciesPage />,
  'admin:/health': () => <AdminHealthPage />,
  'admin:/audit': () => <AdminAuditPage />,
  'share:/share/:token': () => <ShareLandingPage />,
  'share:/share/:token/document': () => <ShareDocumentPage />,
  'share:/share/:token/sign': () => <ShareSignPage />,
  'governance:/governance': () => <GovDashboardPage />,
  'governance:/governance/policies': () => <GovPoliciesPage />,
  'governance:/governance/rules': () => <GovRulesPage />,
  'governance:/governance/decisions': () => <GovDecisionsPage />,
  'governance:/governance/compliance': () => <GovCompliancePage />,
  'governance:/governance/exceptions': () => <GovExceptionsPage />,
  'governance:/governance/evidence': () => <GovEvidencePage />,
  'governance:/governance/metadata': () => <GovMetadataPage />,
  'governance:/governance/kpis': () => <GovKpisPage />,
  'governance:/governance/control-testing': () => <GovControlTestingPage />,
};

export default function App() {
  const { pathname } = useLocation();
  const path = pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname;
  const page = findPage(path);
  if (!page) {
    return <div className="not-found"><span className="eyebrow">404</span><h1>Page not found</h1><p>This URL is outside the planned website.</p><Link className="btn primary" to="/">Return home</Link></div>;
  }
  const params = matchPath({ path: page.pattern, end: true }, path)?.params ?? {};
  const render = renderers[`${page.surface.id}:${page.route.path}`];
  return <Shell page={page} pathname={path}>{render ? render(params) : null}</Shell>;
}

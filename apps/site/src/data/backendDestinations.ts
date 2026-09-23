import { siteContracts } from './siteGraph';

export interface BackendDestination {
  readonly name: string;
  readonly status: 'pending' | 'active';
  readonly href?: string;
}

export interface VerifiedBackendLink {
  readonly href: string;
  readonly verified: true;
}

// Register only reviewed, user-facing backend destinations after endpoint and authorization tests pass.
// The shipped registry is empty, so no planned backend is presented as live.
const verifiedBackendLinks: Readonly<Record<string, VerifiedBackendLink>> = Object.freeze({});

export function backendDestinations(
  surfaceId: string,
  approvedLinks: Readonly<Record<string, VerifiedBackendLink>> = verifiedBackendLinks,
): readonly BackendDestination[] {
  const contract = siteContracts[surfaceId];
  if (!contract) return [];
  return contract.dependencies
    .filter((name) => name !== 'Static content')
    .map((name) => {
      const approved = approvedLinks[`${surfaceId}:${name}`];
      return approved?.verified && approved.href
        ? { name, status: 'active' as const, href: approved.href }
        : { name, status: 'pending' as const };
    });
}

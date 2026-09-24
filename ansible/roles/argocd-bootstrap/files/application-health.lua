-- Health of a child Application, as its parent (the app-of-apps `root`)
-- sees it. Installed in argocd-cm as
-- resource.customizations.health.argoproj.io_Application.
--
-- Why: without it an Application has no health, so the root's sync waves
-- order only the Application objects, not their contents (open remediation
-- finding "App-of-apps sync waves do not order Application contents",
-- G14-E1). With it, Argo CD applies wave N+1 only once every wave-N child
-- reports Healthy here.
--
-- Rule: Healthy only when the child has finished reconciling: health
-- Healthy, sync Synced, and no sync operation running. Anything else,
-- including a Degraded child, is Progressing, so the root WAITS rather than
-- failing. A failed root sync would burn its retries and then stay Failed
-- on that revision until the next commit; waiting resumes by itself once
-- the child recovers. The cost: a child that never recovers holds the
-- root's sync open (docs/operations/argocd-app-of-apps-ordering.md).
local hs = {}
if obj.status == nil or obj.status.health == nil or obj.status.sync == nil then
  hs.status = "Progressing"
  hs.message = "Waiting for the Application's first reconciliation"
  return hs
end
local health = obj.status.health.status
local sync = obj.status.sync.status
if obj.status.operationState ~= nil and obj.status.operationState.phase == "Running" then
  hs.status = "Progressing"
  hs.message = "Sync operation running"
  return hs
end
if health == "Healthy" and sync == "Synced" then
  hs.status = "Healthy"
  hs.message = "Synced and Healthy"
  return hs
end
hs.status = "Progressing"
hs.message = "Waiting: health " .. tostring(health) .. ", sync " .. tostring(sync)
return hs

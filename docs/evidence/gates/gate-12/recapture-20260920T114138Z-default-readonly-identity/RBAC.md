```yaml
gate: 12
check: G12-RBAC
captured_utc: 2026-09-20T11:41:38Z
repo_commit: 8092df02a94ac9f82318b40100c7ec549ab3fe6f
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent (scripts/gate12-recapture.py)
command: kubectl get clusterrole longhorn-role; kubectl get role longhorn -n longhorn-system; kubectl get clusterrolebinding,rolebinding -A
exit_status: 0
proof_class: live
result: PASS
limitations: see NOT EXERCISED / BLOCKED lines below
```

# The Longhorn manager cannot write RBAC objects (effective rules, computed from live objects)

- info: ClusterRole longhorn-role keeps a wildcard verb on non-RBAC resources ['customresourcedefinitions']
- info: ClusterRole longhorn-role keeps a wildcard verb on non-RBAC resources ['events', 'persistentvolumes', 'persistentvolumeclaims', 'persistentvolumeclaims/status']
- info: ClusterRole longhorn-role keeps a wildcard verb on non-RBAC resources ['storageclasses', 'volumeattachments', 'volumeattachments/status', 'volumeattributesclasses']
- info: ClusterRole longhorn-role keeps a wildcard verb on non-RBAC resources ['volumesnapshotclasses', 'volumesnapshots', 'volumesnapshotcontents', 'volumesnapshotcontents/status']
- info: ClusterRole longhorn-role keeps a wildcard verb on non-RBAC resources ['volumes', 'volumes/status', 'enginefrontends', 'enginefrontends/status']
- ClusterRole longhorn-role: ['roles', 'rolebindings'] verbs ['get', 'list', 'watch']
- ClusterRole longhorn-role: ['clusterrolebindings', 'clusterroles'] verbs ['get', 'list', 'watch']
- ClusterRole longhorn-role: no bind/escalate/impersonate verbs: True
- Role longhorn: ['roles', 'rolebindings'] verbs ['get', 'list', 'watch']
- Role longhorn: no bind/escalate/impersonate verbs: True
- ClusterRoleBindings to longhorn-role: ['ClusterRoleBinding:longhorn-bind']
- effective-permission matrix is computed from the rules above; `kubectl auth can-i --as` needs impersonation and is not used

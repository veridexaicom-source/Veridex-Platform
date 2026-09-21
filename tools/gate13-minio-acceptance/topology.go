package main

import (
	"context"
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// checkTopology is G13-C1, the plan's "topology assertion".
//
// It proves the shape the gate's stop condition fails on: four pods on fewer
// than four nodes, a shared storage path, or Longhorn-backed data. It also
// discharges Gate 12's deferred criterion EG121 ("MinIO paths are excluded"),
// which ordering decision O7 made Gate 13's to prove, since no MinIO existed
// at Gate 12 to exclude.
func checkTopology(ctx context.Context, r *runner) result {
	res := result{Command: r.targetIdentity}

	sts, err := r.kube.AppsV1().StatefulSets(r.cfg.namespace).Get(ctx, r.cfg.statefulSet, metav1.GetOptions{})
	if err != nil {
		return res.fail("read StatefulSet %s/%s: %v", r.cfg.namespace, r.cfg.statefulSet, err)
	}

	// One distributed deployment, not four instances: every pod belongs to
	// this one StatefulSet and is started from one identical arg list.
	if sts.Spec.Replicas == nil || *sts.Spec.Replicas != 4 {
		got := "nil"
		if sts.Spec.Replicas != nil {
			got = fmt.Sprintf("%d", *sts.Spec.Replicas)
		}
		return res.fail("StatefulSet replicas is %s, must be exactly 4 (plan line 72)", got)
	}
	res.logf("StatefulSet %s/%s: replicas=4, podManagementPolicy=%s", sts.Namespace, sts.Name, sts.Spec.PodManagementPolicy)

	// Required anti-affinity, not preferred (Gate 23).
	aff := sts.Spec.Template.Spec.Affinity
	if aff == nil || aff.PodAntiAffinity == nil || len(aff.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution) == 0 {
		return res.fail("pod anti-affinity is not required-during-scheduling; a preferred rule is insufficient (Gate 23)")
	}
	for _, term := range aff.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution {
		if term.TopologyKey != "kubernetes.io/hostname" {
			return res.fail("anti-affinity topologyKey is %q, must be kubernetes.io/hostname", term.TopologyKey)
		}
	}
	res.logf("pod anti-affinity: required, topologyKey=kubernetes.io/hostname")

	// The node-affinity constraint itself, not merely its current outcome.
	//
	// Tier 2 review of Gate 13, finding 3: this check used to verify only the
	// pod anti-affinity, then infer domain correctness from the fact that the
	// four running pods happened to sit on the four labelled nodes. That is
	// checking the outcome, not the guarantee -- if nodeAffinity were
	// downgraded to preferredDuringScheduling, today's pods would still be on
	// the right nodes and this check would still PASS, while the rule that
	// keeps a FUTURE pod off a fifth node had quietly gone.
	if aff.NodeAffinity == nil {
		return res.fail("StatefulSet has no nodeAffinity: nothing pins pods to the declared storage domains (Gate 23)")
	}
	if len(aff.NodeAffinity.PreferredDuringSchedulingIgnoredDuringExecution) > 0 {
		return res.fail("nodeAffinity uses preferredDuringScheduling; the plan states a preferred topology rule is insufficient")
	}
	reqNode := aff.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution
	if reqNode == nil || len(reqNode.NodeSelectorTerms) == 0 {
		return res.fail("nodeAffinity has no requiredDuringSchedulingIgnoredDuringExecution term")
	}
	domainPinned := false
	for _, term := range reqNode.NodeSelectorTerms {
		for _, expr := range term.MatchExpressions {
			if expr.Key != "veridex.io/storage-domain" || expr.Operator != corev1.NodeSelectorOpIn {
				continue
			}
			for _, v := range expr.Values {
				if v == "minio" {
					domainPinned = true
				}
			}
		}
	}
	if !domainPinned {
		return res.fail("nodeAffinity does not require veridex.io/storage-domain=minio; pods could schedule outside the four declared domains")
	}
	res.logf("node affinity: required, veridex.io/storage-domain=minio")

	pods, err := r.minioPods(ctx)
	if err != nil {
		return res.fail("%v", err)
	}
	if len(pods) != 4 {
		return res.fail("found %d MinIO pods, expected exactly 4", len(pods))
	}

	nodes := map[string]string{} // node -> pod
	for _, p := range pods {
		if p.Spec.NodeName == "" {
			return res.fail("pod %s is not scheduled to a node (phase %s)", p.Name, p.Status.Phase)
		}
		if other, dup := nodes[p.Spec.NodeName]; dup {
			return res.fail("pods %s and %s share node %s: that is one failure domain, not two (stop condition)", other, p.Name, p.Spec.NodeName)
		}
		nodes[p.Spec.NodeName] = p.Name
		if !podReady(p) {
			return res.fail("pod %s on %s is not Ready (phase %s)", p.Name, p.Spec.NodeName, p.Status.Phase)
		}
	}
	res.logf("four pods on four distinct nodes, all Ready:")
	for _, n := range sortedKeys(nodes) {
		res.logf("  %-18s %s", n, nodes[n])
	}

	// Exactly four labelled nodes cluster-wide (Gate 23). A fifth would widen
	// the eligible set without changing anything visible in the pod list.
	labelled, err := r.kube.CoreV1().Nodes().List(ctx, metav1.ListOptions{
		LabelSelector: "veridex.io/storage-domain=minio",
	})
	if err != nil {
		return res.fail("list labelled storage-domain nodes: %v", err)
	}
	var labelledNames []string
	for _, n := range labelled.Items {
		labelledNames = append(labelledNames, n.Name)
	}
	sort.Strings(labelledNames)
	if len(labelledNames) != 4 {
		return res.fail("%d nodes carry veridex.io/storage-domain=minio (%s), must be exactly 4 (Gate 23)", len(labelledNames), strings.Join(labelledNames, ", "))
	}
	for node := range nodes {
		if !contains(labelledNames, node) {
			return res.fail("pod runs on %s, which does not carry the storage-domain label", node)
		}
	}
	res.logf("exactly four labelled domains: %s", strings.Join(labelledNames, ", "))

	// Four unique local paths, each pinned to the node its pod runs on, none
	// of them Longhorn-backed.
	paths := map[string]string{} // "node:path" -> pv
	for _, p := range pods {
		pvcName := ""
		for _, v := range p.Spec.Volumes {
			if v.PersistentVolumeClaim != nil {
				pvcName = v.PersistentVolumeClaim.ClaimName
				break
			}
		}
		if pvcName == "" {
			return res.fail("pod %s has no PersistentVolumeClaim: its drive is not durable storage", p.Name)
		}
		pvc, err := r.kube.CoreV1().PersistentVolumeClaims(r.cfg.namespace).Get(ctx, pvcName, metav1.GetOptions{})
		if err != nil {
			return res.fail("read PVC %s: %v", pvcName, err)
		}
		if pvc.Spec.VolumeName == "" {
			return res.fail("PVC %s is unbound", pvcName)
		}
		pv, err := r.kube.CoreV1().PersistentVolumes().Get(ctx, pvc.Spec.VolumeName, metav1.GetOptions{})
		if err != nil {
			return res.fail("read PV %s: %v", pvc.Spec.VolumeName, err)
		}

		// The stop condition's "Longhorn-backed data". A Longhorn volume
		// arrives through its CSI driver, so the check is on the source, not
		// on the path string alone.
		if pv.Spec.CSI != nil {
			return res.fail("PV %s is CSI-provisioned by %q; MinIO data must be on direct local storage so erasure coding stays the sole replication layer (CLAUDE.md section 6)", pv.Name, pv.Spec.CSI.Driver)
		}
		if pv.Spec.Local == nil {
			return res.fail("PV %s is not a local volume; its source is %v", pv.Name, pv.Spec)
		}
		path := pv.Spec.Local.Path
		if path == "/var/lib/longhorn" || strings.HasPrefix(path, "/var/lib/longhorn/") {
			return res.fail("PV %s path %s is inside Longhorn's data path: that is Longhorn-backed MinIO data (stop condition)", pv.Name, path)
		}

		key := p.Spec.NodeName + ":" + path
		if other, dup := paths[key]; dup {
			return res.fail("PVs %s and %s both bind %s on %s: a shared storage path (stop condition)", other, pv.Name, path, p.Spec.NodeName)
		}
		paths[key] = pv.Name
		res.logf("  %-18s %-16s %s (%s)", p.Spec.NodeName, pv.Name, path, pv.Spec.Capacity.Storage())
	}
	if len(paths) != 4 {
		return res.fail("found %d distinct node/path pairs, expected 4", len(paths))
	}
	res.logf("four unique local paths, none CSI-provisioned, none under /var/lib/longhorn/")
	res.Limitations = "Proves the declared topology and that MinIO's drives are not Longhorn-backed. It does not prove the underlying block device is separate from the root filesystem: on this hardware every node has one disk, so the domains are dedicated paths, not dedicated devices."
	return res.pass()
}

func podReady(p corev1.Pod) bool {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func contains(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

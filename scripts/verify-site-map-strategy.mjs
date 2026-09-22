import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const requireFromSite = createRequire(join(root, 'apps/site/package.json'));
const ts = requireFromSite('typescript');
const failures = [];
const fail = (message) => failures.push(message);

const contract = JSON.parse(readFileSync(join(root, 'docs/architecture/site-map-delivery-contract.json'), 'utf8'));
const strategy = readFileSync(join(root, 'docs/architecture/site-map-delivery-strategy.md'), 'utf8');
const graphSource = readFileSync(join(root, 'apps/site/src/data/siteGraph.ts'), 'utf8');
const workloadMap = readFileSync(join(root, 'docs/architecture/workload-namespace-map.yaml'), 'utf8');
const nginx = readFileSync(join(root, 'apps/site/nginx.conf'), 'utf8');

const compiled = ts.transpileModule(graphSource, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 } }).outputText;
const graphModule = { exports: {} };
new Function('exports', 'module', compiled)(graphModule.exports, graphModule);
const { siteNodes, siteEdges, siteContracts, validateSiteGraph } = graphModule.exports;

const totals = contract.required_totals;
if (siteNodes.length !== totals.surfaces) fail(`surface total: expected ${totals.surfaces}, got ${siteNodes.length}`);
if (siteEdges.length !== totals.connections) fail(`connection total: expected ${totals.connections}, got ${siteEdges.length}`);
const routeTotal = siteNodes.reduce((sum, node) => sum + node.routes.length, 0);
if (routeTotal !== totals.routes) fail(`route total: expected ${totals.routes}, got ${routeTotal}`);

const graphErrors = validateSiteGraph(siteNodes, siteEdges);
for (const error of graphErrors) fail(`graph invariant: ${error}`);

const nodeIds = siteNodes.map((node) => node.id).sort();
const contractIds = contract.surfaces.map((surface) => surface.id).sort();
if (JSON.stringify(nodeIds) !== JSON.stringify(contractIds)) fail('surface IDs differ between graph and delivery contract');

for (const surface of contract.surfaces) {
  const node = siteNodes.find((candidate) => candidate.id === surface.id);
  if (!node) continue;
  if (node.routes.length !== surface.route_count) fail(`${surface.id} route count: expected ${surface.route_count}, got ${node.routes.length}`);
  const detail = siteContracts[surface.id];
  if (!detail?.owner || !detail.securityChain || !detail.dependencies.length || !detail.exceptions.length) fail(`${surface.id} has an incomplete UI contract`);
  if (!surface.namespace || !surface.frontend_workload) fail(`${surface.id} has incomplete deployment placement`);
  for (const workload of surface.backend_workloads) {
    if (!workloadMap.includes(`name: ${workload}`)) fail(`${surface.id} references backend workload absent from workload map: ${workload}`);
  }
}

const edgeIds = siteEdges.map((edge) => edge.id).sort();
const connectionIds = [...contract.connections].sort();
if (JSON.stringify(edgeIds) !== JSON.stringify(connectionIds)) fail('connection IDs differ between graph and delivery contract');

const waveIds = new Set(contract.delivery_waves.map((wave) => wave.id));
const visited = new Set();
const active = new Set();
const visit = (id) => {
  if (active.has(id)) return fail(`delivery-wave dependency cycle at ${id}`);
  if (visited.has(id)) return;
  const wave = contract.delivery_waves.find((candidate) => candidate.id === id);
  if (!wave) return fail(`unknown delivery wave: ${id}`);
  active.add(id);
  for (const dependency of wave.requires) {
    if (!waveIds.has(dependency)) fail(`${id} requires unknown wave ${dependency}`);
    else visit(dependency);
  }
  active.delete(id);
  visited.add(id);
};
for (const id of waveIds) visit(id);

const requiredSections = ['Objective and non-negotiable outcome', 'Engineer and LLM execution protocol', 'Reverified baseline', 'Surface delivery matrix', 'Eight connection contracts', 'Frontend build contract', 'Backend and contract build strategy', 'Kubernetes and GitOps resource contract', 'Binding crosswalk to the sequential service ledger', 'Required adversarial tests', 'Immutable, idempotent and repeatable delivery', 'Definition of done'];
for (const heading of requiredSections) if (!strategy.includes(heading)) fail(`strategy section missing: ${heading}`);
if (!strategy.includes('7 security-separated surfaces, 8 directed connections, and 60 routes')) fail('strategy does not state the canonical totals');
if (!nginx.includes('location = /site-map')) fail('production Nginx does not explicitly serve /site-map');

if (failures.length) {
  console.error(`Site-map strategy verification failed (${failures.length}):`);
  for (const failure of failures) console.error(`- ${failure}`);
  process.exit(1);
}

console.log(`Site-map strategy verified: ${siteNodes.length} surfaces, ${siteEdges.length} connections, ${routeTotal} routes, ${contract.delivery_waves.length} acyclic waves.`);
